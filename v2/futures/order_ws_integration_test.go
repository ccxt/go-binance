//go:build integration

package futures

import (
	"context"
	"fmt"
	"math"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

// TestOrderWsAfterDisconnect places and cancels an order on the futures testnet and
// drops the connection before each request. It never runs against production.
func TestOrderWsAfterDisconnect(t *testing.T) {
	apiKey, secretKey := os.Getenv("BINANCE_API_KEY"), os.Getenv("BINANCE_SECRET_KEY")
	if apiKey == "" || secretKey == "" {
		t.Skip("API key and secret are required for integration tests")
	}
	useTestnet, connect := UseTestnet, WsGetReadWriteConnection
	UseTestnet = true
	defer func() { UseTestnet, WsGetReadWriteConnection = useTestnet, connect }()

	var mu sync.Mutex
	var conns []*websocket.Conn
	WsGetReadWriteConnection = func(cfg *WsConfig) (*websocket.Conn, error) {
		conn, err := connect(cfg)
		if err == nil {
			mu.Lock()
			defer mu.Unlock()
			conns = append(conns, conn)
		}
		return conn, err
	}
	dropLast := func(getReconnectCount func() int64) {
		before := getReconnectCount()
		mu.Lock()
		dialed := len(conns)
		conns[dialed-1].UnderlyingConn().Close()
		mu.Unlock()
		require.Eventually(t, func() bool {
			mu.Lock()
			defer mu.Unlock()
			return getReconnectCount() > before && len(conns) > dialed
		}, 20*time.Second, 20*time.Millisecond)
		time.Sleep(200 * time.Millisecond)
	}

	client := NewClient(apiKey, secretKey)
	offset, err := client.NewSetServerTimeService().Do(context.Background())
	require.NoError(t, err)
	prices, err := client.NewListPricesService().Symbol("BTCUSDT").Do(context.Background())
	require.NoError(t, err)
	last, err := strconv.ParseFloat(prices[0].Price, 64)
	require.NoError(t, err)
	price := math.Floor(last * 0.97)
	quantity := math.Ceil(110/price*1000) / 1000

	place, err := NewOrderPlaceWsService(apiKey, secretKey)
	require.NoError(t, err)
	place.TimeOffset = offset
	dropLast(place.GetReconnectCount)
	id := fmt.Sprintf("wsit%d", time.Now().UnixNano())
	placed, err := place.SyncDo("place", NewOrderPlaceWsRequest().
		Symbol("BTCUSDT").
		Side(SideTypeBuy).
		Type(OrderTypeLimit).
		TimeInForce(TimeInForceTypeGTX).
		Price(fmt.Sprintf("%.1f", price)).
		Quantity(fmt.Sprintf("%.3f", quantity)).
		NewClientOrderID(id))
	require.NoError(t, err)
	require.Nil(t, placed.Error)
	require.NotZero(t, placed.Result.OrderID)
	canceled := false
	defer func() {
		if !canceled {
			_, err := client.NewCancelOrderService().Symbol("BTCUSDT").OrigClientOrderID(id).Do(context.Background())
			require.NoError(t, err)
		}
	}()

	cancel, err := NewOrderCancelWsService(apiKey, secretKey)
	require.NoError(t, err)
	cancel.TimeOffset = offset
	dropLast(cancel.GetReconnectCount)
	res, err := cancel.SyncDo("cancel", NewOrderCancelRequest().Symbol("BTCUSDT").OrderID(placed.Result.OrderID))
	require.NoError(t, err)
	require.Nil(t, res.Error)
	canceled = true

	order, err := client.NewGetOrderService().Symbol("BTCUSDT").OrderID(placed.Result.OrderID).Do(context.Background())
	require.NoError(t, err)
	require.Equal(t, OrderStatusTypeCanceled, order.Status)
}
