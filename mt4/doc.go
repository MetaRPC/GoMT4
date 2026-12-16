// Package mt4 provides the MetaRPC Go client for the MetaTrader 4 (MT4) gRPC API.
//
// Use [MT4Account] for the RPC methods, [MT4Service] for higher-level reads
// and [MT4Sugar] for convenience methods. Start with a demo account and keep
// credentials on your server. Opening a hosted terminal can incur usage fees.
//
// # Reading open orders
//
// Call [MT4Account.OpenedOrders] with a context and check its error before
// reading GetOrderInfos. MT5 uses a separate request argument and two
// collections. Porting the MT4 counter unchanged can hide open positions.
//
// The example for [MT4Account.OpenedOrders] uses an in-memory reply. It
// requires no broker login, does not open a terminal and sends no orders.
//
// See the [Go SDK guide] for connection setup and the [migration lab] for
// six related REST response comparisons in 16 languages.
//
// [Go SDK guide]: https://metarpc.github.io/GoMT4/
// [migration lab]: https://github.com/MetaRPC/MetaRPC/tree/main/migration
package mt4
