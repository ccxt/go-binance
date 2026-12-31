package portfolio

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// TestWsServeRace serves pings while the keepalive ticker runs and then stops
// the stream. It fails under the race detector if the state is not synchronized.
func TestWsServeRace(t *testing.T) {
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer c.Close()
		for {
			if err := c.WriteControl(websocket.PingMessage, []byte("ping"), time.Now().Add(time.Second)); err != nil {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}))
	defer srv.Close()

	timeout := WebsocketTimeout
	WebsocketTimeout = 50 * time.Millisecond
	defer func() { WebsocketTimeout = timeout }()

	cfg := &WsConfig{Endpoint: "ws" + strings.TrimPrefix(srv.URL, "http")}
	doneC, stopC, err := wsServe(cfg, func([]byte) {}, func(err error) {
		t.Errorf("unexpected error: %v", err)
	})
	if err != nil {
		t.Fatal(err)
	}

	time.Sleep(300 * time.Millisecond)
	close(stopC)
	<-doneC
}
