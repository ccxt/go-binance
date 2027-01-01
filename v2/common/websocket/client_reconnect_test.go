package websocket

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

// echoServer echoes messages back and counts connections.
// A connection is dropped after dropAfter, unless dropAfter is zero.
type echoServer struct {
	*httptest.Server
	connections int64
	drops       int64
	maxDrops    int64
	dropAfter   time.Duration
	ignorePings bool
}

func newEchoServer(t *testing.T, s *echoServer) *echoServer {
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		atomic.AddInt64(&s.connections, 1)

		if s.ignorePings {
			conn.SetPingHandler(func(string) error { return nil })
		}
		if s.dropAfter > 0 && atomic.AddInt64(&s.drops, 1) <= s.maxDrops {
			timer := time.AfterFunc(s.dropAfter, func() { conn.Close() })
			defer timer.Stop()
		}

		for {
			messageType, message, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if err := conn.WriteMessage(messageType, message); err != nil {
				return
			}
		}
	}))
	t.Cleanup(s.Server.Close)
	return s
}

func (s *echoServer) dial() (*websocket.Conn, error) {
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(s.URL, "http"), nil)
	return conn, err
}

func (s *echoServer) connectionCount() int64 {
	return atomic.LoadInt64(&s.connections)
}

func newTestClient(t *testing.T, s *echoServer, keepalive time.Duration) Client {
	conn, err := NewConnection(s.dial, keepalive > 0, keepalive)
	require.NoError(t, err)
	c, err := NewClient(conn)
	require.NoError(t, err)
	t.Cleanup(func() { c.Close() })
	return c
}

func requireEcho(t *testing.T, c Client, id string) {
	req, err := json.Marshal(messageId{Id: id})
	require.NoError(t, err)
	res, err := c.WriteSync(id, req, 2*time.Second)
	require.NoError(t, err)
	require.Equal(t, req, res)
}

// An error from a connection that was already replaced must not fail the next request.
func TestWriteSyncAfterReconnects(t *testing.T) {
	s := newEchoServer(t, &echoServer{dropAfter: 20 * time.Millisecond, maxDrops: 3})
	c := newTestClient(t, s, 0)

	// nobody reads the error channel while the client is idle
	require.Eventually(t, func() bool { return s.connectionCount() == 4 }, 5*time.Second, 5*time.Millisecond)
	time.Sleep(50 * time.Millisecond)

	requireEcho(t, c, "first")
	requireEcho(t, c, "second")
}

// The last error must still be delivered to users of the asynchronous API.
func TestReadErrorChannelAfterDisconnect(t *testing.T) {
	s := newEchoServer(t, &echoServer{dropAfter: 20 * time.Millisecond, maxDrops: 1})
	c := newTestClient(t, s, 0)

	select {
	case err := <-c.GetReadErrorChannel():
		require.Error(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("no error was delivered")
	}
}

func TestCloseDoesNotReconnect(t *testing.T) {
	s := newEchoServer(t, &echoServer{})
	c := newTestClient(t, s, 0)
	requireEcho(t, c, "before-close")

	require.NoError(t, c.Close())
	time.Sleep(300 * time.Millisecond)

	require.Equal(t, int64(1), s.connectionCount())
	require.Equal(t, int64(0), c.GetReconnectCount())
	_, err := c.WriteSync("after-close", []byte(`{"id":"after-close"}`), time.Second)
	require.ErrorIs(t, err, ErrorWsClientClosed)
	require.ErrorIs(t, c.Write("after-close", []byte(`{"id":"after-close"}`)), ErrorWsClientClosed)
}

func TestCloseInterruptsWriteSync(t *testing.T) {
	s := newEchoServer(t, &echoServer{})
	c := newTestClient(t, s, 0)

	go func() {
		time.Sleep(50 * time.Millisecond)
		c.Close()
	}()
	start := time.Now()
	// the echoed id does not match, so only Close or the timeout can end the wait
	_, err := c.WriteSync("expected", []byte(`{"id":"other"}`), 5*time.Second)
	require.ErrorIs(t, err, ErrorWsClientClosed)
	require.Less(t, time.Since(start), 2*time.Second)
}

// Every ping is answered, so the keepalive must never close the connection,
// even when the round trip is shorter than the scheduling delay.
func TestKeepAliveKeepsHealthyConnection(t *testing.T) {
	s := newEchoServer(t, &echoServer{})
	c := newTestClient(t, s, 20*time.Millisecond)

	time.Sleep(2 * time.Second)

	require.Equal(t, int64(0), c.GetReconnectCount())
	requireEcho(t, c, "healthy")
}

func TestKeepAliveClosesUnresponsiveConnection(t *testing.T) {
	s := newEchoServer(t, &echoServer{ignorePings: true})
	c := newTestClient(t, s, 50*time.Millisecond)

	require.Eventually(t, func() bool { return c.GetReconnectCount() > 0 }, 5*time.Second, 5*time.Millisecond)
}

// Close must also stop a client that is still trying to reconnect.
func TestCloseWhileReconnecting(t *testing.T) {
	s := newEchoServer(t, &echoServer{})
	conn, err := NewConnection(s.dial, false, 0)
	require.NoError(t, err)
	c, err := NewClient(conn)
	require.NoError(t, err)
	requireEcho(t, c, "before")

	s.Server.Listener.Close()
	conn.Close()
	require.Eventually(t, func() bool { return c.GetReconnectCount() >= 2 }, 5*time.Second, 5*time.Millisecond)

	c.Close()
	time.Sleep(50 * time.Millisecond)
	attempts := c.GetReconnectCount()
	time.Sleep(time.Second)
	require.Equal(t, attempts, c.GetReconnectCount())
}

// The read loop must keep serving the asynchronous API after errors nobody received.
func TestReadChannelAfterReconnects(t *testing.T) {
	s := newEchoServer(t, &echoServer{dropAfter: 20 * time.Millisecond, maxDrops: 3})
	c := newTestClient(t, s, 0)
	require.Eventually(t, func() bool { return s.connectionCount() == 4 }, 5*time.Second, 5*time.Millisecond)
	time.Sleep(50 * time.Millisecond)

	req := []byte(`{"id":"async"}`)
	require.NoError(t, c.Write("async", req))
	select {
	case res := <-c.GetReadChannel():
		require.Equal(t, req, res)
	case <-time.After(2 * time.Second):
		t.Fatal("no response was delivered")
	}
}

func TestCloseFromSeveralGoroutines(t *testing.T) {
	s := newEchoServer(t, &echoServer{})
	c := newTestClient(t, s, 20*time.Millisecond)

	done := make(chan struct{})
	for i := 0; i < 10; i++ {
		go func() {
			c.Close()
			done <- struct{}{}
		}()
	}
	for i := 0; i < 10; i++ {
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("Close blocked")
		}
	}
}
