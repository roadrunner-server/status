package tests

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"tests/helpers"

	"github.com/stretchr/testify/require"
)

func TestMultiAddressStatusYAML(t *testing.T) {
	ln1, err := new(net.ListenConfig).Listen(t.Context(), "tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	addr1 := ln1.Addr().String()
	require.NoError(t, ln1.Close())

	ln2, err := new(net.ListenConfig).Listen(t.Context(), "tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	addr2 := ln2.Addr().String()
	require.NoError(t, ln2.Close())

	cfgPath := filepath.Join(t.TempDir(), ".rr.yaml")
	yaml := fmt.Sprintf(`version: "3"
status:
  address:
    - %q
    - %q
`, addr1, addr2)
	require.NoError(t, os.WriteFile(cfgPath, []byte(yaml), 0o600))

	stop := helpers.Start(t, cfgPath, []any{helpers.NewStatusPlugin(t)}, helpers.WithTCPProbe(addr1))
	t.Cleanup(stop)

	helpers.WaitListener(t, "tcp", addr2)
	for _, addr := range []string{addr1, addr2} {
		req, reqErr := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+"/health", nil)
		require.NoError(t, reqErr)
		resp, doErr := http.DefaultClient.Do(req)
		require.NoError(t, doErr)
		_, _ = io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
	}
}
