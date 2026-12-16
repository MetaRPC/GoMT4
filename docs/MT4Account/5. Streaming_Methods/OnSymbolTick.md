# OnSymbolTick (RECOMMENDED)

> Real-time bid/ask/last ticks for one or more symbols, pushed as they change.

**Check the first MT4 quote.** Match the exact broker symbol, including any suffix. For a bid of 1.08420, an ask of 1.08432 and a point size of 0.00001, the spread is 12 points. Convert both prices to integer points before subtracting (`108432 - 108420`).

The [offline Go example](https://github.com/MetaRPC/MetaRPC/blob/1ef1c6dbab8c80caa2a58cc87d8b22f184f969ae/quote-check/quote.go) uses a clock at 10,000 ms. A quote stamped 9,800 ms is 200 ms old. Change the timestamp to 7,999 ms to see `stale`. The two-second cutoff is just for this exercise. Compare timestamps on the same clock and in the same units.

[Watch the MT4 WebSocket walkthrough](https://mrpc.pro/tutorials/console/mt4-websocket?lang=en&utm_source=github&utm_medium=referral&utm_campaign=sdk_quote_stream&utm_content=gomt4_en) to compare the subscription, incoming quotes and cleanup in the console. Use the SDK calls below in your application.

<details>
<summary>MT4 WebSocket walkthrough in 15 more languages</summary>
<p><a lang="es" hreflang="es" dir="ltr" href="https://mrpc.pro/tutorials/console/mt4-websocket?lang=es&amp;utm_source=github&amp;utm_medium=referral&amp;utm_campaign=sdk_quote_stream&amp;utm_content=gomt4_es">Español</a> · <a lang="pt" hreflang="pt" dir="ltr" href="https://mrpc.pro/tutorials/console/mt4-websocket?lang=pt&amp;utm_source=github&amp;utm_medium=referral&amp;utm_campaign=sdk_quote_stream&amp;utm_content=gomt4_pt">Português</a> · <a lang="fr" hreflang="fr" dir="ltr" href="https://mrpc.pro/tutorials/console/mt4-websocket?lang=fr&amp;utm_source=github&amp;utm_medium=referral&amp;utm_campaign=sdk_quote_stream&amp;utm_content=gomt4_fr">Français</a> · <a lang="ru" hreflang="ru" dir="ltr" href="https://mrpc.pro/tutorials/console/mt4-websocket?lang=ru&amp;utm_source=github&amp;utm_medium=referral&amp;utm_campaign=sdk_quote_stream&amp;utm_content=gomt4_ru">Русский</a> · <a lang="zh" hreflang="zh" dir="ltr" href="https://mrpc.pro/tutorials/console/mt4-websocket?lang=zh&amp;utm_source=github&amp;utm_medium=referral&amp;utm_campaign=sdk_quote_stream&amp;utm_content=gomt4_zh">中文</a> · <a lang="ja" hreflang="ja" dir="ltr" href="https://mrpc.pro/tutorials/console/mt4-websocket?lang=ja&amp;utm_source=github&amp;utm_medium=referral&amp;utm_campaign=sdk_quote_stream&amp;utm_content=gomt4_ja">日本語</a> · <a lang="ko" hreflang="ko" dir="ltr" href="https://mrpc.pro/tutorials/console/mt4-websocket?lang=ko&amp;utm_source=github&amp;utm_medium=referral&amp;utm_campaign=sdk_quote_stream&amp;utm_content=gomt4_ko">한국어</a> · <a lang="vi" hreflang="vi" dir="ltr" href="https://mrpc.pro/tutorials/console/mt4-websocket?lang=vi&amp;utm_source=github&amp;utm_medium=referral&amp;utm_campaign=sdk_quote_stream&amp;utm_content=gomt4_vi">Tiếng Việt</a> · <a lang="id" hreflang="id" dir="ltr" href="https://mrpc.pro/tutorials/console/mt4-websocket?lang=id&amp;utm_source=github&amp;utm_medium=referral&amp;utm_campaign=sdk_quote_stream&amp;utm_content=gomt4_id">Bahasa Indonesia</a> · <a lang="th" hreflang="th" dir="ltr" href="https://mrpc.pro/tutorials/console/mt4-websocket?lang=th&amp;utm_source=github&amp;utm_medium=referral&amp;utm_campaign=sdk_quote_stream&amp;utm_content=gomt4_th">ไทย</a> · <a lang="tr" hreflang="tr" dir="ltr" href="https://mrpc.pro/tutorials/console/mt4-websocket?lang=tr&amp;utm_source=github&amp;utm_medium=referral&amp;utm_campaign=sdk_quote_stream&amp;utm_content=gomt4_tr">Türkçe</a> · <a lang="ar" hreflang="ar" dir="rtl" href="https://mrpc.pro/tutorials/console/mt4-websocket?lang=ar&amp;utm_source=github&amp;utm_medium=referral&amp;utm_campaign=sdk_quote_stream&amp;utm_content=gomt4_ar">العربية</a> · <a lang="hi" hreflang="hi" dir="ltr" href="https://mrpc.pro/tutorials/console/mt4-websocket?lang=hi&amp;utm_source=github&amp;utm_medium=referral&amp;utm_campaign=sdk_quote_stream&amp;utm_content=gomt4_hi">हिन्दी</a> · <a lang="bn" hreflang="bn" dir="ltr" href="https://mrpc.pro/tutorials/console/mt4-websocket?lang=bn&amp;utm_source=github&amp;utm_medium=referral&amp;utm_campaign=sdk_quote_stream&amp;utm_content=gomt4_bn">বাংলা</a> · <a lang="ur" hreflang="ur" dir="rtl" href="https://mrpc.pro/tutorials/console/mt4-websocket?lang=ur&amp;utm_source=github&amp;utm_medium=referral&amp;utm_campaign=sdk_quote_stream&amp;utm_content=gomt4_ur">اردو</a></p>
</details>

**API Information:**

* **Low-level API:** `MT4Account.OnSymbolTick(ctx, symbols)` (defined in [`mt4/MT4Account.go`](https://github.com/MetaRPC/GoMT4/blob/main/mt4/MT4Account.go))
* **gRPC service:** `mt4_term_api.Subscriptions`
* **RPC:** `OnSymbolTick(OnSymbolTickRequest) → stream OnSymbolTickReply`
* **Payload:** `OnSymbolTickData` → `GetSymbolTick()` → `OnSymbolMqlTickInfo`

## 💬 Just the essentials

* **What it is.** A live tick feed — one frame per price change.
* **Why you need it.** Drive pricing, trailing, dashboards without polling.
* **When to use.** Any time you need the current market as it moves.

---

## 🎯 Purpose

* Stream live bid/ask/last for a set of symbols
* React to price changes in real time
* Feed trailing/breakeven and live charts
* Auto-reconnects on transient transport errors

---

## Method Signature

```go
func (a *MT4Account) OnSymbolTick(ctx context.Context, symbols []string) (<-chan *pb.OnSymbolTickData, <-chan error)
```

**Request message:**

```protobuf
message OnSymbolTickRequest { repeated string symbol_names = 1; }
```

**Payload message:**

```protobuf
message OnSymbolTickData { OnSymbolMqlTickInfo symbol_tick = 1; }

message OnSymbolMqlTickInfo {
  string symbol = ...;
  double bid = ...;  double ask = ...;  double last = ...;
  uint64 volume = ...;
  Timestamp time = ...;  Timestamp time_utc = ...;
}
```

---

## 🔽 Input

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `ctx` | `context.Context` | yes | Cancel it to unsubscribe and close the channels. |
| `symbols` | `[]string` | yes | Symbols to stream, e.g. `[]string{"EURUSD","USDJPY"}`. |

---

## ⬆️ Frame — `*pb.OnSymbolTickData`

`GetSymbolTick()` returns `*pb.OnSymbolMqlTickInfo`:

| Field | Proto Type | Go getter | Description |
|-------|-----------|-----------|-------------|
| `symbol` | string | `GetSymbol() string` | Symbol |
| `bid` / `ask` | double | `GetBid()` / `GetAsk()` | Best bid / ask |
| `last` | double | `GetLast() float64` | Last trade price |
| `volume` | uint64 | `GetVolume() uint64` | Tick volume |
| `time` / `time_utc` | Timestamp | `GetTime()` / `GetTimeUtc()` | Tick time (server / UTC) |

> A non-nil value on the **error channel** ends the stream. Both channels close when `ctx` is cancelled.

---

## 🧩 Notes & Tips

* **Subscribe once per symbol set** — pass every symbol in the one slice.
* **`cancel()` unsubscribes** — the returned channels close.
* **Auto-reconnects** on `codes.Unavailable`; you keep reading the same channel.
* **Guard the tick** — `GetSymbolTick()` can be `nil` on a keep-alive frame.

---

## 🔗 Usage Examples

### 1) Stream ticks for 10 seconds

```go
func streamTicks(ctx context.Context, acc *mt4.MT4Account, symbols []string) error {
    ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
    defer cancel()
    data, errs := acc.OnSymbolTick(ctx, symbols)
    for {
        select {
        case d := <-data:
            t := d.GetSymbolTick()
            if t == nil { continue } // keep-alive
            fmt.Printf("%s  %.5f / %.5f\n", t.GetSymbol(), t.GetBid(), t.GetAsk())
        case err := <-errs:
            if err != nil { return err }
        case <-ctx.Done():
            return nil
        }
    }
}
```

### 2) Take the first N ticks, then stop

```go
func firstN(ctx context.Context, acc *mt4.MT4Account, symbol string, n int) error {
    ctx, cancel := context.WithCancel(ctx)
    defer cancel()
    data, errs := acc.OnSymbolTick(ctx, []string{symbol})
    for got := 0; got < n; {
        select {
        case d := <-data:
            if t := d.GetSymbolTick(); t != nil {
                fmt.Printf("tick %d: %.5f\n", got+1, t.GetBid())
                got++
            }
        case err := <-errs:
            if err != nil { return err }
        }
    }
    return nil // cancel() unsubscribes
}
```

### 3) Keep a latest-price cache

```go
func priceCache(ctx context.Context, acc *mt4.MT4Account, symbols []string, cache map[string]float64) error {
    data, errs := acc.OnSymbolTick(ctx, symbols)
    for {
        select {
        case d := <-data:
            if t := d.GetSymbolTick(); t != nil {
                cache[t.GetSymbol()] = (t.GetBid() + t.GetAsk()) / 2
            }
        case err := <-errs:
            if err != nil { return err }
        case <-ctx.Done():
            return nil
        }
    }
}
```

---

## ⚠️ Pitfalls

* **Nil tick** on keep-alive frames — guard before use.
* **High frequency.** Don't block the `select`; offload heavy work to another goroutine.
* **Leaking the context** leaks the stream goroutine — always `defer cancel()`.

---

## 🧪 Testing Suggestions

* **Happy path (demo, market open).** Frames arrive within seconds; `GetBid()`/`GetAsk()` are positive.
* **Cancel.** Cancelling the context ends the loop and closes the channels.
* **Idle market.** On a closed market, expect few/no frames (not an error).

---

## 📚 See also

* [Quote](../3.%20Symbols_Quotes/Quote.md) · [OnTrade](./OnTrade.md) · [Streaming — Overview](./Streaming_Methods.Overview.md)
* **Back to:** [5. Streaming Methods — Overview](./Streaming_Methods.Overview.md) · [MT4Account — Overview](../Overview.md)
