package sandbox

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRuntimeAffinityRequest(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		body := make(chan map[string]any, 1)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var data map[string]any
			if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
				t.Error(err)
			}
			body <- data
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"name":"test"}`))
		}))
		defer srv.Close()
		addr := srv.Listener.Addr().(*net.TCPAddr)
		opts := []Option{WithHost(addr.IP.String()), WithAPIPort(addr.Port)}
		if enabled {
			opts = append(opts, WithRuntimeAffinity(true))
		}
		_, err := NewSandbox(t.Context(), opts...)
		require.NoError(t, err)
		value, present := (<-body)["runtime_affinity"]
		require.Equal(t, enabled, present)
		if enabled {
			require.Equal(t, true, value)
		}
	}
}
