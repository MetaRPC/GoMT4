# GoMT4 SDK

> Official MetaTrader 4 Go SDK for high-performance trading automation and market data streaming via gRPC.

[![Docs](https://img.shields.io/badge/docs-GoMT4-blue.svg)](https://metarpc.github.io/GoMT4/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

📄 **Full Documentation**: [https://metarpc.github.io/GoMT4/](https://metarpc.github.io/GoMT4/)

**Connect to MT4.** [Find the Go MT4 install command and docs](https://mrpc.pro/sdks/go?lang=en&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_en&platform=mt4#mt4). [Preview the Go REST request in LiveCodes](https://livecodes.io/?mode=result&config=https://raw.githubusercontent.com/MetaRPC/MetaRPC/0243b5b48ba2d9336d17efe451fc492f5b6d1d2a/request-lab/livecodes.json&htmlAttrs=data-lab%3D%22mt4--go%22) without a key. To check a [connected MT4 demo terminal](https://mrpc.pro/tutorials/console/mt4-workflow?lang=en&utm_source=github&utm_medium=referral&utm_campaign=mt4_first_read&utm_content=gomt4_en), run the copied example privately. Keep keys out of the browser editor. [Compare broker server latency](https://mrpc.pro/broker-ping?lang=en&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_en) from Germany and Singapore.

In VS Code, use the [read-only Go snippet](https://github.com/MetaRPC/MetaRPC/tree/main/editor) `mrpc-mt4` to check a connected demo terminal. It prints only the HTTP status.

[Check five sample quotes in Go](https://godbolt.org/clientstate/eyJzZXNzaW9ucyI6W3siaWQiOjEsImxhbmd1YWdlIjoiZ28iLCJzb3VyY2UiOiIvLyBNZXRhUlBDIHwgU3ludGhldGljIHF1b3RlcyBpbiBpbnRlZ2VyIHBvaW50cywgdGltZXMgaW4gbXMuIE5vIGFjY291bnQgbmVlZGVkLlxucGFja2FnZSBtYWluXG5cbmltcG9ydCBcImZtdFwiXG5cbmZ1bmMgY2hlY2soYmlkLCBhc2sgaW50LCBhZ2VNcyBpbnQ2NCkgc3RyaW5nIHtcblx0c3dpdGNoIHtcblx0Y2FzZSBhZ2VNcyA8IDA6XG5cdFx0cmV0dXJuIFwiZnV0dXJlXCJcblx0Y2FzZSBhZ2VNcyA+IDIwMDA6XG5cdFx0cmV0dXJuIFwic3RhbGVcIlxuXHRjYXNlIGFzayA8IGJpZDpcblx0XHRyZXR1cm4gXCJjcm9zc2VkXCJcblx0fVxuXHRyZXR1cm4gZm10LlNwcmludGYoXCJzcHJlYWQ9JWRcIiwgYXNrLWJpZClcbn1cblxuZnVuYyBtYWluKCkge1xuXHRmb3IgXywgcSA6PSByYW5nZSBbXVszXWludHtcblx0XHR7MTA4NDIwLCAxMDg0MzIsIDk4MDB9LCB7MTA4NDIwLCAxMDg0MzIsIDc5OTl9LFxuXHRcdHsxMDg0MzIsIDEwODQyMCwgOTkwMH0sIHsxMDg0MjAsIDEwODQzMiwgMTAwMDF9LFxuXHRcdHsxMDg0MjAsIDEwODQyMCwgODAwMH0sXG5cdH0ge1xuXHRcdGZtdC5QcmludGxuKGNoZWNrKHFbMF0sIHFbMV0sIDEwMDAwLWludDY0KHFbMl0pKSlcblx0fVxufVxuIiwiZXhlY3V0b3JzIjpbeyJjb21waWxlciI6eyJpZCI6ImdsMTI1NyIsImxpYnMiOltdLCJvcHRpb25zIjoiIn0sInN0ZGluIjoiIiwiYXJndW1lbnRzIjoiIn1dfV19) in Compiler Explorer. Try changing the age of an MT4 quote. Use synthetic data only. [Local code and 16 language guides](https://github.com/MetaRPC/MetaRPC/tree/main/quote-check).

<details>
<summary>MT4 SDK setup in 16 languages</summary>

[English](https://mrpc.pro/sdks/go?lang=en&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_en&platform=mt4#mt4) · [Русский](https://mrpc.pro/sdks/go?lang=ru&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_ru&platform=mt4#mt4) · [中文](https://mrpc.pro/sdks/go?lang=zh&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_zh&platform=mt4#mt4) · [日本語](https://mrpc.pro/sdks/go?lang=ja&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_ja&platform=mt4#mt4) · [한국어](https://mrpc.pro/sdks/go?lang=ko&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_ko&platform=mt4#mt4) · [Español](https://mrpc.pro/sdks/go?lang=es&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_es&platform=mt4#mt4) · [हिन्दी](https://mrpc.pro/sdks/go?lang=hi&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_hi&platform=mt4#mt4) · [Français](https://mrpc.pro/sdks/go?lang=fr&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_fr&platform=mt4#mt4) · [العربية](https://mrpc.pro/sdks/go?lang=ar&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_ar&platform=mt4#mt4) · [Português](https://mrpc.pro/sdks/go?lang=pt&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_pt&platform=mt4#mt4) · [ไทย](https://mrpc.pro/sdks/go?lang=th&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_th&platform=mt4#mt4) · [বাংলা](https://mrpc.pro/sdks/go?lang=bn&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_bn&platform=mt4#mt4) · [اردو](https://mrpc.pro/sdks/go?lang=ur&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_ur&platform=mt4#mt4) · [Tiếng Việt](https://mrpc.pro/sdks/go?lang=vi&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_vi&platform=mt4#mt4) · [Türkçe](https://mrpc.pro/sdks/go?lang=tr&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_tr&platform=mt4#mt4) · [Bahasa Indonesia](https://mrpc.pro/sdks/go?lang=id&utm_source=github&utm_medium=referral&utm_campaign=sdk_quickstarts&utm_content=gomt4_id&platform=mt4#mt4)

</details>

---

## 📦 Installation

From a project with a `go.mod` file, install the account client. The generated protobuf types come with it as a dependency.

```bash
go get github.com/MetaRPC/GoMT4/mt4@latest
```

If you only need the generated message types, use `go get github.com/MetaRPC/GoMT4/package@latest` instead.

### Check the response shape without a broker login

[Inspect the runnable Go example](mt4/example_orders_test.go) or run this from a checkout of this repository.

```bash
cd mt4
go test -run '^ExampleMT4Account_OpenedOrders$' .
```

MT4 returns one order list. When migrating to MT5, check both pending orders and positions. [Compare six MT4 and MT5 REST responses in 16 languages](https://github.com/MetaRPC/MetaRPC/tree/main/migration). The example uses synthetic data and never connects to a terminal.

---

## 🏃 How to Run Examples

Clone the repository and run the examples out-of-the-box:

```bash
git clone https://github.com/MetaRPC/GoMT4.git
cd GoMT4/examples
go mod download

# 1. Run with default TRIAL key:
go run main.go

# 2. Or pass your MetaRPC API key directly as an argument:
go run main.go your_api_key_here

# 3. Or use the MRPC_API_KEY environment variable:
export MRPC_API_KEY="your_api_key_here"        # Windows CMD: set MRPC_API_KEY=your_api_key_here
go run main.go                                 # Windows PowerShell: $env:MRPC_API_KEY="your_api_key_here"
```

---

## 🔑 API Key & Authentication

Connecting to MetaRPC production endpoints (`mt4.mrpc.pro:443`) requires an API key:

1. **Sign Up**: Create an account for free at [https://mrpc.pro/signup](https://mrpc.pro/signup?lang=en&utm_source=github&utm_medium=referral&utm_campaign=sdk_readme_signup&utm_content=gomt4_en).
2. **Generate API Key**: In your MetaRPC Portal dashboard at [https://mrpc.pro/my](https://mrpc.pro/my), go to **API Keys** to generate and copy your personal API token.
3. **Configure Connection**: Pass your API key / token along with the server address (`mt4.mrpc.pro:443`) in your connection settings.

---

## 🆔 Automatic Account ID & Authentication

MetaRPC endpoints route calls using a terminal session identifier (`id`):
- When connecting via `ConnectByServerName` / `ConnectByHostPort` (which issue the `ConnectEx` RPC under the hood), the server automatically generates and returns a session GUID (`terminalInstanceGuid`).
- The SDK automatically captures this session ID and attaches both the `id` and `APIKey` headers on all subsequent calls (`AccountSummary`, `OrderSend`, streaming, etc.) — no manual `GetId` or `curl` calls required.
- Pass your API key directly to the Account/Client constructor or via the `MRPC_API_KEY` environment variable.

## 🌐 Production Endpoints

| Environment | Host | Port | Protocol |
| :--- | :--- | :--- | :--- |
| **Production** | `mt4.mrpc.pro` | `443` | TLS / gRPC |
| **Direct API UI (Swagger)** | `https://mt4.mrpc.pro/apiui` | `443` | HTTPS |
| **Portal Dashboard** | `https://mrpc.pro/my` | `443` | HTTPS |
| **Registration / API Key** | `https://mrpc.pro/signup` | `443` | HTTPS |

---

## 📄 Documentation & Guides

Explore comprehensive documentation at [https://metarpc.github.io/GoMT4/](https://metarpc.github.io/GoMT4/):
- 🚀 **Quick Start & First Project**
- 🔑 **Authentication & API Keys**
- 📡 **Live Market Data & gRPC Streaming**
- 💼 **Account Management & Order Execution**
- 📊 **Return Codes & Error Handling Reference**
