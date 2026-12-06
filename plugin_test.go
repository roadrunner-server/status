package status

import (
	stderr "errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/roadrunner-server/errors"
	"github.com/roadrunner-server/tcplisten"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// initConfigurer is a minimal Configurer for exercising Plugin.Init without
// standing up a full container.
type initConfigurer struct {
	cfg          *Config
	unmarshalErr error
	has          bool
}

func (c *initConfigurer) Has(string) bool { return c.has }

func (c *initConfigurer) UnmarshalKey(_ string, out any) error {
	if c.unmarshalErr != nil {
		return c.unmarshalErr
	}

	// the plugin passes a **Config, which the config plugin fills in
	dst, ok := out.(**Config)
	if !ok {
		return stderr.New("unexpected destination type")
	}

	cfg := c.cfg
	if cfg == nil {
		cfg = &Config{}
	}

	*dst = cfg

	return nil
}

type initLogger struct{}

func (initLogger) NamedLogger(string) *slog.Logger { return slog.New(slog.DiscardHandler) }

func TestPluginInit(t *testing.T) {
	t.Run("disabled when config section is missing", func(t *testing.T) {
		err := (&Plugin{}).Init(&initConfigurer{has: false}, initLogger{})
		require.Error(t, err)
		assert.True(t, errors.Is(errors.Disabled, err))
	})

	t.Run("disabled on unmarshal error", func(t *testing.T) {
		err := (&Plugin{}).Init(&initConfigurer{has: true, unmarshalErr: stderr.New("bad config")}, initLogger{})
		require.Error(t, err)
		assert.True(t, errors.Is(errors.Disabled, err))
	})
}

// TestPluginServeAddressTaken checks that a listener the plugin cannot open is
// reported on the channel Serve returns.
func TestPluginServeAddressTaken(t *testing.T) {
	var lc net.ListenConfig

	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })

	p := &Plugin{}
	require.NoError(t, p.Init(&initConfigurer{has: true, cfg: &Config{Address: tcplisten.NewAddresses(ln.Addr().String())}}, initLogger{}))

	errCh := p.Serve()
	t.Cleanup(p.StopHTTPServer)

	select {
	case serveErr := <-errCh:
		require.Error(t, serveErr)
	case <-time.After(time.Second * 10):
		t.Fatal("the address is taken, but the plugin reported no error")
	}
}

// TestPluginUnknownPlugin pins the sentinel both lookups wrap, which the rpc
// service turns into the "no such plugin" reply.
func TestPluginUnknownPlugin(t *testing.T) {
	p := &Plugin{}
	require.NoError(t, p.Init(&initConfigurer{has: true, cfg: &Config{Address: tcplisten.NewAddresses("127.0.0.1:0")}}, initLogger{}))

	_, err := p.status("nonexistent")
	require.ErrorIs(t, err, errPluginNotFound)

	_, err = p.ready("nonexistent")
	require.ErrorIs(t, err, errPluginNotFound)
}

func TestPluginServeMultipleAddresses(t *testing.T) {
	p := &Plugin{}
	require.NoError(t, p.Init(&initConfigurer{
		has: true,
		cfg: &Config{Address: tcplisten.NewAddresses("127.0.0.1:0", "127.0.0.1:0")},
	}, initLogger{}))

	errCh := p.Serve()
	t.Cleanup(p.StopHTTPServer)
	require.Len(t, p.listeners, 2)

	client := &http.Client{Timeout: 2 * time.Second}
	for _, ln := range p.listeners {
		base := "http://" + ln.Addr().String()
		for _, path := range []string{"/health", "/ready"} {
			require.Eventually(t, func() bool {
				req, reqErr := http.NewRequestWithContext(t.Context(), http.MethodGet, base+path, nil)
				if reqErr != nil {
					return false
				}
				resp, doErr := client.Do(req)
				if doErr != nil {
					return false
				}
				_, _ = io.ReadAll(resp.Body)
				_ = resp.Body.Close()
				return resp.StatusCode == http.StatusOK
			}, 2*time.Second, 20*time.Millisecond)
		}
	}

	// Stop keeps the HTTP server alive so /health returns 200 and /ready returns 503.
	require.NoError(t, p.Stop(t.Context()))
	for _, ln := range p.listeners {
		reqReady, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+ln.Addr().String()+"/ready", nil)
		require.NoError(t, err)
		respReady, err := client.Do(reqReady)
		require.NoError(t, err)
		_ = respReady.Body.Close()
		assert.Equal(t, http.StatusServiceUnavailable, respReady.StatusCode)

		reqHealth, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+ln.Addr().String()+"/health", nil)
		require.NoError(t, err)
		respHealth, err := client.Do(reqHealth)
		require.NoError(t, err)
		_ = respHealth.Body.Close()
		assert.Equal(t, http.StatusOK, respHealth.StatusCode)
	}

	p.StopHTTPServer()
	assert.Empty(t, errCh)
}

func TestInitInvalidDuplicateAddress(t *testing.T) {
	p := &Plugin{}
	err := p.Init(&initConfigurer{
		has: true,
		cfg: &Config{Address: tcplisten.NewAddresses("127.0.0.1:2114", "127.0.0.1:2114")},
	}, initLogger{})
	require.Error(t, err)
}

func TestPluginServeListenerErrorClosesServer(t *testing.T) {
	p := &Plugin{}
	require.NoError(t, p.Init(&initConfigurer{
		has: true,
		cfg: &Config{Address: tcplisten.NewAddresses("127.0.0.1:0", "127.0.0.1:0")},
	}, initLogger{}))

	errCh := p.Serve()
	t.Cleanup(p.StopHTTPServer)

	p.mu.Lock()
	require.Len(t, p.listeners, 2)
	first := p.listeners[0]
	p.mu.Unlock()

	require.NoError(t, first.Close())

	select {
	case serveErr := <-errCh:
		require.Error(t, serveErr)
	case <-time.After(5 * time.Second):
		t.Fatal("expected listener error from Serve")
	}

	p.StopHTTPServer()
}
