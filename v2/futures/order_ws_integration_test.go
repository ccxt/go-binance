//go:build integration

package futures

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/adshao/go-binance/v2/common"
	wsapi "github.com/adshao/go-binance/v2/common/websocket"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

// TestOrderWsRejectedKey needs no account. Binance answers a request with an unknown API key
// and then closes the connection, so every request after the first one follows a reconnect.
func TestOrderWsRejectedKey(t *testing.T) {
	conn, err := wsapi.NewConnection(func() (*websocket.Conn, error) {
		return WsGetReadWriteConnection(newWsConfig(BaseWsApiTestnetURL))
	}, WebsocketKeepalive, WebsocketTimeoutReadWriteConnection)
	require.NoError(t, err)
	c, err := wsapi.NewClient(conn)
	require.NoError(t, err)
	defer c.Close()

	place := &OrderPlaceWsService{c: c, ApiKey: strings.Repeat("a", 64), SecretKey: "secret", KeyType: common.KeyTypeHmac}
	for i := 0; i < 4; i++ {
		id := fmt.Sprintf("rejected-%d", i)
		res, err := place.SyncDo(id, NewOrderPlaceWsRequest().
			Symbol("BTCUSDT").
			Side(SideTypeBuy).
			Type(OrderTypeLimit).
			TimeInForce(TimeInForceTypeGTX).
			Price("1000").
			Quantity("0.001"))
		require.NoError(t, err, "request %d", i)
		require.Equal(t, id, res.Id)
		require.NotNil(t, res.Error)
		require.Less(t, res.Error.Code, int64(0))
		time.Sleep(3 * time.Second)
	}
	require.NotZero(t, c.GetReconnectCount())
}
