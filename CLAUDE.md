# CLAUDE.md

Guidance for coding agents working in this repository.

## What this is

go-binance is a Go SDK for the Binance API: Spot, Margin, Wallet/SAPI, USDⓈ-M Futures, COIN-M Futures, Options and Portfolio Margin, over REST, websocket streams and the websocket API.

- The repository is `ccxt/go-binance`, but the Go module path is still `github.com/adshao/go-binance/v2`. Never change import paths to `ccxt`.
- All library code is in `v2/`, which is its own Go module (`v2/go.mod`, Go 1.18). Run Go commands from `v2/`.
- `examples/` is a separate module with runnable programs.

## Layout

| Path | Package | API |
| --- | --- | --- |
| `v2/` | `binance` | Spot, Margin, Wallet, Sub-accounts, Earn, Convert (`/api`, `/sapi`) |
| `v2/futures/` | `futures` | USDⓈ-M Futures (`/fapi`) |
| `v2/delivery/` | `delivery` | COIN-M Futures (`/dapi`) |
| `v2/options/` | `options` | Options (`/eapi`) |
| `v2/portfolio/` | `portfolio` | Portfolio Margin (`/papi`) |
| `v2/portfolio_pro/` | `portfolio_pro` | Portfolio Margin Pro |
| `v2/common/` | `common` | `APIError`, signing (HMAC, RSA, Ed25519), rate-limit headers |
| `v2/common/websocket/` | `websocket` | Connection and client used by the websocket API services |

Each package is self-contained: it has its own `client.go` (the `Client`, enums, base URLs, `callAPI`, and every `NewXXXService` constructor), `request.go` (the `request` type and `RequestOption`s), and `websocket.go` / `websocket_service.go` (stream functions). Code is duplicated across packages on purpose; a fix in one package often needs the same fix in the others.

## Commands

Run from the repository root:

```shell
./check.sh              # format check, vet and unit tests (what CI runs)
./check.sh format -w    # gofmt all files in place
./check.sh vet          # go vet -structtag=false ./...
./check.sh unittest     # go test -v -race ./... in v2
./check.sh integration  # tests with the integration build tag, needs API keys
```

Run one test suite or one test from `v2/`:

```shell
cd v2
go test -run TestDepthService .
go test -run TestDepthService/TestDepth .
go test ./futures/ -run TestOrderService
```

CI (`.github/workflows/check.yml`) runs a typos check (`typos.toml`), then format, vet and unit tests. Integration tests are not run in CI; they read `BINANCE_API_KEY`, `BINANCE_SECRET_KEY`, `BINANCE_USE_TESTNET` and `BINANCE_PROXY_URL`, and skip when the keys are missing.

## How a REST service is written

One endpoint is one service struct, usually in a `<topic>_service.go` file:

```go
// DepthService show depth info
type DepthService struct {
	c      *Client
	symbol string
	limit  *int // optional parameters are pointers
}

// Symbol set symbol
func (s *DepthService) Symbol(symbol string) *DepthService {
	s.symbol = symbol
	return s
}

// Do send request
func (s *DepthService) Do(ctx context.Context, opts ...RequestOption) (res *DepthResponse, err error) {
	r := &request{
		method:   http.MethodGet,
		endpoint: "/api/v3/depth",
		// secType: secTypeSigned for signed endpoints, secTypeAPIKey for key-only ones
	}
	r.setParam("symbol", s.symbol)
	if s.limit != nil {
		r.setParam("limit", *s.limit)
	}
	data, err := s.c.callAPI(ctx, r, opts...)
	...
}
```

To add an endpoint:

1. Add the service struct, its chained setters and `Do` in the right package. Use `setParam` for query parameters and `setFormParam` / `setFormParams` for body parameters. Required parameters are plain fields; optional ones are pointers that are only sent when set.
2. Register a `NewXXXService` constructor on `Client` in that package's `client.go`.
3. Define the response struct with `json` tags. Prices and quantities are `string`, timestamps are `int64` milliseconds.
4. Add a `<topic>_service_test.go` using the testify suite: embed `baseTestSuite`, call `s.mockDo(data, nil)` with a sample JSON payload, check the outgoing request with `s.assertReq` and `s.assertRequestEqual`, then assert the parsed result.
5. If the endpoint is user-facing, add it to the method list in `README.md` and to `llms-full.txt`.

## Conventions

- Run `gofmt`; CI fails on unformatted files.
- Enums are typed string constants in each package's `client.go` (`SideType`, `OrderType`, `TimeInForceType`, ...). Add new values there instead of passing raw strings.
- Errors from the API are `*common.APIError`. Do not wrap or replace them inside services.
- Websocket stream functions are named `WsXXXServe` (and `WsCombinedXXXServe` for several symbols), take a typed handler and an `ErrHandler`, and return `(doneC, stopC chan struct{}, err error)`.
- Websocket API services (files ending in `_ws.go` or `_ws_create.go`) expose `Do` (async) and `SyncDo` (waits for the response) and are built on `v2/common/websocket`. Their mocks in `mock/` directories are generated with `mockgen`; regenerate them instead of editing by hand.
- `UseTestnet` and `UseDemo` are package-level flags read when a client or websocket is created. Tests that change them must restore the previous value.
- The typos check runs on every file. Some misspellings are part of the Binance API and are allowed in `typos.toml`; add an entry there when Binance itself uses the misspelled name.
- Do not commit API keys. Examples read credentials from environment variables.

## Related docs

- `README.md`: user documentation and the list of available methods.
- `llms.txt` and `llms-full.txt`: LLM-oriented index and full reference (every service with endpoint, parameters and return type). Keep them in step with `README.md` when the public API changes.
