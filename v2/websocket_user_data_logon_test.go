package binance

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/adshao/go-binance/v2/common"
	gorilla "github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

type wsApiTestRequest struct {
	ID     string         `json:"id"`
	Method string         `json:"method"`
	Params map[string]any `json:"params"`
}

// startWsApiTestServer starts a local WebSocket API server, points the client at it
// and passes every connection to serve.
func startWsApiTestServer(t *testing.T, serve func(conn *gorilla.Conn)) {
	upgrader := gorilla.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		serve(conn)
	}))
	origURL, origTestnet, origDemo := BaseWsApiMainURL, UseTestnet, UseDemo
	BaseWsApiMainURL = "ws" + strings.TrimPrefix(srv.URL, "http")
	UseTestnet, UseDemo = false, false
	t.Cleanup(func() {
		BaseWsApiMainURL, UseTestnet, UseDemo = origURL, origTestnet, origDemo
		srv.Close()
	})
}

func readWsApiTestRequest(conn *gorilla.Conn) (*wsApiTestRequest, error) {
	_, msg, err := conn.ReadMessage()
	if err != nil {
		return nil, err
	}
	req := new(wsApiTestRequest)
	return req, json.Unmarshal(msg, req)
}

// signedPayload rebuilds the payload the client signed: apiKey and timestamp, sorted by name.
func signedPayload(params map[string]any) string {
	return fmt.Sprintf("apiKey=%v&timestamp=%.0f", params["apiKey"], params["timestamp"])
}

func newEd25519TestKey(t *testing.T) (ed25519.PublicKey, string) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	require.NoError(t, err)
	return pub, string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

const wsApiTestBalanceEvent = `{"subscriptionId":0,"event":{"e":"balanceUpdate","E":1573200697110,"a":"BTC","d":"100.00000000","T":1573200697068}}`

func TestWsUserDataServeLogon(t *testing.T) {
	pub, privPEM := newEd25519TestKey(t)
	apiKey := "testApiKey"
	serverErr := make(chan error, 1)

	startWsApiTestServer(t, func(conn *gorilla.Conn) {
		serverErr <- func() error {
			// 1. session.logon, signed with the Ed25519 key
			req, err := readWsApiTestRequest(conn)
			if err != nil {
				return err
			}
			if req.Method != "session.logon" {
				return fmt.Errorf("first request: got method %q, want session.logon", req.Method)
			}
			if req.Params["apiKey"] != apiKey {
				return fmt.Errorf("logon apiKey: got %v", req.Params["apiKey"])
			}
			sig, err := base64.StdEncoding.DecodeString(fmt.Sprint(req.Params["signature"]))
			if err != nil {
				return fmt.Errorf("logon signature is not base64: %v", err)
			}
			if !ed25519.Verify(pub, []byte(signedPayload(req.Params)), sig) {
				return fmt.Errorf("logon signature does not verify")
			}
			// an unrelated message before the response must be ignored
			if err = conn.WriteMessage(gorilla.TextMessage, []byte(`{"id":"other","status":200,"result":{}}`)); err != nil {
				return err
			}
			resp := fmt.Sprintf(`{"id":%q,"status":200,"result":{"apiKey":%q,"userDataStream":false}}`, req.ID, apiKey)
			if err = conn.WriteMessage(gorilla.TextMessage, []byte(resp)); err != nil {
				return err
			}

			// 2. userDataStream.subscribe, not signed
			req, err = readWsApiTestRequest(conn)
			if err != nil {
				return err
			}
			if req.Method != "userDataStream.subscribe" {
				return fmt.Errorf("second request: got method %q, want userDataStream.subscribe", req.Method)
			}
			if req.Params["apiKey"] != apiKey {
				return fmt.Errorf("subscribe apiKey: got %v", req.Params["apiKey"])
			}
			if _, signed := req.Params["signature"]; signed {
				return fmt.Errorf("subscribe request must not be signed")
			}
			resp = fmt.Sprintf(`{"id":%q,"status":200,"result":{"subscriptionId":0}}`, req.ID)
			if err = conn.WriteMessage(gorilla.TextMessage, []byte(resp)); err != nil {
				return err
			}
			return conn.WriteMessage(gorilla.TextMessage, []byte(wsApiTestBalanceEvent))
		}()
		// keep the connection open until the client stops
		conn.ReadMessage()
	})

	events := make(chan *WsUserDataEvent, 1)
	doneC, stopC, err := WsUserDataServeLogon(apiKey, privPEM, 0,
		func(event *WsUserDataEvent) { events <- event },
		func(err error) { t.Errorf("unexpected error: %v", err) })
	require.NoError(t, err)

	select {
	case event := <-events:
		require.Equal(t, UserDataEventTypeBalanceUpdate, event.Event)
		require.Equal(t, "BTC", event.BalanceUpdate.Asset)
	case <-time.After(5 * time.Second):
		t.Fatal("no event received")
	}
	require.NoError(t, <-serverErr)

	close(stopC)
	select {
	case <-doneC:
	case <-time.After(5 * time.Second):
		t.Fatal("stream did not stop")
	}
}

func TestWsUserDataServeLogonRejected(t *testing.T) {
	_, privPEM := newEd25519TestKey(t)
	startWsApiTestServer(t, func(conn *gorilla.Conn) {
		req, err := readWsApiTestRequest(conn)
		if err != nil {
			return
		}
		resp := fmt.Sprintf(`{"id":%q,"status":401,"error":{"code":-2015,"msg":"Invalid API-key, IP, or permissions for action."}}`, req.ID)
		conn.WriteMessage(gorilla.TextMessage, []byte(resp))
		conn.ReadMessage()
	})

	_, _, err := WsUserDataServeLogon("testApiKey", privPEM, 0, func(*WsUserDataEvent) {}, func(error) {})
	apiErr, ok := err.(*common.APIError)
	require.True(t, ok, "expected *common.APIError, got %v", err)
	require.Equal(t, int64(-2015), apiErr.Code)
}

func TestWsUserDataServeLogonInvalidKey(t *testing.T) {
	// an HMAC secret is not a PEM-encoded Ed25519 key and must fail before connecting
	_, _, err := WsUserDataServeLogon("testApiKey", "hmacSecret", 0, func(*WsUserDataEvent) {}, func(error) {})
	require.Error(t, err)
}

// TestWsUserDataServeSignatureHmac checks that the signature subscription keeps working
// with HMAC keys, for both an explicit and an empty key type.
func TestWsUserDataServeSignatureHmac(t *testing.T) {
	apiKey, secret := "testApiKey", "testSecret"
	for _, keyType := range []string{common.KeyTypeHmac, ""} {
		serverErr := make(chan error, 1)
		startWsApiTestServer(t, func(conn *gorilla.Conn) {
			serverErr <- func() error {
				req, err := readWsApiTestRequest(conn)
				if err != nil {
					return err
				}
				if req.Method != "userDataStream.subscribe.signature" {
					return fmt.Errorf("got method %q, want userDataStream.subscribe.signature", req.Method)
				}
				mac := hmac.New(sha256.New, []byte(secret))
				mac.Write([]byte(signedPayload(req.Params)))
				if want := hex.EncodeToString(mac.Sum(nil)); req.Params["signature"] != want {
					return fmt.Errorf("HMAC signature: got %v, want %v", req.Params["signature"], want)
				}
				resp := fmt.Sprintf(`{"id":%q,"status":200,"result":{"subscriptionId":0}}`, req.ID)
				if err = conn.WriteMessage(gorilla.TextMessage, []byte(resp)); err != nil {
					return err
				}
				return conn.WriteMessage(gorilla.TextMessage, []byte(wsApiTestBalanceEvent))
			}()
			conn.ReadMessage()
		})

		events := make(chan *WsUserDataEvent, 1)
		doneC, stopC, err := WsUserDataServeSignature(apiKey, secret, keyType, 0,
			func(event *WsUserDataEvent) { events <- event },
			func(err error) { t.Errorf("unexpected error: %v", err) })
		require.NoError(t, err)

		select {
		case event := <-events:
			require.Equal(t, UserDataEventTypeBalanceUpdate, event.Event)
		case <-time.After(5 * time.Second):
			t.Fatal("no event received")
		}
		require.NoError(t, <-serverErr)
		close(stopC)
		<-doneC
	}
}
