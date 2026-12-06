package status

import (
	"net/http"

	"github.com/roadrunner-server/tcplisten"
)

// Config is the configuration reference for the Status plugin.
type Config struct {
	// Address of the http server
	Address tcplisten.Addresses `mapstructure:"address"`
	// HTTP request and header read timeout for the status server, in seconds.
	CheckTimeout int `mapstructure:"check_timeout"`
	// Status code returned in case of fail, 503 by default
	UnavailableStatusCode int `mapstructure:"unavailable_status_code"`
}

// InitDefaults configuration options.
func (c *Config) InitDefaults() {
	if c.UnavailableStatusCode == 0 {
		c.UnavailableStatusCode = http.StatusServiceUnavailable
	}
	if c.CheckTimeout <= 0 {
		c.CheckTimeout = 60
	}
}

// Valid validates the status plugin configuration.
func (c *Config) Valid() error {
	return tcplisten.ValidateAddresses(c.Address.Slice())
}
