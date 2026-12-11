### go-binance

A Golang SDK for [binance](https://accounts.binance.com/register?ref=CCXTCOM) API.

[![Telegram Chat](https://patrolavia.github.io/telegram-badge/chat.png)](https://t.me/gobinancegroup)
[![Build Status](https://travis-ci.org/adshao/go-binance.svg?branch=master)](https://travis-ci.org/adshao/go-binance)
[![GoDoc](https://godoc.org/github.com/adshao/go-binance?status.svg)](https://godoc.org/github.com/adshao/go-binance)
[![Go Report Card](https://goreportcard.com/badge/github.com/adshao/go-binance)](https://goreportcard.com/report/github.com/adshao/go-binance)
[![codecov](https://codecov.io/gh/adshao/go-binance/branch/master/graph/badge.svg)](https://codecov.io/gh/adshao/go-binance)

All the REST APIs listed in [binance API document](https://github.com/binance-exchange/binance-official-api-docs) are implemented, as well as the websocket APIs.

For best compatibility, please use Go >= 1.8.

Make sure you have read binance API document before continuing.

Don't have a Binance account yet? Sign up with this referral
[link](https://accounts.binance.com/register?ref=CCXTCOM) to support the library.


## Community
Join our growing community on Telegram to get help, or just chat!

https://t.me/gobinancegroup

### API List

Name | Description | Status
------------ | ------------ | ------------
[rest-api.md](https://github.com/binance/binance-spot-api-docs/blob/master/rest-api.md) | Details on the Rest API (/api) | <input type="checkbox" checked> Implemented
[web-socket-streams.md](https://github.com/binance/binance-spot-api-docs/blob/master/web-socket-streams.md) | Details on available streams and payloads | <input type="checkbox" checked>  Implemented
[user-data-stream.md](https://github.com/binance/binance-spot-api-docs/blob/master/user-data-stream.md) | Details on the dedicated account stream | <input type="checkbox" checked>  Implemented
[margin-api.md](https://binance-docs.github.io/apidocs/spot/en) | Details on the Margin API (/sapi) | <input type="checkbox" checked>  Implemented
[futures-api.md](https://binance-docs.github.io/apidocs/futures/en/#general-info) | Details on the Futures API (/fapi) | <input type="checkbox" checked>  Implemented
[delivery-api.md](https://binance-docs.github.io/apidocs/delivery/en/#general-info) | Details on the Coin-M Futures API (/dapi) | <input type="checkbox" checked>  Implemented
[options-api.md](https://binance-docs.github.io/apidocs/voptions/en/#general-info) | Details on the Options API(/eapi) | <input type="checkbox" checked>  Implemented
[portfolio-margin-api.md](https://developers.binance.com/docs/derivatives/portfolio-margin/general-info) | Details on the Portfolio Margin API(/papi) | <input type="checkbox" checked>  Implemented


If you find an unimplemented interface, please submit an issue. It's great if you can open a PR to fix it.

### Features

- **Spot, Margin and Wallet**: market data, orders (including OCO, OTO, OTOCO and SOR), account, deposits and withdrawals, sub-accounts, Simple Earn, Dual Investment, Convert and other `/api` and `/sapi` endpoints
- **USDⓈ-M Futures** (`futures` package): market data, orders, algo orders, positions, leverage and margin settings, income history and Convert
- **COIN-M Futures** (`delivery` package): market data, orders, positions and account
- **Options** (`options` package): market data, orders, positions and account
- **Portfolio Margin** (`portfolio` and `portfolio_pro` packages): UM, CM and margin orders, balances, borrow and repay
- **REST API**: more than 440 endpoints, each exposed as a chainable service with `context.Context` support
- **Websocket streams**: depth, klines, trades, tickers, mark price and more, with combined streams for several symbols on one connection
- **Websocket API**: place, cancel and query orders over a persistent connection (spot and futures), with sync and async calls and automatic reconnect
- **User data streams**: signature subscription and Ed25519 session logon for spot, listen keys for futures, delivery, options and portfolio margin
- **Authentication**: HMAC, RSA and Ed25519 API keys
- **Proxy support**: for REST (`NewProxiedClient`) and websockets (`SetWsProxyUrl`)
- **Testnet and demo trading**: switch with the `UseTestnet` and `UseDemo` flags
- **Server time sync**: `NewSetServerTimeService` keeps request timestamps aligned with Binance
- **Rate limit tracking**: used weight and order count from the response headers are available on the client
- **Typed errors**: API errors are returned as `common.APIError` with the Binance code and message
- **Request options**: per-request `recvWindow` and custom headers
- **Customizable client**: bring your own `http.Client`, base URL, user agent and logger, with optional debug logging
- **Precision-safe**: prices and quantities are strings, so no floating point rounding
- **Websocket keepalive**: configurable ping/pong keepalive and timeouts

See [Available methods](#available-methods) for the full list.

### Installation

```shell
go get github.com/adshao/go-binance/v2
```

For v1 API, it has been moved to `v1` branch, please use:

```shell
go get github.com/adshao/go-binance/v1
```

### Importing

```golang
import (
    // for spot and other interfaces contained in https://binance-docs.github.io/apidocs/spot/en/#change-log
    "github.com/adshao/go-binance/v2"

    "github.com/adshao/go-binance/v2/futures" // optional package
    "github.com/adshao/go-binance/v2/delivery" // optional package
    "github.com/adshao/go-binance/v2/options" // optional package
)
```

### Documentation

[![GoDoc](https://godoc.org/github.com/adshao/go-binance?status.svg)](https://godoc.org/github.com/adshao/go-binance)

### REST API

#### Setup

Init client for API services. Get APIKey/SecretKey from your binance account.

```golang
var (
    apiKey = "your api key"
    secretKey = "your secret key"
)
client := binance.NewClient(apiKey, secretKey)
futuresClient := binance.NewFuturesClient(apiKey, secretKey)    // USDT-M Futures
deliveryClient := binance.NewDeliveryClient(apiKey, secretKey)  // Coin-M Futures
```

A service instance stands for a REST API endpoint and is initialized by client.NewXXXService function.

Simply call API in chain style. Call Do() in the end to send HTTP request.

Following are some simple examples, please refer to [godoc](https://godoc.org/github.com/adshao/go-binance) for full references.

If you have any questions, please refer to the specific version of the code for specific reference definitions or usage methods

##### Proxy Client

```
proxyUrl := "http://127.0.0.1:7890" // Please replace it with your exact proxy URL.
client := binance.NewProxiedClient(apiKey, apiSecret, proxyUrl)
```


#### Create Order

```golang
order, err := client.NewCreateOrderService().Symbol("BNBETH").
        Side(binance.SideTypeBuy).Type(binance.OrderTypeLimit).
        TimeInForce(binance.TimeInForceTypeGTC).Quantity("5").
        Price("0.0030000").Do(context.Background())
if err != nil {
    fmt.Println(err)
    return
}
fmt.Println(order)

// Use Test() instead of Do() for testing.
```

#### Get Order

```golang
order, err := client.NewGetOrderService().Symbol("BNBETH").
    OrderID(4432844).Do(context.Background())
if err != nil {
    fmt.Println(err)
    return
}
fmt.Println(order)
```

#### Cancel Order

```golang
_, err := client.NewCancelOrderService().Symbol("BNBETH").
    OrderID(4432844).Do(context.Background())
if err != nil {
    fmt.Println(err)
    return
}
```

#### List Open Orders

```golang
openOrders, err := client.NewListOpenOrdersService().Symbol("BNBETH").
    Do(context.Background())
if err != nil {
    fmt.Println(err)
    return
}
for _, o := range openOrders {
    fmt.Println(o)
}
```

#### List Orders

```golang
orders, err := client.NewListOrdersService().Symbol("BNBETH").
    Do(context.Background())
if err != nil {
    fmt.Println(err)
    return
}
for _, o := range orders {
    fmt.Println(o)
}
```

#### List Ticker Prices

```golang
prices, err := client.NewListPricesService().Do(context.Background())
if err != nil {
    fmt.Println(err)
    return
}
for _, p := range prices {
    fmt.Println(p)
}
```

#### Show Depth

```golang
res, err := client.NewDepthService().Symbol("LTCBTC").
    Do(context.Background())
if err != nil {
    fmt.Println(err)
    return
}
fmt.Println(res)
```

#### List Klines

```golang
klines, err := client.NewKlinesService().Symbol("LTCBTC").
    Interval("15m").Do(context.Background())
if err != nil {
    fmt.Println(err)
    return
}
for _, k := range klines {
    fmt.Println(k)
}
```

#### List Aggregate Trades

```golang
trades, err := client.NewAggTradesService().
    Symbol("LTCBTC").StartTime(1508673256594).EndTime(1508673256595).
    Do(context.Background())
if err != nil {
    fmt.Println(err)
    return
}
for _, t := range trades {
    fmt.Println(t)
}
```

#### Get Account

```golang
res, err := client.NewGetAccountService().Do(context.Background())
if err != nil {
    fmt.Println(err)
    return
}
fmt.Println(res)
```

#### Start User Stream

```golang
res, err := client.NewStartUserStreamService().Do(context.Background())
if err != nil {
    fmt.Println(err)
    return
}
fmt.Println(res)
```

### Websocket

You don't need Client in websocket API. Just call binance.WsXxxServe(args, handler, errHandler).

> For delivery API you can use `delivery.WsXxxServe(args, handler, errHandler)`.

If you want to use a proxy, you can set `HTTPS_PROXY` or `HTTP_PROXY` in the environment variable, or you can call `SetWsProxyUrl` in the target packages within your code. Then you can call other websocket functions. For example:
```golang
binance.SetWsProxyUrl("http://127.0.0.1:7890")
binance.WsDepthServe("LTCBTC", wsDepthHandler, errHandler)
```

#### Depth

```golang
wsDepthHandler := func(event *binance.WsDepthEvent) {
    fmt.Println(event)
}
errHandler := func(err error) {
    fmt.Println(err)
}
doneC, stopC, err := binance.WsDepthServe("LTCBTC", wsDepthHandler, errHandler)
if err != nil {
    fmt.Println(err)
    return
}
// use stopC to exit
go func() {
    time.Sleep(5 * time.Second)
    stopC <- struct{}{}
}()
// remove this if you do not want to be blocked here
<-doneC
```

#### Kline

```golang
wsKlineHandler := func(event *binance.WsKlineEvent) {
    fmt.Println(event)
}
errHandler := func(err error) {
    fmt.Println(err)
}
doneC, _, err := binance.WsKlineServe("LTCBTC", "1m", wsKlineHandler, errHandler)
if err != nil {
    fmt.Println(err)
    return
}
<-doneC
```

#### Aggregate

```golang
wsAggTradeHandler := func(event *binance.WsAggTradeEvent) {
    fmt.Println(event)
}
errHandler := func(err error) {
    fmt.Println(err)
}
doneC, _, err := binance.WsAggTradeServe("LTCBTC", wsAggTradeHandler, errHandler)
if err != nil {
    fmt.Println(err)
    return
}
<-doneC
```

#### User Data

**⚠️ Deprecated:** Binance removed the spot listen key endpoints (`POST`/`PUT`/`DELETE /api/v3/userDataStream`) and the listen key streams on 2026-02-20, so `NewStartUserStreamService` and `WsUserDataServe` no longer work for spot. Use `WsUserDataServeSignature` instead. It subscribes over the WebSocket API with `userDataStream.subscribe.signature` and works with HMAC, RSA and Ed25519 keys.

**Recommended Method (Websocket API):**

```golang
import (
    "fmt"
    "os"
    "os/signal"
    "syscall"
    "github.com/adshao/go-binance/v2"
)

// Handler for user data events
userDataHandler := func(event *binance.WsUserDataEvent) {
    fmt.Printf("Event: %s, Time: %d\n", event.Event, event.Time)
    
    switch event.Event {
    case binance.UserDataEventTypeOutboundAccountPosition:
        fmt.Printf("Account Update: %+v\n", event.AccountUpdate)
    case binance.UserDataEventTypeBalanceUpdate:
        fmt.Printf("Balance Update: %+v\n", event.BalanceUpdate)
    case binance.UserDataEventTypeExecutionReport:
        fmt.Printf("Order Update: %+v\n", event.OrderUpdate)
    case binance.UserDataEventTypeListStatus:
        fmt.Printf("OCO Update: %+v\n", event.OCOUpdate)
    case binance.UserDataEventTypeExternalLockUpdate:
        fmt.Printf("External Lock Update: %+v\n", event.ExternalLockUpdate)
    case binance.UserDataEventTypeEventStreamTerminated:
        fmt.Println("Stream terminated by Binance, subscribe again")
    }
}

// A rejected subscription (for example an invalid signature) is reported here
// as a *common.APIError.
errHandler := func(err error) {
    fmt.Println(err)
}

// Connect using signature-based authentication (recommended)
doneC, stopC, err := binance.WsUserDataServeSignature(
    apiKey,           // Your API key
    secretKey,        // Your secret key
    keyType,          // "HMAC", "RSA", or "ED25519" (empty string for HMAC)
    timeOffset,       // Time offset in milliseconds (usually 0)
    userDataHandler,  // Event handler
    errHandler,       // Error handler
)
if err != nil {
    fmt.Println(err)
    return
}
<-doneC
```

**Ed25519 session authentication:**

With an Ed25519 API key you can instead authenticate the websocket session once. `WsUserDataServeLogon` sends `session.logon` signed with your private key and then subscribes with `userDataStream.subscribe`. Binance supports session authentication for Ed25519 keys only; for HMAC and RSA keys keep using `WsUserDataServeSignature`.

```golang
privateKey, err := os.ReadFile("ed25519-private-key.pem") // PEM-encoded PKCS#8 private key
if err != nil {
    fmt.Println(err)
    return
}

doneC, stopC, err := binance.WsUserDataServeLogon(
    apiKey,             // API key registered with the Ed25519 public key
    string(privateKey), // Ed25519 private key in PEM format
    timeOffset,         // Time offset in milliseconds (usually 0)
    userDataHandler,    // Event handler
    errHandler,         // Error handler
)
if err != nil {
    // a rejected logon is returned here as a *common.APIError
    fmt.Println(err)
    return
}
<-doneC
```

#### Setting Server Time

Your system time may be incorrect and you may use following function to set the time offset based off Binance Server Time:

```golang
// use the client future for Futures
client.NewSetServerTimeService().Do(context.Background())
```

Or you can also overwrite the `TimeOffset` yourself:

```golang
client.TimeOffset = 123
```

### Testnet

You can use the testnet by enabling the corresponding flag.

> Note that you can't use your regular API and Secret keys for the testnet. You have to create an account on
> the testnet websites : [https://testnet.binancefuture.com/](https://testnet.binancefuture.com/) for futures and delivery
> or [https://testnet.binance.vision/](https://testnet.binance.vision/) for the Spot Test Network.

#### Spot

Use the `binance.UseTestnet` flag before calling the client creation and the websockets methods.

```go
import (
    "github.com/adshao/go-binance/v2"
)

binance.UseTestnet = true
client := binance.NewClient(apiKey, secretKey)
```

Use the `binance.UseUSDomain` flag to switch domain to binance.us, including both client creation and the wesockets methods.
```go
import (
    "github.com/adshao/go-binance/v2"
)

binance.UseUSDomain = true
client := binance.NewClient(apiKey, secretKey)
```


#### Futures (usd(s)-m futures)

Use the `futures.UseTestnet` flag before calling the client creation and the websockets methods

```go
import (
    "github.com/adshao/go-binance/v2/futures"
)

futures.UseTestnet = true
BinanceClient = futures.NewClient(ApiKey, SecretKey)
```

#### Delivery (coin-m futures)

Use the `delivery.UseTestnet` flag before calling the client creation and the websockets methods

```go
import (
    "github.com/adshao/go-binance/v2/delivery"
)

delivery.UseTestnet = true
BinanceClient = delivery.NewClient(ApiKey, SecretKey)
```

#### Websocket client
##### Order place
##### Async write/read
```go
func main() {
    orderPlaceService, _ := futures.NewOrderPlaceWsService(apiKey, secretKey)
    
    ctx, cancel := context.WithCancel(context.Background())
    
    c := make(chan os.Signal, 1)
    signal.Notify(c, os.Interrupt)
    go func() {
        select {
            case <-c:
            cancel()
        }
    }()

    request := futures.NewOrderPlaceWsRequest()
    request.
        Symbol("BTCUSDT").
        Side(futures.SideTypeSell).
        Type(futures.OrderTypeLimit).
        Price("68198.00").
        Quantity("0.002").
        TimeInForce(futures.TimeInForceTypeGTC)

    // sender
    go func() {
        for {
            select {
            case <-ctx.Done():
                return
            default:
                err := orderPlaceService.Do("id", request)
                if err != nil {
                    return
                }
            }
        }
    }()

    wg := &sync.WaitGroup{}
    wg.Add(1)
    go listenOrderPlaceResponse(ctx, wg, orderPlaceService)
    wg.Wait()

    log.Println("exit")
}

func listenOrderPlaceResponse(ctx context.Context, wg *sync.WaitGroup, orderPlaceService *futures.OrderPlaceWsService) {
    defer wg.Done()

    go func() {
        for msg := range orderPlaceService.GetReadChannel() {
            log.Println("order place response", string(msg))
        }
    }()

    go func() {
        for err := range orderPlaceService.GetReadErrorChannel() {
            log.Println("order place error", err)
        }
    }()

    select {
    case <-ctx.Done():
        orderPlaceService.ReceiveAllDataBeforeStop(10 * time.Second)
    }
}
```
##### Sync write/read
```go
func main() {
    orderPlaceService, _ := futures.NewOrderPlaceWsService(apiKey, secretKey)

    id := "some-id"
    request := futures.NewOrderPlaceWsRequest()
    request.
        Symbol("BTCUSDT").
        Side(futures.SideTypeSell).
        Type(futures.OrderTypeLimit).
        Price("68198.00").
        Quantity("0.002").
        TimeInForce(futures.TimeInForceTypeGTC)

    response, err := orderPlaceService.SyncDo(id, request)
    if err != nil {
        log.Fatal(err)
    }

    // handle response
}
```

## Star history

[![Star History Chart](https://api.star-history.com/svg?repos=ccxt/go-binance&type=Date)](https://star-history.com/#ccxt/go-binance&Date)

## Check out some of the other packages

- Check out [CCXT](https://github.com/ccxt/ccxt)  for more than 100 crypto exchanges with a unified trading API in 5 different languages.
- Check out [Python-Binance](https://github.com/sammchardy/python-binance) for a complete Python Wrapper.
- Check out [Node-Binance-API](https://github.com/carlosmiei/node-binance-api) for a node.js sdk.
- Check out [Binance-Trade-Bot](https://github.com/ccxt/binance-trade-bot) for a binance bot in python

## Available methods

Every REST endpoint is exposed as a service created from a client (`client.NewXXXService()`), configured with chained setters and executed with `Do(ctx)`. Websocket streams are package-level `WsXXXServe` functions. The lists below are grouped by package; expand a section to see its methods.

### Spot, Margin, Wallet & SAPI (`github.com/adshao/go-binance/v2`)

<details>
<summary>REST API: 197 methods</summary>

- `NewPingService()` — `GET /api/v3/ping`
- `NewServerTimeService()` — `GET /api/v3/time`
- `NewSetServerTimeService()` — syncs `client.TimeOffset` with the server time
- `NewDepthService()` — `GET /api/v3/depth`
- `NewAggTradesService()` — `GET /api/v3/aggTrades`
- `NewRecentTradesService()` — `GET /api/v1/trades`
- `NewKlinesService()` — `GET /api/v3/klines`
- `NewUiKlinesService()` — `GET /api/v3/uiKlines`
- `NewListPriceChangeStatsService()` — `GET /api/v3/ticker/24hr`
- `NewListPricesService()` — `GET /api/v3/ticker/price`
- `NewTradingDayTickerService()` — `GET /api/v3/ticker/tradingDay`
- `NewListBookTickersService()` — `GET /api/v3/ticker/bookTicker`
- `NewListSymbolTickerService()` — `GET /api/v3/ticker`
- `NewCreateOrderService()` — `POST /api/v3/order`, `POST /api/v3/order/test`
- `NewCreateOCOService()` — `POST /api/v3/order/oco`
- `NewCancelOCOService()` — `DELETE /api/v3/orderList`
- `NewGetOrderService()` — `GET /api/v3/order`
- `NewCancelOrderService()` — `DELETE /api/v3/order`
- `NewCancelReplaceOrderService()` — `POST /api/v3/order/cancelReplace`
- `NewCancelOpenOrdersService()` — `DELETE /api/v3/openOrders`
- `NewListOpenOrdersService()` — `GET /api/v3/openOrders`
- `NewListOpenOcoService()` — `GET /api/v3/openOrderList`
- `NewListOrdersService()` — `GET /api/v3/allOrders`
- `NewGetAccountService()` — `GET /api/v3/account`
- `NewGetCommissionRatesService()` — `GET /api/v3/account/commission`
- `NewGetAPIKeyPermission()` — `GET /sapi/v1/account/apiRestrictions`
- `NewSavingFlexibleProductPositionsService()` — `GET /sapi/v1/lending/daily/token/position`
- `NewSavingFixedProjectPositionsService()` — `GET /sapi/v1/lending/project/position/list`
- `NewListSavingsFlexibleProductsService()` — `GET /sapi/v1/lending/daily/product/list`
- `NewPurchaseSavingsFlexibleProductService()` — `POST /sapi/v1/lending/daily/purchase`
- `NewRedeemSavingsFlexibleProductService()` — `POST /sapi/v1/lending/daily/redeem`
- `NewListSavingsFixedAndActivityProductsService()` — `GET /sapi/v1/lending/project/list`
- `NewGetAccountSnapshotService()` — `GET /sapi/v1/accountSnapshot`
- `NewListTradesService()` — `GET /api/v3/myTrades`
- `NewHistoricalTradesService()` — `GET /api/v3/historicalTrades`
- `NewListDepositsService()` — `GET /sapi/v1/capital/deposit/hisrec`
- `NewGetDepositAddressService()` — `GET /sapi/v1/capital/deposit/address`
- `NewCreateWithdrawService()` — `POST /sapi/v1/capital/withdraw/apply`
- `NewListWithdrawsService()` — `GET /sapi/v1/capital/withdraw/history`
- `NewStartUserStreamService()` — `POST /api/v3/userDataStream` (deprecated: endpoint removed by Binance)
- `NewKeepaliveUserStreamService()` — `PUT /api/v3/userDataStream` (deprecated: endpoint removed by Binance)
- `NewCloseUserStreamService()` — `DELETE /api/v3/userDataStream` (deprecated: endpoint removed by Binance)
- `NewExchangeInfoService()` — `GET /api/v3/exchangeInfo`
- `NewRateLimitService()` — `GET /api/v3/rateLimit/order`
- `NewGetAssetDetailService()` — `GET /sapi/v1/asset/assetDetail`
- `NewWalletBalanceService()` — `GET /sapi/v1/asset/wallet/balance`
- `NewGetFundingAssetService()` — `POST /sapi/v1/asset/get-funding-asset`
- `NewAveragePriceService()` — `GET /api/v3/avgPrice`
- `NewMarginTransferService()` — `POST /sapi/v1/margin/transfer`
- `NewMarginLoanService()` — `POST /sapi/v1/margin/loan`
- `NewMarginRepayService()` — `POST /sapi/v1/margin/repay`
- `NewMarginBorrowRepayService()` — `POST /sapi/v1/margin/borrow-repay`
- `NewListMarginBorrowRepayService()` — `GET /sapi/v1/margin/borrow-repay`
- `NewCreateMarginOrderService()` — `POST /sapi/v1/margin/order`
- `NewCancelMarginOrderService()` — `DELETE /sapi/v1/margin/order`
- `NewCancelAllMarginOrdersService()` — `DELETE /sapi/v1/margin/openOrders`
- `NewCreateMarginOCOService()` — `POST /sapi/v1/margin/order/oco`
- `NewCancelMarginOCOService()` — `DELETE /sapi/v1/margin/orderList`
- `NewGetMarginOrderService()` — `GET /sapi/v1/margin/order`
- `NewListMarginLoansService()` — `GET /sapi/v1/margin/loan`
- `NewListMarginRepaysService()` — `GET /sapi/v1/margin/repay`
- `NewGetMarginAccountService()` — `GET /sapi/v1/margin/account`
- `NewGetIsolatedMarginAccountService()` — `GET /sapi/v1/margin/isolated/account`
- `NewIsolatedMarginTransferService()` — `POST /sapi/v1/margin/isolated/transfer`
- `NewGetMarginAssetService()` — `GET /sapi/v1/margin/asset`
- `NewGetMarginPairService()` — `GET /sapi/v1/margin/pair`
- `NewGetMarginAllPairsService()` — `GET /sapi/v1/margin/allPairs`
- `NewGetMarginPriceIndexService()` — `GET /sapi/v1/margin/priceIndex`
- `NewListMarginOpenOrdersService()` — `GET /sapi/v1/margin/openOrders`
- `NewListMarginOrdersService()` — `GET /sapi/v1/margin/allOrders`
- `NewListMarginTradesService()` — `GET /sapi/v1/margin/myTrades`
- `NewGetMaxBorrowableService()` — `GET /sapi/v1/margin/maxBorrowable`
- `NewGetMaxTransferableService()` — `GET /sapi/v1/margin/maxTransferable`
- `NewStartMarginUserStreamService()` — `POST /sapi/v1/userDataStream` (deprecated: endpoint removed by Binance)
- `NewKeepaliveMarginUserStreamService()` — `PUT /sapi/v1/userDataStream` (deprecated: endpoint removed by Binance)
- `NewCloseMarginUserStreamService()` — `DELETE /sapi/v1/userDataStream` (deprecated: endpoint removed by Binance)
- `NewStartIsolatedMarginUserStreamService()` — `POST /sapi/v1/userDataStream/isolated` (deprecated: endpoint removed by Binance)
- `NewKeepaliveIsolatedMarginUserStreamService()` — `PUT /sapi/v1/userDataStream/isolated` (deprecated: endpoint removed by Binance)
- `NewCloseIsolatedMarginUserStreamService()` — `DELETE /sapi/v1/userDataStream/isolated` (deprecated: endpoint removed by Binance)
- `NewMarginInterestHistoryService()` — `GET /sapi/v1/margin/interestHistory`
- `NewMarginInterestRateHistoryService()` — `GET /sapi/v1/margin/interestRateHistory`
- `NewMarginNextHourlyInterestRateService()` — `GET /sapi/v1/margin/next-hourly-interest-rate`
- `NewMarginAvailableInventoryService()` — `GET /sapi/v1/margin/available-inventory`
- `NewFuturesTransferService()` — `POST /sapi/v1/futures/transfer`
- `NewListFuturesTransferService()` — `GET /sapi/v1/futures/transfer`
- `NewListDustLogService()` — `GET /sapi/v1/asset/dribblet`
- `NewDustTransferService()` — `POST /sapi/v1/asset/dust`
- `NewListDustService()` — `POST /sapi/v1/asset/dust-btc`
- `NewTransferToSubAccountService()` — `POST /sapi/v1/sub-account/transfer/subToSub`
- `NewSubaccountAssetsService()` — `GET /sapi/v3/sub-account/assets`
- `NewSubaccountSpotSummaryService()` — `GET /sapi/v1/sub-account/spotSummary`
- `NewSubaccountDepositAddressService()` — `GET /sapi/v1/capital/deposit/subAddress`
- `NewAssetDividendService()` — `GET /sapi/v1/asset/assetDividend`
- `NewUserUniversalTransferService()` — `POST /sapi/v1/asset/transfer`
- `NewGetAllCoinsInfoService()` — `GET /sapi/v1/capital/config/getall`
- `NewGetAllMarginAssetsService()` — `GET /sapi/v1/margin/allAssets`
- `NewFiatDepositWithdrawHistoryService()` — `GET /sapi/v1/fiat/orders`
- `NewFiatPaymentsHistoryService()` — `GET /sapi/v1/fiat/payments`
- `NewPayTradeHistoryService()` — `GET /sapi/v1/pay/transactions`
- `NewSpotRebateHistoryService()` — `GET /sapi/v1/rebate/taxQuery`
- `NewConvertTradeHistoryService()` — `GET /sapi/v1/convert/tradeFlow`
- `NewConvertExchangeInfoService()` — `GET /sapi/v1/convert/exchangeInfo`
- `NewConvertAssetInfoService()` — `GET /sapi/v1/convert/assetInfo`
- `NewConvertQuoteService()` — `POST /sapi/v1/convert/getQuote`
- `NewConvertAcceptQuoteService()` — `POST /sapi/v1/convert/acceptQuote`
- `NewConvertOrderStatusService()` — `GET /sapi/v1/convert/orderStatus`
- `NewGetIsolatedMarginAllPairsService()` — `GET /sapi/v1/margin/isolated/allPairs`
- `NewInterestHistoryService()` — `GET /sapi/v1/lending/union/interestHistory`
- `NewTradeFeeService()` — `GET /sapi/v1/asset/tradeFee`
- `NewC2CTradeHistoryService()` — `GET /sapi/v1/c2c/orderMatch/listUserOrderHistory`
- `NewStakingProductPositionService()` — `GET /sapi/v1/staking/position`
- `NewStakingHistoryService()` — `GET /sapi/v1/staking/stakingRecord`
- `NewGetAllLiquidityPoolService()` — `GET /sapi/v1/bswap/pools`
- `NewGetLiquidityPoolDetailService()` — `GET /sapi/v1/bswap/liquidity`
- `NewAddLiquidityPreviewService()` — `GET /sapi/v1/bswap/addLiquidityPreview`
- `NewGetSwapQuoteService()` — `GET /sapi/v1/bswap/quote`
- `NewSwapService()` — `POST /sapi/v1/bswap/swap`
- `NewAddLiquidityService()` — `POST /sapi/v1/bswap/liquidityAdd`
- `NewGetUserSwapRecordsService()` — `GET /sapi/v1/bswap/swap`
- `NewClaimRewardService()` — `POST /sapi/v1/bswap/claimRewards`
- `NewRemoveLiquidityService()` — `POST /sapi/v1/bswap/liquidityRemove`
- `NewQueryClaimedRewardHistoryService()` — `GET /sapi/v1/bswap/claimedHistory`
- `NewGetBNBBurnService()` — `GET /sapi/v1/bnbBurn`
- `NewToggleBNBBurnService()` — `POST /sapi/v1/bnbBurn`
- `NewInternalUniversalTransferService()` — `POST /sapi/v1/sub-account/universalTransfer`
- `NewInternalUniversalTransferHistoryService()` — `GET /sapi/v1/sub-account/universalTransfer`
- `NewSubAccountListService()` — `GET /sapi/v1/sub-account/list`
- `NewGetUserAsset()` — `POST /sapi/v3/asset/getUserAsset`
- `NewManagedSubAccountDepositService()` — `POST /sapi/v1/managed-subaccount/deposit`
- `NewManagedSubAccountWithdrawalService()` — `POST /sapi/v1/managed-subaccount/withdraw`
- `NewManagedSubAccountAssetsService()` — `GET /sapi/v1/managed-subaccount/asset`
- `NewSubAccountFuturesAccountService()` — `GET /sapi/v1/sub-account/futures/account`
- `NewSubAccountFuturesSummaryV1Service()` — `GET /sapi/v1/sub-account/futures/accountSummary`
- `NewSubAccountFuturesTransferV1Service()` — `POST /sapi/v1/sub-account/futures/transfer`
- `NewSubAccountTransferHistoryService()` — `GET /sapi/v1/sub-account/transfer/subUserHistory`
- `NewListUserUniversalTransferService()` — `GET /sapi/v1/asset/transfer`
- `NewCreateVirtualSubAccountService()` — `POST /sapi/v1/sub-account/virtualSubAccount`
- `NewSubAccountSpotTransferHistoryService()` — `GET /sapi/v1/sub-account/sub/transfer/history`
- `NewSubAccountFuturesTransferHistoryService()` — `GET /sapi/v1/sub-account/futures/internalTransfer`
- `NewSubAccountDepositRecordService()` — `GET /sapi/v1/capital/deposit/subHisrec`
- `NewSubAccountMarginFuturesStatusService()` — `GET /sapi/v1/sub-account/status`
- `NewSubAccountMarginEnableService()` — `POST /sapi/v1/sub-account/margin/enable`
- `NewSubAccountMarginAccountInfoService()` — `GET /sapi/v1/sub-account/margin/account`
- `NewSubAccountMarginAccountSummaryService()` — `GET /sapi/v1/sub-account/margin/accountSummary`
- `NewSubAccountFuturesEnableService()` — `POST /sapi/v1/sub-account/futures/enable`
- `NewSubAccountFuturesAccountSummaryService()` — `GET /sapi/v2/sub-account/futures/accountSummary`
- `NewSubAccountFuturesPositionsService()` — `GET /sapi/v2/sub-account/futures/positionRisk`
- `NewSubAccountMarginTransferService()` — `POST /sapi/v1/sub-account/margin/transfer`
- `NewSubAccountTransferSubToMasterService()` — `POST /sapi/v1/sub-account/transfer/subToMaster`
- `NewSubAccountUniversalTransferService()` — `POST /sapi/v1/sub-account/universalTransfer`
- `NewSubAccUniversalTransferHistoryService()` — `GET /sapi/v1/sub-account/universalTransfer`
- `NewSubAccountBlvtEnableService()` — `POST /sapi/v1/sub-account/blvt/enable`
- `NewSubAccountApiIpRestrictionService()` — `GET /sapi/v1/sub-account/subAccountApi/ipRestriction`
- `NewSubAccountApiDeleteIpRestrictionService()` — `DELETE /sapi/v1/sub-account/subAccountApi/ipRestriction/ipList`
- `NewSubAccountApiAddIpRestrictionService()` — `POST /sapi/v1/sub-account/subAccountApi/ipRestriction`
- `NewManagedSubAccountWithdrawService()` — `POST /sapi/v1/managed-subaccount/withdraw`
- `NewManagedSubAccountSnapshotService()` — `GET /sapi/v1/managed-subaccount/accountSnapshot`
- `NewManagedSubAccountQueryTransferLogForInvestorService()` — `GET /sapi/v1/managed-subaccount/queryTransLogForInvestor`
- `NewManagedSubAccountQueryTransferLogForTradeParentService()` — `GET /sapi/v1/managed-subaccount/queryTransLogForTradeParent`
- `NewManagedSubAccountQueryFuturesAssetService()` — `GET /sapi/v1/managed-subaccount/fetch-future-asset`
- `NewManagedSubAccountQueryMarginAssetService()` — `GET /sapi/v1/managed-subaccount/marginAsset`
- `NewSubAccountAssetService()` — `GET /sapi/v4/sub-account/assets`
- `NewManagedSubAccountInfoService()` — `GET /sapi/v1/managed-subaccount/info`
- `NewManagedSubAccountDepositAddressService()` — `GET /sapi/v1/managed-subaccount/deposit/address`
- `NewSubAccountOptionsEnableService()` — `POST /sapi/v1/sub-account/eoptions/enable`
- `NewManagedSubAccountQueryTransferLogService()` — `GET /sapi/v1/managed-subaccount/query-trans-log`
- `NewSubAccountFuturesInternalTransferService()` — `POST /sapi/v1/sub-account/futures/internalTransfer`
- `NewSubAccountTransactionStatisticsService()` — `GET /sapi/v1/sub-account/transaction-statistics`
- `NewSubAccountFuturesAccountV2Service()` — `GET /sapi/v2/sub-account/futures/account`
- `NewFuturesOrderBookHistoryService()` — `GET /sapi/v1/futures/histDataLink`
- `NewCreateFuturesAlgoVpOrderService()` — `POST /sapi/v1/algo/futures/newOrderVp`
- `NewCreateFuturesAlgoTwapOrderService()` — `POST /sapi/v1/algo/futures/newOrderTwap`
- `NewListOpenFuturesAlgoOrdersService()` — `GET /sapi/v1/algo/futures/openOrders`
- `NewListHistoryFuturesAlgoOrdersService()` — `GET /sapi/v1/algo/futures/historicalOrders`
- `NewCancelFuturesAlgoOrderService()` — `DELETE /sapi/v1/algo/futures/order`
- `NewGetFuturesAlgoSubOrdersService()` — `GET /sapi/v1/algo/futures/subOrders`
- `NewSimpleEarnService().GetAccount()` — `GET /sapi/v1/simple-earn/account`
- `NewSimpleEarnService().FlexibleService().ListProduct()` — `GET /sapi/v1/simple-earn/flexible/list`
- `NewSimpleEarnService().FlexibleService().GetPosition()` — `GET /sapi/v1/simple-earn/flexible/position`
- `NewSimpleEarnService().FlexibleService().GetLeftQuote()` — `GET /sapi/v1/simple-earn/flexible/personalLeftQuota`
- `NewSimpleEarnService().FlexibleService().Subscribe()` — `POST /sapi/v1/simple-earn/flexible/subscribe`
- `NewSimpleEarnService().FlexibleService().Redeem()` — `POST /sapi/v1/simple-earn/flexible/redeem`
- `NewSimpleEarnService().FlexibleService().SetAutoSubscribe()` — `POST /sapi/v1/simple-earn/flexible/setAutoSubscribe`
- `NewSimpleEarnService().FlexibleService().PreviewSubscribe()` — `GET /sapi/v1/simple-earn/flexible/subscriptionPreview`
- `NewSimpleEarnService().LockedService().ListProduct()` — `GET /sapi/v1/simple-earn/locked/list`
- `NewSimpleEarnService().LockedService().GetPosition()` — `GET /sapi/v1/simple-earn/locked/position`
- `NewSimpleEarnService().LockedService().GetLeftQuote()` — `GET /sapi/v1/simple-earn/locked/personalLeftQuota`
- `NewSimpleEarnService().LockedService().Subscribe()` — `POST /sapi/v1/simple-earn/locked/subscribe`
- `NewSimpleEarnService().LockedService().Redeem()` — `POST /sapi/v1/simple-earn/locked/redeem`
- `NewSimpleEarnService().LockedService().SetAutoSubscribe()` — `POST /sapi/v1/simple-earn/locked/setAutoSubscribe`
- `NewSimpleEarnService().LockedService().PreviewSubscribe()` — `GET /sapi/v1/simple-earn/locked/subscriptionPreview`
- `NewSimpleEarnService().LockedService().SetRedeemOption()` — `POST /sapi/v1/simple-earn/locked/setRedeemOption`
- `NewDualInvestmentService().ListProductService()` — `GET /sapi/v1/dci/product/list`
- `NewDualInvestmentService().ListPositionService()` — `GET /sapi/v1/dci/product/positions`
- `NewDualInvestmentService().GetAccountService()` — `GET /sapi/v1/dci/product/accounts`
- `NewDualInvestmentService().SubscribeService()` — `POST /sapi/v1/dci/product/subscribe`
- `NewDualInvestmentService().EditAutoCompoundStatusService()` — `POST /sapi/v1/dci/product/auto_compound/edit-status`

</details>

<details>
<summary>Websocket streams: 26 functions</summary>

- `WsPartialDepthServe`
- `WsPartialDepthServe100Ms`
- `WsCombinedPartialDepthServe`
- `WsDepthServe`
- `WsDepthServe100Ms`
- `WsCombinedDepthServe`
- `WsCombinedDepthServe100Ms`
- `WsCombinedKlineServe`
- `WsCombinedKlineServeMultiInterval`
- `WsKlineServe`
- `WsAggTradeServe`
- `WsCombinedAggTradeServe`
- `WsTradeServe`
- `WsCombinedTradeServe`
- `WsUserDataServe` (deprecated: use `WsUserDataServeSignature`)
- `WsUserDataServeSignature`
- `WsUserDataServeLogon`
- `WsCombinedMarketStatServe`
- `WsMarketStatServe`
- `WsAllMarketsStatServe`
- `WsAllMiniMarketsStatServe`
- `WsBookTickerServe`
- `WsCombinedBookTickerServe`
- `WsAllBookTickerServe`
- `WsApiInitReadWriteConn`
- `WsAnnouncementServe`

</details>

<details>
<summary>Websocket API: 10 services</summary>

- `NewOrderCreateWsService` — `Do`, `SyncDo`
- `NewOrderListCreateWsService` — `Do`, `SyncDo`
- `NewOrderListPlaceWsService` — `Do`, `SyncDo`
- `NewOrderListPlaceOtoWsService` — `Do`, `SyncDo`
- `NewOrderListPlaceOtocoWsService` — `Do`, `SyncDo`
- `NewOrderListCancelWsService` — `Do`, `SyncDo`
- `NewSorOrderPlaceWsService` — `Do`, `SyncDo`
- `NewSorOrderTestWsService` — `Do`, `SyncDo`
- `NewAlgoOrderCancelWsService` — `Do`, `SyncDo`
- `NewAlgoOrderPlaceWsService` — `SyncDo`

</details>

### USDⓈ-M Futures (`github.com/adshao/go-binance/v2/futures`)

<details>
<summary>REST API: 80 methods</summary>

- `NewPingService()` — `GET /fapi/v1/ping`
- `NewServerTimeService()` — `GET /fapi/v1/time`
- `NewSetServerTimeService()` — syncs `client.TimeOffset` with the server time
- `NewDepthService()` — `GET /fapi/v1/depth`
- `NewAggTradesService()` — `GET /fapi/v1/aggTrades`
- `NewRecentTradesService()` — `GET /fapi/v1/trades`
- `NewKlinesService()` — `GET /fapi/v1/klines`
- `NewContinuousKlinesService()` — `GET /fapi/v1/continuousKlines`
- `NewIndexPriceKlinesService()` — `GET /fapi/v1/indexPriceKlines`
- `NewMarkPriceKlinesService()` — `GET /fapi/v1/markPriceKlines`
- `NewListPriceChangeStatsService()` — `GET /fapi/v1/ticker/24hr`
- `NewListPricesService()` — `GET /fapi/v2/ticker/price`
- `NewListBookTickersService()` — `GET /fapi/v1/ticker/bookTicker`
- `NewCreateOrderService()` — `POST /fapi/v1/order`
- `NewModifyOrderService()` — `PUT /fapi/v1/order`
- `NewCreateBatchOrdersService()` — `POST /fapi/v1/batchOrders`
- `NewModifyBatchOrdersService()` — `PUT /fapi/v1/batchOrders`
- `NewGetOrderService()` — `GET /fapi/v1/order`
- `NewCancelOrderService()` — `DELETE /fapi/v1/order`
- `NewCancelAllOpenOrdersService()` — `DELETE /fapi/v1/allOpenOrders`
- `NewCancelMultipleOrdersService()` — `DELETE /fapi/v1/batchOrders`
- `NewGetOpenOrderService()` — `GET /fapi/v1/openOrder`
- `NewListOpenOrdersService()` — `GET /fapi/v1/openOrders`
- `NewListOrdersService()` — `GET /fapi/v1/allOrders`
- `NewGetAccountService()` — `GET /fapi/v2/account`
- `NewGetAccountV3Service()` — `GET /fapi/v3/account`
- `NewGetBalanceService()` — `GET /fapi/v3/balance`
- `NewGetAccountConfigService()` — `GET /fapi/v1/accountConfig`
- `NewGetSymbolConfigService()` — `GET /fapi/v1/symbolConfig`
- `NewGetPositionRiskService()` — `GET /fapi/v2/positionRisk`
- `NewGetPositionRiskV3Service()` — `GET /fapi/v3/positionRisk`
- `NewGetPositionMarginHistoryService()` — `GET /fapi/v1/positionMargin/history`
- `NewGetIncomeHistoryService()` — `GET /fapi/v1/income`
- `NewHistoricalTradesService()` — `GET /fapi/v1/historicalTrades`
- `NewListAccountTradeService()` — `GET /fapi/v1/userTrades`
- `NewStartUserStreamService()` — `POST /fapi/v1/listenKey`
- `NewKeepaliveUserStreamService()` — `PUT /fapi/v1/listenKey`
- `NewCloseUserStreamService()` — `DELETE /fapi/v1/listenKey`
- `NewExchangeInfoService()` — `GET /fapi/v1/exchangeInfo`
- `NewPremiumIndexService()` — `GET /fapi/v1/premiumIndex`
- `NewPremiumIndexKlinesService()` — `GET /fapi/v1/premiumIndexKlines`
- `NewFundingRateService()` — `GET /fapi/v1/fundingRate`
- `NewFundingRateInfoService()` — `GET /fapi/v1/fundingInfo`
- `NewListUserLiquidationOrdersService()` — `GET /fapi/v1/forceOrders`
- `NewListLiquidationOrdersService()` — `GET /fapi/v1/allForceOrders`
- `NewChangeLeverageService()` — `POST /fapi/v1/leverage`
- `NewGetLeverageBracketService()` — `GET /fapi/v1/leverageBracket`
- `NewChangeMarginTypeService()` — `POST /fapi/v1/marginType`
- `NewUpdatePositionMarginService()` — `POST /fapi/v1/positionMargin`
- `NewChangePositionModeService()` — `POST /fapi/v1/positionSide/dual`
- `NewGetPositionModeService()` — `GET /fapi/v1/positionSide/dual`
- `NewChangeMultiAssetModeService()` — `POST /fapi/v1/multiAssetsMargin`
- `NewGetMultiAssetModeService()` — `GET /fapi/v1/multiAssetsMargin`
- `NewGetRebateNewUserService()` — `GET /fapi/v1/apiReferral/ifNewUser`
- `NewCommissionRateService()` — `GET /fapi/v1/commissionRate`
- `NewGetOpenInterestService()` — `GET /fapi/v1/openInterest`
- `NewOpenInterestStatisticsService()` — `GET /futures/data/openInterestHist`
- `NewLongShortRatioService()` — `GET /futures/data/globalLongShortAccountRatio`
- `NewDeliveryPriceService()` — `GET /futures/data/delivery-price`
- `NewTopLongShortAccountRatioService()` — `GET /futures/data/topLongShortAccountRatio`
- `NewTopLongShortPositionRatioService()` — `GET /futures/data/topLongShortPositionRatio`
- `NewTakerLongShortRatioService()` — `GET /futures/data/takerlongshortRatio`
- `NewBasisService()` — `GET /futures/data/basis`
- `NewIndexInfoService()` — `GET /fapi/v1/indexInfo`
- `NewAssetIndexService()` — `GET /fapi/v1/assetIndex`
- `NewConstituentsService()` — `GET /fapi/v1/constituents`
- `NewLvtKlinesService()` — `GET /futures/v1/lvtKlines`
- `NewGetFeeBurnService()` — `GET /fapi/v1/feeBurn`
- `NewFeeBurnService()` — `POST /fapi/v1/feeBurn`
- `NewListConvertExchangeInfoService()` — `GET /fapi/v1/convert/exchangeInfo`
- `NewCreateConvertQuoteService()` — `POST /fapi/v1/convert/getQuote`
- `NewConvertAcceptService()` — `POST /fapi/v1/convert/acceptQuote`
- `NewGetConvertStatusService()` — `GET /fapi/v1/convert/orderStatus`
- `NewApiTradingStatusService()` — `GET /fapi/v1/apiTradingStatus`
- `NewCreateAlgoOrderService()` — `POST /fapi/v1/algoOrder`
- `NewCancelAlgoOrderService()` — `DELETE /fapi/v1/algoOrder`
- `NewCancelAllAlgoOpenOrdersService()` — `DELETE /fapi/v1/algoOpenOrders`
- `NewGetAlgoOrderService()` — `GET /fapi/v1/algoOrder`
- `NewListOpenAlgoOrdersService()` — `GET /fapi/v1/openAlgoOrders`
- `NewListAllAlgoOrdersService()` — `GET /fapi/v1/allAlgoOrders`

</details>

<details>
<summary>Websocket streams: 38 functions</summary>

- `WsAggTradeServe`
- `WsCombinedAggTradeServe`
- `WsMarkPriceServe`
- `WsMarkPriceServeWithRate`
- `WsCombinedMarkPriceServe`
- `WsCombinedMarkPriceServeWithRate`
- `WsAllMarkPriceServe`
- `WsAllMarkPriceServeWithRate`
- `WsKlineServe`
- `WsCombinedKlineServe`
- `WsCombinedKlineServeMultiInterval`
- `WsContinuousKlineServe`
- `WsCombinedContinuousKlineServe`
- `WsMiniMarketTickerServe`
- `WsAllMiniMarketTickerServe`
- `WsMarketTickerServe`
- `WsAllMarketTickerServe`
- `WsBookTickerServe`
- `WsCombinedBookTickerServe`
- `WsAllBookTickerServe`
- `WsLiquidationOrderServe`
- `WsAllLiquidationOrderServe`
- `WsPartialDepthServe`
- `WsPartialDepthServeWithRate`
- `WsDiffDepthServe`
- `WsCombinedDepthServe`
- `WsCombinedDiffDepthServe`
- `WsDiffDepthServeWithRate`
- `WsBLVTInfoServe`
- `WsBLVTKlineServe`
- `WsCompositiveIndexServe`
- `WsContractInfoServe`
- `WsAssetIndexServe`
- `WsAllAssetIndexServe`
- `WsUserDataServe`
- `WsUserDataServeWithEvents`
- `WsUserDataServeMultiple`
- `WsApiInitReadWriteConn`

</details>

<details>
<summary>Websocket API: 4 services</summary>

- `NewWsAccountService` — `GetAccountBalance`, `GetAccountInfo`, `SyncGetAccountBalance`, `SyncGetAccountInfo`
- `NewOrderCancelWsService` — `Do`, `SyncDo`
- `NewOrderPlaceWsService` — `Do`, `SyncDo`
- `NewOrderStatusWsService` — `Do`, `SyncDo`

</details>

### COIN-M Futures (Delivery) (`github.com/adshao/go-binance/v2/delivery`)

<details>
<summary>REST API: 28 methods</summary>

- `NewPingService()` — `GET /dapi/v1/ping`
- `NewServerTimeService()` — `GET /dapi/v1/time`
- `NewSetServerTimeService()` — syncs `client.TimeOffset` with the server time
- `NewKlinesService()` — `GET /dapi/v1/klines`
- `NewListPriceChangeStatsService()` — `GET /dapi/v1/ticker/24hr`
- `NewListPricesService()` — `GET /dapi/v1/ticker/price`
- `NewListBookTickersService()` — `GET /dapi/v1/ticker/bookTicker`
- `NewStartUserStreamService()` — `POST /dapi/v1/listenKey`
- `NewKeepaliveUserStreamService()` — `PUT /dapi/v1/listenKey`
- `NewCloseUserStreamService()` — `DELETE /dapi/v1/listenKey`
- `NewExchangeInfoService()` — `GET /dapi/v1/exchangeInfo`
- `NewCreateOrderService()` — `POST /dapi/v1/order`
- `NewGetOrderService()` — `GET /dapi/v1/order`
- `NewCancelOrderService()` — `DELETE /dapi/v1/order`
- `NewCancelAllOpenOrdersService()` — `DELETE /dapi/v1/allOpenOrders`
- `NewListOpenOrdersService()` — `GET /dapi/v1/openOrders`
- `NewListOrdersService()` — `GET /dapi/v1/allOrders`
- `NewListLiquidationOrdersService()` — `GET /dapi/v1/allForceOrders`
- `NewGetAccountService()` — `GET /dapi/v1/account`
- `NewGetBalanceService()` — `GET /dapi/v1/balance`
- `NewGetPositionRiskService()` — `GET /dapi/v1/positionRisk`
- `NewChangeLeverageService()` — `POST /dapi/v1/leverage`
- `NewChangeMarginTypeService()` — `POST /dapi/v1/marginType`
- `NewUpdatePositionMarginService()` — `POST /dapi/v1/positionMargin`
- `NewChangePositionModeService()` — `POST /dapi/v1/positionSide/dual`
- `NewGetPositionModeService()` — `GET /dapi/v1/positionSide/dual`
- `NewGetFundingInfoService()` — `GET /dapi/v1/fundingInfo`
- `NewFundingRateService()` — `GET /dapi/v1/fundingRate`

</details>

<details>
<summary>Websocket streams: 21 functions</summary>

- `WsAggTradeServe`
- `WsIndexPriceServe`
- `WsMarkPriceServe`
- `WsPairMarkPriceServe`
- `WsKlineServe`
- `WsContinuousKlineServe`
- `WsIndexPriceKlineServe`
- `WsMarkPriceKlineServe`
- `WsMiniMarketTickerServe`
- `WsAllMiniMarketTickerServe`
- `WsMarketTickerServe`
- `WsAllMarketTickerServe`
- `WsBookTickerServe`
- `WsAllBookTickerServe`
- `WsLiquidationOrderServe`
- `WsAllLiquidationOrderServe`
- `WsPartialDepthServe`
- `WsPartialDepthServeWithRate`
- `WsDiffDepthServe`
- `WsDiffDepthServeWithRate`
- `WsUserDataServe`

</details>

### Options (`github.com/adshao/go-binance/v2/options`)

<details>
<summary>REST API: 31 methods</summary>

- `NewPingService()` — `GET /eapi/v1/ping`
- `NewServerTimeService()` — `GET /eapi/v1/time`
- `NewExchangeInfoService()` — `GET /eapi/v1/exchangeInfo`
- `NewDepthService()` — `GET /eapi/v1/depth`
- `NewTradesService()` — `GET /eapi/v1/trades`
- `NewHistoricalTradesService()` — `GET /eapi/v1/historicalTrades`
- `NewKlinesService()` — `GET /eapi/v1/klines`
- `NewMarkService()` — `GET /eapi/v1/mark`
- `NewTickerService()` — `GET /eapi/v1/ticker`
- `NewIndexService()` — `GET /eapi/v1/index`
- `NewExerciseHistoryService()` — `GET /eapi/v1/exerciseHistory`
- `NewOpenInterestService()` — `GET /eapi/v1/openInterest`
- `NewAccountService()` — `GET /eapi/v1/account`
- `NewCreateOrderService()` — `POST /eapi/v1/order`
- `NewCreateBatchOrdersService()` — `POST /eapi/v1/batchOrders`
- `NewGetOrderService()` — `GET /eapi/v1/order`
- `NewCancelOrderService()` — `DELETE /eapi/v1/order`
- `NewCancelBatchOrdersService()` — `DELETE /eapi/v1/batchOrders`
- `NewCancelAllOpenOrdersService()` — `DELETE /eapi/v1/allOpenOrders`
- `NewCancelAllOpenOrdersByUnderlyingService()` — `DELETE /eapi/v1/allOpenOrdersByUnderlying`
- `NewListOpenOrdersService()` — `GET /eapi/v1/openOrders`
- `NewHistoryOrdersService()` — `GET /eapi/v1/historyOrders`
- `NewPositionService()` — `GET /eapi/v1/position`
- `NewUserTradesService()` — `GET /eapi/v1/userTrades`
- `NewExercistRecordService()` — `GET /eapi/v1/exerciseRecord`
- `NewBillService()` — `GET /eapi/v1/bill`
- `NewIncomeDownloadIdService()` — `GET /eapi/v1/income/asyn`
- `NewIncomeDownloadLinkService()` — `GET /eapi/v1/income/id`
- `NewStartUserStreamService()` — `POST /eapi/v1/listenKey`
- `NewKeepaliveUserStreamService()` — `PUT /eapi/v1/listenKey`
- `NewCloseUserStreamService()` — `DELETE /eapi/v1/listenKey`

</details>

<details>
<summary>Websocket streams: 11 functions</summary>

- `WsTradeServe`
- `WsIndexServe`
- `WsMarkPriceServe`
- `WsKlineServe`
- `WsTickerServe`
- `WsTickerWithExpireServe`
- `WsOpenInterestServe`
- `WsOptionPairServe`
- `WsDepthServe`
- `WsCombinedServe`
- `WsUserDataServe`

</details>

### Portfolio Margin (`github.com/adshao/go-binance/v2/portfolio`)

<details>
<summary>REST API: 107 methods</summary>

- `NewPingService()` — `GET /papi/v1/ping`
- `NewGetBalanceService()` — `GET /papi/v1/balance`
- `NewGetAccountService()` — `GET /papi/v1/account`
- `NewGetMarginMaxBorrowService()` — `GET /papi/v1/margin/maxBorrowable`
- `NewGetMarginMaxWithdrawService()` — `GET /papi/v1/margin/maxWithdraw`
- `NewGetUMPositionRiskService()` — `GET /papi/v1/um/positionRisk`
- `NewGetCMPositionRiskService()` — `GET /papi/v1/cm/positionRisk`
- `NewChangeUMInitialLeverageService()` — `POST /papi/v1/um/leverage`
- `NewChangeCMInitialLeverageService()` — `POST /papi/v1/cm/leverage`
- `NewChangeUMPositionModeService()` — `POST /papi/v1/um/positionSide/dual`
- `NewChangeCMPositionModeService()` — `POST /papi/v1/cm/positionSide/dual`
- `NewGetUMPositionModeService()` — `GET /papi/v1/um/positionSide/dual`
- `NewGetCMPositionModeService()` — `GET /papi/v1/cm/positionSide/dual`
- `NewGetUMLeverageBracketService()` — `GET /papi/v1/um/leverageBracket`
- `NewGetCMLeverageBracketService()` — `GET /papi/v1/cm/leverageBracket`
- `NewGetUMTradingStatusService()` — `GET /papi/v1/um/apiTradingStatus`
- `NewGetUMCommissionRateService()` — `GET /papi/v1/um/commissionRate`
- `NewGetCMCommissionRateService()` — `GET /papi/v1/cm/commissionRate`
- `NewGetMarginLoanService()` — `GET /papi/v1/margin/marginLoan`
- `NewGetMarginRepayService()` — `GET /papi/v1/margin/repayLoan`
- `NewGetAutoRepayFuturesStatusService()` — `GET /papi/v1/repay-futures-switch`
- `NewChangeAutoRepayFuturesStatusService()` — `POST /papi/v1/repay-futures-switch`
- `NewGetMarginInterestHistoryService()` — `GET /papi/v1/margin/marginInterestHistory`
- `NewRepayFuturesNegativeBalanceService()` — `POST /papi/v1/repay-futures-negative-balance`
- `NewGetNegativeBalanceInterestHistoryService()` — `GET /papi/v1/portfolio/interest-history`
- `NewFundAutoCollectionService()` — `POST /papi/v1/auto-collection`
- `NewFundCollectionByAssetService()` — `POST /papi/v1/asset-collection`
- `NewBNBTransferService()` — `POST /papi/v1/bnb-transfer`
- `NewGetUMIncomeHistoryService()` — `GET /papi/v1/um/income`
- `NewGetCMIncomeHistoryService()` — `GET /papi/v1/cm/income`
- `NewGetUMAccountDetailService()` — `GET /papi/v1/um/account`
- `NewGetCMAccountDetailService()` — `GET /papi/v1/cm/account`
- `NewGetUMAccountConfigService()` — `GET /papi/v1/um/accountConfig`
- `NewGetUMSymbolConfigService()` — `GET /papi/v1/um/symbolConfig`
- `NewGetUMAccountDetailV2Service()` — `GET /papi/v2/um/account`
- `NewGetUMTradeHistoryDownloadIDService()` — `GET /papi/v1/um/trade/asyn`
- `NewGetUMTradeDownloadLinkService()` — `GET /papi/v1/um/trade/asyn/id`
- `NewGetUMOrderHistoryDownloadIDService()` — `GET /papi/v1/um/order/asyn`
- `NewGetUMOrderDownloadLinkService()` — `GET /papi/v1/um/order/asyn/id`
- `NewGetUMTransactionHistoryDownloadIDService()` — `GET /papi/v1/um/income/asyn`
- `NewGetUMTransactionDownloadLinkService()` — `GET /papi/v1/um/income/asyn/id`
- `NewGetRateLimitService()` — `GET /papi/v1/rateLimit/order`
- `NewGetNegativeBalanceExchangeRecordService()` — `GET /papi/v1/portfolio/negative-balance-exchange-record`
- `NewUMOrderService()` — `POST /papi/v1/um/order`
- `NewUMConditionalOrderService()` — `POST /papi/v1/um/conditional/order`
- `NewCMOrderService()` — `POST /papi/v1/cm/order`
- `NewCMConditionalOrderService()` — `POST /papi/v1/cm/conditional/order`
- `NewMarginOrderService()` — `POST /papi/v1/margin/order`
- `NewMarginLoanService()` — `POST /papi/v1/marginLoan`
- `NewMarginRepayService()` — `POST /papi/v1/repayLoan`
- `NewMarginOCOService()` — `POST /papi/v1/margin/order/oco`
- `NewUMCancelOrderService()` — `DELETE /papi/v1/um/order`
- `NewUMCancelAllOrdersService()` — `DELETE /papi/v1/um/allOpenOrders`
- `NewUMCancelConditionalOrderService()` — `DELETE /papi/v1/um/conditional/order`
- `NewUMCancelAllConditionalOrdersService()` — `DELETE /papi/v1/um/conditional/allOpenOrders`
- `NewCMCancelOrderService()` — `DELETE /papi/v1/cm/order`
- `NewCMCancelAllOrdersService()` — `DELETE /papi/v1/cm/allOpenOrders`
- `NewCMCancelConditionalOrderService()` — `DELETE /papi/v1/cm/conditional/order`
- `NewCMCancelAllConditionalOrdersService()` — `DELETE /papi/v1/cm/conditional/allOpenOrders`
- `NewMarginCancelOrderService()` — `DELETE /papi/v1/margin/order`
- `NewMarginCancelOCOService()` — `DELETE /papi/v1/margin/orderList`
- `NewUMModifyOrderService()` — `PUT /papi/v1/um/order`
- `NewMarginCancelAllOrdersService()` — `DELETE /papi/v1/margin/allOpenOrders`
- `NewCMModifyOrderService()` — `PUT /papi/v1/cm/order`
- `NewUMQueryOrderService()` — `GET /papi/v1/um/order`
- `NewUMAllOrdersService()` — `GET /papi/v1/um/allOrders`
- `NewUMOpenOrderService()` — `GET /papi/v1/um/openOrder`
- `NewUMOpenOrdersService()` — `GET /papi/v1/um/openOrders`
- `NewUMAllConditionalOrdersService()` — `GET /papi/v1/um/conditional/allOrders`
- `NewUMOpenConditionalOrdersService()` — `GET /papi/v1/um/conditional/openOrders`
- `NewUMOpenConditionalOrderService()` — `GET /papi/v1/um/conditional/openOrder`
- `NewUMConditionalOrderHistoryService()` — `GET /papi/v1/um/conditional/orderHistory`
- `NewCMQueryOrderService()` — `GET /papi/v1/cm/order`
- `NewCMAllOrdersService()` — `GET /papi/v1/cm/allOrders`
- `NewCMOpenOrderService()` — `GET /papi/v1/cm/openOrder`
- `NewCMOpenOrdersService()` — `GET /papi/v1/cm/openOrders`
- `NewCMOpenConditionalOrdersService()` — `GET /papi/v1/cm/conditional/openOrders`
- `NewCMOpenConditionalOrderService()` — `GET /papi/v1/cm/conditional/openOrder`
- `NewCMConditionalOrder()` — `POST /papi/v1/cm/conditional/order`
- `NewCMConditionalOrdersService()` — `GET /papi/v1/cm/conditional/allOrders`
- `NewCMConditionalOrderHistoryService()` — `GET /papi/v1/cm/conditional/orderHistory`
- `NewUMForceOrdersService()` — `GET /papi/v1/um/forceOrders`
- `NewCMForceOrdersService()` — `GET /papi/v1/cm/forceOrders`
- `NewUMModifyOrderHistoryService()` — `GET /papi/v1/um/orderAmendment`
- `NewCMModifyOrderHistoryService()` — `GET /papi/v1/cm/orderAmendment`
- `NewMarginForceOrdersService()` — `GET /papi/v1/margin/forceOrders`
- `NewUMAccountTradeService()` — `GET /papi/v1/um/userTrades`
- `NewCMAccountTradeService()` — `GET /papi/v1/cm/userTrades`
- `NewUMADLQuantileService()` — `GET /papi/v1/um/adlQuantile`
- `NewCMADLQuantileService()` — `GET /papi/v1/cm/adlQuantile`
- `NewUMFeeBurnService()` — `POST /papi/v1/um/feeBurn`
- `NewGetMarginOrderService()` — `GET /papi/v1/margin/order`
- `NewGetMarginOpenOrdersService()` — `GET /papi/v1/margin/openOrders`
- `NewGetMarginAllOrdersService()` — `GET /papi/v1/margin/allOrders`
- `NewUMFeeBurnStatusService()` — `GET /papi/v1/um/feeBurn`
- `NewGetMarginForceOrdersService()` — `GET /papi/v1/margin/forceOrders`
- `NewUMAccountTradesService()` — `GET /papi/v1/um/userTrades`
- `NewCMAccountTradesService()` — `GET /papi/v1/cm/userTrades`
- `NewUMGetADLQuantileService()` — `GET /papi/v1/um/adlQuantile`
- `NewMarginOCOQueryService()` — `GET /papi/v1/margin/orderList`
- `NewMarginOpenOCOService()` — `GET /papi/v1/margin/openOrderList`
- `NewMarginAccountTradesService()` — `GET /papi/v1/margin/myTrades`
- `NewMarginRepayDebtService()` — `POST /papi/v1/margin/repay-debt`
- `NewMarginAllOCOService()` — `GET /papi/v1/margin/allOrderList`
- `NewStartUserStreamService()` — `POST /papi/v1/listenKey`
- `NewKeepaliveUserStreamService()` — `PUT /papi/v1/listenKey`
- `NewCloseUserStreamService()` — `DELETE /papi/v1/listenKey`

</details>

<details>
<summary>Websocket streams: 1 functions</summary>

- `WsUserDataServe`

</details>

### Portfolio Margin Pro (`github.com/adshao/go-binance/v2/portfolio_pro`)

<details>
<summary>REST API: 2 methods</summary>

- `NewMintBFUSDService()` — `POST /sapi/v1/portfolio/mint`
- `NewRedeemBFUSDService()` — `POST /sapi/v1/portfolio/redeem`

</details>
