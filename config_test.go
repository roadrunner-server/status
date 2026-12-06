package status

import (
	"net/http"
	"testing"

	"github.com/roadrunner-server/tcplisten"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigInitDefaults(t *testing.T) {
	for _, tt := range []struct {
		name         string
		cfg          Config
		wantCode     int
		wantTimeoutS int
	}{
		{
			name:         "zero value",
			cfg:          Config{},
			wantCode:     http.StatusServiceUnavailable,
			wantTimeoutS: 60,
		},
		{
			name:         "negative check timeout",
			cfg:          Config{CheckTimeout: -1},
			wantCode:     http.StatusServiceUnavailable,
			wantTimeoutS: 60,
		},
		{
			name:         "configured values are kept",
			cfg:          Config{CheckTimeout: 5, UnavailableStatusCode: http.StatusInternalServerError},
			wantCode:     http.StatusInternalServerError,
			wantTimeoutS: 5,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := tt.cfg
			cfg.InitDefaults()

			assert.Equal(t, tt.wantCode, cfg.UnavailableStatusCode)
			assert.Equal(t, tt.wantTimeoutS, cfg.CheckTimeout)
		})
	}
}

func TestConfigValid(t *testing.T) {
	require.ErrorContains(t, (&Config{}).Valid(), "at least one listen address is required")
	require.ErrorContains(t, (&Config{Address: tcplisten.NewAddresses("127.0.0.1:2114", "tcp://127.0.0.1:2114")}).Valid(), "duplicate listen address")
	require.NoError(t, (&Config{Address: tcplisten.NewAddresses("127.0.0.1:2114", "[::1]:2114")}).Valid())
}
