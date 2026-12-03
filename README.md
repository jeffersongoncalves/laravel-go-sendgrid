![Laravel Go SendGrid](banners/laravel-go-sendgrid.png)

# Laravel Go SendGrid

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-sendgrid?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-sendgrid/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-sendgrid/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-sendgrid/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-sendgrid?style=flat-square)](LICENSE.md)

[SendGrid](https://sendgrid.com) v3 API client for [Laravel for Go](https://laravel.com/go): send mail (plain, HTML or dynamic templates), marketing contacts and campaigns, stats, bounces, spam reports and email validation. Built on the framework's HTTP client, so `httpclienttest` fakes work in your tests.

Go port of [jeffersongoncalves/laravel-sendgrid](https://github.com/jeffersongoncalves/laravel-sendgrid).

> Laravel for Go is in beta (0.x). This package follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-sendgrid
```

```go
import sendgrid "github.com/jeffersongoncalves/laravel-go-sendgrid"

laravel.Options{
	Packages: []laravel.Package{sendgrid.New()},
}
```

## Configuration

| Env | Default |
|---|---|
| `SENDGRID_API_KEY` | — |
| `SENDGRID_FROM_EMAIL` | — (default sender) |
| `SENDGRID_FROM_NAME` | — |
| `SENDGRID_BASE_URL` | `https://api.sendgrid.com/v3` |

## Usage

```go
func notify(r *web.Request) *web.Response {
	sg := sendgrid.From(r)

	// Plain / HTML
	m := sendgrid.To("ada@acme.com, bob@acme.com")
	m.Subject, m.Text, m.HTML = "Hi", "Hello", "<b>Hello</b>"
	sg.Send(r, m)

	// Dynamic template (Text and HTML are ignored)
	t := sendgrid.To("ada@acme.com")
	t.TemplateID, t.TemplateData = "d-123", map[string]any{"name": "Ada"}
	sg.Send(r, t)

	// Every field: CC, BCC, From, FromName, ReplyTo...

	sg.Contacts().Add(r, "ada@acme.com", "Ada", "", "list-1")
	sg.Contacts().Search(r, "email LIKE 'ada%'")
	sg.Campaigns().List(r, 10)
	sg.Stats().Get(r, "2026-01-01", "")
	sg.Bounces().List(r, 0, 0, 100)
	sg.SpamReports().List(r, 0, 0, 0)
	sg.ValidateEmail(r, "ada@acme.com")
	// ...
}
```

Empty or zero optional arguments are left out of the request. Every call returns the decoded JSON (`any`). Errors: `*sendgrid.APIError{Status, Message, Body}` (non-2xx, with SendGrid's first error message and the full body) or the HTTP client's own errors.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
