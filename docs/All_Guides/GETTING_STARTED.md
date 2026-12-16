# Getting Started with GoMT4

> **Quick Setup & Overview** - Start automating your trading with GoMT4 (Go for MetaTrader 4) in minutes.

---

## 🎯 What is GoMT4?

**GoMT4** is a Go client for **MetaTrader 4** accounts through the **MetaRPC** cloud API. Your program talks gRPC over TLS to `mt4.mrpc.pro:443`; MetaRPC runs and manages an MT4 terminal logged in to your account. You do not install MetaTrader or run any server yourself.

### Three-layer architecture

The SDK (`github.com/MetaRPC/GoMT4/mt4`) is built in three stacked layers — enter at whichever level you need:

| Layer | Type | What you get |
|-------|------|--------------|
| [`MT4Account`](../MT4Account/Overview.md) | low | Raw gRPC — build `…Request`, get `(*…Data, error)`. Full control. |
| [`MT4Service`](../MT4Service/Overview.md) | mid | Clean returns (unwrapped slices/scalars), simpler args. |
| [`MT4Sugar`](../MT4Sugar/Overview.md) | high | One-liners: buy/sell by side, pip math, risk sizing, trailing, watchers. |

Also in the box: the **generated API package** `github.com/MetaRPC/GoMT4/package` (`pb`) with every message, enum and gRPC client; **built-in retries** (transient errors retry with backoff + jitter); and **runnable examples** under `examples/`, grouped by layer and launched from an interactive menu.

---

## 📦 Installation

From an application with a `go.mod` file, install the account client. It brings in the generated messages automatically.

```bash
go get github.com/MetaRPC/GoMT4/mt4@latest
```

If you only need the generated protobuf types, install `github.com/MetaRPC/GoMT4/package` instead.

### Check the SDK without opening a terminal

In a fresh directory, clone the examples and run the [order-list example](https://github.com/MetaRPC/GoMT4/blob/main/mt4/example_orders_test.go). It reads two sample records in memory.

```bash
git clone https://github.com/MetaRPC/GoMT4.git
cd GoMT4/mt4
go test -run '^ExampleMT4Account_OpenedOrders$' .
```

When moving the parser to MT5, remember that MT5 reports pending orders and open positions separately. [Compare six MT4 and MT5 REST responses in 16 languages](https://github.com/MetaRPC/MetaRPC/tree/main/migration).

The interactive examples are in `../examples`. Review the selected example and use a demo account. Connecting a hosted terminal can incur fees.

---

## 🔑 API Key & Authentication

Connecting to MetaRPC production endpoints (`mt4.mrpc.pro:443`) uses an API key:

1. **Sign Up**: Create an account for free at [https://mrpc.pro/signup](https://mrpc.pro/signup?lang=en&utm_source=github&utm_medium=referral&utm_campaign=sdk_docs_signup&utm_content=gomt4_en).
2. **Generate API Key**: In your MetaRPC Portal dashboard at [https://mrpc.pro/my](https://mrpc.pro/my), go to **API Keys** to generate and copy your personal API token.
3. **Configure Connection**: Pass the key to `NewMT4Account` (last argument), set `MRPC_API_KEY`, or put it into `examples/config/config.json` → `ApiKey`.

Without a key, calls run as a trial (`TRIAL`); an unknown key is refused with `API_KEY_INVALID`.

---

## 🆔 Account ID & Authentication

Every call carries two gRPC metadata headers:
1. **`apikey`**: your API key (`TRIAL` when none is given).
2. **`id`**: the id of the terminal that serves your account.

> 💡 **How the client handles the id**: `NewMT4Account(..., uuid.Nil, ...)` starts with a deterministic id computed from login + password (`ComputeDeterministicTerminalId`, the same value the server's `GetId` returns). `ConnectByServerName` / `ConnectByHostPort` connect the terminal, and the client then uses the `TerminalInstanceGuid` the server returns. A call only reaches a terminal that is connected under that id, so connect first.

## 🔌 Minimal Connection Example

Use a dedicated demo account. This example reads its balance and equity and attempts to disconnect without requesting terminal deletion. A hosted terminal may incur fees.

Set `MT4_LOGIN`, `MT4_PASSWORD`, `MT4_SERVER` and `MRPC_API_KEY` in the environment from a secure source. Use the broker server name shown in the demo terminal. Save this as `main.go` in your application, then run `go mod tidy` and `go run .`.

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/MetaRPC/GoMT4/mt4"
	"github.com/google/uuid"
)

func main() {
	if err := readSummary(); err != nil {
		log.Fatal(err)
	}
}

func readSummary() (result error) {
	user, err := strconv.ParseUint(os.Getenv("MT4_LOGIN"), 10, 64)
	if err != nil || user == 0 {
		return fmt.Errorf("set MT4_LOGIN to the demo account number")
	}
	password, serverName, apiKey := os.Getenv("MT4_PASSWORD"), os.Getenv("MT4_SERVER"), os.Getenv("MRPC_API_KEY")
	if password == "" || serverName == "" || apiKey == "" {
		return fmt.Errorf("set MT4_PASSWORD, MT4_SERVER and MRPC_API_KEY")
	}
	client, err := mt4.NewMT4Account(user, password, "", uuid.Nil, apiKey)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := client.Disconnect(false); closeErr != nil {
			result = errors.Join(result, fmt.Errorf("check the terminal in your panel: %w", closeErr))
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := client.ConnectByServerName(ctx, serverName, "EURUSD", true, 30); err != nil {
		return err
	}
	summary, err := client.AccountSummary(ctx)
	if err != nil {
		return err
	}
	if summary == nil {
		return fmt.Errorf("missing account summary")
	}
	fmt.Printf("Balance: %.2f, Equity: %.2f\n", summary.GetAccountBalance(), summary.GetAccountEquity())
	return nil
}
```

---

## 🗺️ Documentation Road Map

To get the most out of GoMT4, follow this suggested reading order:

1.  **[Your First Project](Your_First_Project.md)** - Build and run a working project in 10 minutes.
2.  **[Project Map](PROJECT_MAP.md)** - How the client, the MetaRPC API and the terminal fit together.
3.  **[Glossary](GLOSSARY.md)** - Essential MetaTrader 4 terminology.
4.  **API Reference** - [MT4Account](../MT4Account/Overview.md) · [MT4Service](../MT4Service/Overview.md) · [MT4Sugar](../MT4Sugar/Overview.md).
5.  **[Protobuf Inspector](PROTOBUF_INSPECTOR_GUIDE.md)** - Explore every type, field and enum offline.
