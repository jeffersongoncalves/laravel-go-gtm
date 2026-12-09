![Laravel Go Gtm](banners/laravel-go-gtm.png)

# Laravel Go Gtm

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-gtm?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-gtm/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-gtm/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-gtm/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-gtm?style=flat-square)](LICENSE.md)

[Google Tag Manager snippets](https://tagmanager.google.com) for [Laravel for Go](https://laravel.com/go), with its settings stored in the database: change them without a deploy.

Go port of [jeffersongoncalves/laravel-gtm](https://github.com/jeffersongoncalves/laravel-gtm). The settings live in the same `settings` rows (group `gtm`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-gtm
```

Add the settings package (it creates the `settings` table):

```go
import settings "github.com/jeffersongoncalves/laravel-go-settings"

laravel.Options{
	Packages: []laravel.Package{settings.New()},
}
```

## Usage

```go
import gtm "github.com/jeffersongoncalves/laravel-go-gtm"

err := settings.Save(ctx, gtm.Settings{GtmID: "GTM-ABC1234"})

head, err := gtm.Render(r)     // in <head>
body, err := gtm.RenderBody(r) // right after <body>
```

`Render` adds the request's CSP nonce (`vite.CSPNonce`, set by [laravel-go-security-headers](https://github.com/jeffersongoncalves/laravel-go-security-headers)). `gtm.Script(s, nonce)` renders from given settings. Both return `template.HTML`, ready for `html/template`.

The `<noscript>` iframe can't wait for consent: leave `RenderBody` out when a cookie banner holds GTM until the visitor agrees, as the PHP package does.

## Settings

| Setting | Default | Meaning |
|---|---|---|
| `gtm_id` | `""` | Container ID, `GTM-XXXXXXX`. Anything else renders nothing. |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

`Render` fails when the settings can't be read (the PHP package renders nothing instead).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
