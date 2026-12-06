package status

import (
	"context"
	stderr "errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	jobsApi "github.com/roadrunner-server/api-plugins/v6/jobs"
	"github.com/roadrunner-server/api-plugins/v6/status"
	"github.com/roadrunner-server/endure/v2/dep"
	"github.com/roadrunner-server/errors"
	"github.com/roadrunner-server/tcplisten"
)

// errPluginNotFound is returned (wrapped) by status/ready when the requested plugin is not registered.
var errPluginNotFound = stderr.New("no such plugin")

const (
	// PluginName declares public plugin name.
	PluginName          = "status"
	pluginsQuery string = "plugin"
)

type Configurer interface {
	// UnmarshalKey takes a single key and unmarshal it into a Struct.
	UnmarshalKey(name string, out any) error
	// Has checks if a config section exists.
	Has(name string) bool
}

type Logger interface {
	NamedLogger(name string) *slog.Logger
}

// Checker interface used to get the latest status from the plugin
type Checker interface {
	Status() (*status.Status, error)
	Name() string
}

type JobsChecker interface {
	JobsState(ctx context.Context) ([]*jobsApi.State, error)
	Name() string
}

// Readiness returns the readiness status of a plugin.
type Readiness interface {
	Ready() (*status.Status, error)
	Name() string
}

type Plugin struct {
	mu sync.Mutex
	// plugins that need to be checked just as Status
	statusRegistry map[string]Checker
	// plugins that need to send Readiness status
	readyRegistry map[string]Readiness
	// jobs plugin checker
	statusJobsRegistry JobsChecker
	// true once Stop is called; checked by all HTTP handlers
	shutdownInitiated atomic.Bool
	server            *http.Server
	listeners         []net.Listener
	log               *slog.Logger
	cfg               *Config
}

func (c *Plugin) Init(cfg Configurer, log Logger) error {
	const op = errors.Op("checker_plugin_init")
	if !cfg.Has(PluginName) {
		return errors.E(op, errors.Disabled)
	}
	err := cfg.UnmarshalKey(PluginName, &c.cfg)
	if err != nil {
		return errors.E(op, errors.Disabled, err)
	}

	// init defaults for the status plugin
	c.cfg.InitDefaults()
	if err = c.cfg.Valid(); err != nil {
		return errors.E(op, err)
	}

	c.readyRegistry = make(map[string]Readiness)
	c.statusRegistry = make(map[string]Checker)

	c.log = log.NamedLogger(PluginName)

	return nil
}

func (c *Plugin) Serve() chan error {
	errCh := make(chan error, 1)

	healthHandler := NewHealthHandler(c.statusRegistry, &c.shutdownInitiated, c.log, c.cfg.UnavailableStatusCode)
	readyHandler := NewReadyHandler(c.readyRegistry, &c.shutdownInitiated, c.log, c.cfg.UnavailableStatusCode)

	mux := http.NewServeMux()
	mux.Handle("/health", healthHandler)
	mux.Handle("/livez", healthHandler)
	mux.Handle("/ready", readyHandler)
	mux.Handle("/readyz", readyHandler)
	mux.Handle("/jobs", NewJobsHandler(c.statusJobsRegistry, &c.shutdownInitiated, c.log, c.cfg.UnavailableStatusCode))

	listeners, err := tcplisten.CreateListeners(c.cfg.Address.Slice())
	if err != nil {
		errCh <- err
		return errCh
	}

	c.mu.Lock()
	c.listeners = listeners
	c.server = &http.Server{
		Addr:                         c.cfg.Address.First(),
		Handler:                      mux,
		DisableGeneralOptionsHandler: false,
		ReadTimeout:                  time.Duration(c.cfg.CheckTimeout) * time.Second,
		ReadHeaderTimeout:            time.Duration(c.cfg.CheckTimeout) * time.Second,
		WriteTimeout:                 time.Minute,
		IdleTimeout:                  time.Minute,
	}
	srv := c.server
	c.mu.Unlock()

	go func() {
		var (
			wg       sync.WaitGroup
			errMu    sync.Mutex
			firstErr error
		)
		for _, ln := range listeners {
			wg.Go(func() {
				if errS := srv.Serve(ln); errS != nil && !stderr.Is(errS, http.ErrServerClosed) {
					errMu.Lock()
					if firstErr == nil {
						firstErr = errS
					}
					errMu.Unlock()
					_ = srv.Close()
				}
			})
		}
		wg.Wait()
		if firstErr != nil {
			errCh <- firstErr
		}
	}()

	return errCh
}

func (c *Plugin) Stop(_ context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// set shutdown to true: /ready and /jobs then return the configured unavailable
	// status code, while /health (liveness) stays 200 so the orchestrator does not
	// kill the draining process
	c.shutdownInitiated.Store(true)

	return nil
}

// status looks up the named plugin in the status registry and delegates to its
// Checker.Status. Returns errPluginNotFound (wrapped) if the name is not
// registered.
func (c *Plugin) status(name string) (*status.Status, error) {
	svc, ok := c.statusRegistry[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", errPluginNotFound, name)
	}

	return svc.Status()
}

// ready looks up the named plugin in the readiness registry and delegates to
// its Readiness.Ready. Returns errPluginNotFound (wrapped) if the name is not
// registered.
func (c *Plugin) ready(name string) (*status.Status, error) {
	svc, ok := c.readyRegistry[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", errPluginNotFound, name)
	}

	return svc.Ready()
}

// Collects declare services to be collected.
func (c *Plugin) Collects() []*dep.In {
	return []*dep.In{
		dep.Fits(func(p any) {
			r := p.(Readiness)
			c.readyRegistry[r.Name()] = r
		}, (*Readiness)(nil)),
		dep.Fits(func(p any) {
			s := p.(Checker)
			c.statusRegistry[s.Name()] = s
		}, (*Checker)(nil)),
		dep.Fits(func(p any) {
			c.statusJobsRegistry = p.(JobsChecker)
		}, (*JobsChecker)(nil)),
	}
}

// StopHTTPServer stops the http server, used only for TEST purposes
func (c *Plugin) StopHTTPServer() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.server != nil {
		_ = c.server.Close()
	}
	for _, ln := range c.listeners {
		_ = ln.Close()
	}
	c.listeners = nil
}

// Name of the service.
func (c *Plugin) Name() string {
	return PluginName
}

// RPC returns the associated net/rpc service, served over goridge by the rpc plugin.
func (c *Plugin) RPC() any {
	return &rpc{srv: c, log: c.log}
}
