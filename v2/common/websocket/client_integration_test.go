//go:build integration

package websocket

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

// TestBinanceTestnetReconnect drops connections to the Binance testnets while the client is idle
// and checks that the next request succeeds. It needs no API key, because it only sends "ping".
func TestBinanceTestnetReconnect(t *testing.T) {
	endpoints := map[string]string{
		"spot":    "wss://ws-api.testnet.binance.vision/ws-api/v3",
		"futures": "wss://testnet.binancefuture.com/ws-fapi/v1",
	}
	for name, endpoint := range endpoints {
		name, endpoint := name, endpoint
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var mu sync.Mutex
			var conns []*websocket.Conn
			dial := func() (*websocket.Conn, error) {
				conn, res, err := websocket.DefaultDialer.Dial(endpoint, nil)
				if err != nil {
					if res != nil {
						return nil, fmt.Errorf("status %d: %w", res.StatusCode, err)
					}
					return nil, err
				}
				mu.Lock()
				defer mu.Unlock()
				conns = append(conns, conn)
				return conn, nil
			}
			dialed := func() int {
				mu.Lock()
				defer mu.Unlock()
				return len(conns)
			}

			conn, res, err := websocket.DefaultDialer.Dial(endpoint, nil)
			if res != nil && res.StatusCode == http.StatusUnavailableForLegalReasons {
				t.Skip("Binance does not serve this endpoint in the current location")
			}
			require.NoError(t, err)
			conn.Close()

			c := newDialedClient(t, dial)
			requirePing(t, c, "before")
			for drops := 1; drops <= 3; drops++ {
				mu.Lock()
				conns[len(conns)-1].UnderlyingConn().Close()
				mu.Unlock()
				require.Eventually(t, func() bool { return dialed() == drops+1 }, 20*time.Second, 20*time.Millisecond)
			}
			// let the client switch to the new connection
			time.Sleep(200 * time.Millisecond)
			requirePing(t, c, "after")

			require.NoError(t, c.Close())
			time.Sleep(3 * time.Second)
			require.Equal(t, 4, dialed(), "Close must not reconnect")
		})
	}
}

func newDialedClient(t *testing.T, dial func() (*websocket.Conn, error)) Client {
	conn, err := NewConnection(dial, true, 10*time.Second)
	require.NoError(t, err)
	c, err := NewClient(conn)
	require.NoError(t, err)
	t.Cleanup(func() { c.Close() })
	return c
}

func requirePing(t *testing.T, c Client, id string) {
	raw, err := c.WriteSync(id, []byte(`{"id":"`+id+`","method":"ping"}`), 10*time.Second)
	require.NoError(t, err)
	res := struct {
		Id     string `json:"id"`
		Status int    `json:"status"`
	}{}
	require.NoError(t, json.Unmarshal(raw, &res))
	require.Equal(t, id, res.Id)
	require.Equal(t, http.StatusOK, res.Status)
}
