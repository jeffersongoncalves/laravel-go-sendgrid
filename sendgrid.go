// Package sendgrid is a SendGrid v3 API client for Laravel for Go: send mail
// (plain, HTML or dynamic templates), marketing contacts and campaigns, stats,
// bounces, spam reports and email validation.
package sendgrid

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Object is a JSON object.
type Object = map[string]any

// Config holds the package settings, read from SENDGRID_* env vars.
type Config struct {
	APIKey    string // SENDGRID_API_KEY
	FromEmail string // SENDGRID_FROM_EMAIL, default sender
	FromName  string // SENDGRID_FROM_NAME
	BaseURL   string // SENDGRID_BASE_URL, default https://api.sendgrid.com/v3
}

// APIError is a non-2xx answer, with SendGrid's first error message and the full body.
type APIError struct {
	Status  int
	Message string
	Body    any
}

func (e *APIError) Error() string {
	return fmt.Sprintf("sendgrid API error (%d): %s", e.Status, e.Message)
}

// Message is an email for Send. From and FromName fall back to the configured
// sender. With TemplateID, Text and HTML are ignored.
type Message struct {
	To, CC, BCC         []string
	From, FromName      string
	Subject, Text, HTML string
	TemplateID          string
	TemplateData        any
	ReplyTo             string
}

// To starts a message to one or more comma-separated addresses.
func To(addresses string) Message {
	var to []string
	for _, address := range strings.Split(addresses, ",") {
		if address = strings.TrimSpace(address); address != "" {
			to = append(to, address)
		}
	}
	return Message{To: to}
}

// Sendgrid is the package and the client.
type Sendgrid struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. Configure functions run after the env is read.
func New(configure ...func(cfg *Config)) *Sendgrid {
	return &Sendgrid{configure: configure}
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Sendgrid {
	return &Sendgrid{config: cfg}
}

// Register reads SENDGRID_* and installs the client.
func (s *Sendgrid) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		APIKey:    env.String("SENDGRID_API_KEY", ""),
		FromEmail: env.String("SENDGRID_FROM_EMAIL", ""),
		FromName:  env.String("SENDGRID_FROM_NAME", ""),
		BaseURL:   env.String("SENDGRID_BASE_URL", ""),
	}
	for _, configure := range s.configure {
		configure(&cfg)
	}
	s.config = cfg
	app.Services(s)
	return nil
}

// From returns the Sendgrid installed on ctx's application.
func From(ctx context.Context) *Sendgrid {
	return laravel.ServicesOf[*Sendgrid](ctx)
}

func (s *Sendgrid) call(ctx context.Context, method, uri string, query url.Values, body any) (any, error) {
	base := s.config.BaseURL
	if base == "" {
		base = "https://api.sendgrid.com/v3"
	}
	client := httpclient.BaseURL(strings.TrimRight(base, "/")).AcceptJSON().Token(s.config.APIKey)
	if len(query) > 0 {
		client = client.Query(query)
	}
	if body != nil {
		client = client.JSON(body)
	}
	res, err := client.Send(ctx, method, uri)
	if err != nil {
		return nil, err
	}
	var decoded any
	_ = json.Unmarshal(res.Body, &decoded)
	if res.Failed() {
		message := fmt.Sprintf("SendGrid API error (HTTP %d).", res.Status)
		if object, ok := decoded.(Object); ok {
			if errs, ok := object["errors"].([]any); ok && len(errs) > 0 {
				if first, ok := errs[0].(Object); ok {
					if text, ok := first["message"].(string); ok {
						message = text
					}
				}
			}
		}
		return nil, &APIError{Status: res.Status, Message: message, Body: decoded}
	}
	if decoded == nil {
		decoded = Object{}
	}
	return decoded, nil
}

// Get sends a GET; the result is the decoded JSON.
func (s *Sendgrid) Get(ctx context.Context, uri string, query url.Values) (any, error) {
	return s.call(ctx, "GET", uri, query, nil)
}

// Post sends a POST with a JSON body.
func (s *Sendgrid) Post(ctx context.Context, uri string, body any) (any, error) {
	return s.call(ctx, "POST", uri, nil, body)
}

// Put sends a PUT with a JSON body.
func (s *Sendgrid) Put(ctx context.Context, uri string, body any) (any, error) {
	return s.call(ctx, "PUT", uri, nil, body)
}

func emails(addresses []string) []Object {
	list := make([]Object, len(addresses))
	for i, address := range addresses {
		list[i] = Object{"email": strings.TrimSpace(address)}
	}
	return list
}

func or(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

// Payload is the /mail/send body for m.
func (s *Sendgrid) Payload(m Message) Object {
	personalization := Object{"to": emails(m.To)}
	if len(m.CC) > 0 {
		personalization["cc"] = emails(m.CC)
	}
	if len(m.BCC) > 0 {
		personalization["bcc"] = emails(m.BCC)
	}
	if m.TemplateData != nil {
		personalization["dynamic_template_data"] = m.TemplateData
	}
	from := Object{}
	if email := or(m.From, s.config.FromEmail); email != "" {
		from["email"] = email
	}
	if name := or(m.FromName, s.config.FromName); name != "" {
		from["name"] = name
	}
	payload := Object{"personalizations": []Object{personalization}, "from": from}
	if m.Subject != "" {
		payload["subject"] = m.Subject
	}
	if m.TemplateID != "" {
		payload["template_id"] = m.TemplateID
	} else {
		var content []Object
		if m.Text != "" {
			content = append(content, Object{"type": "text/plain", "value": m.Text})
		}
		if m.HTML != "" {
			content = append(content, Object{"type": "text/html", "value": m.HTML})
		}
		if content != nil {
			payload["content"] = content
		}
	}
	if m.ReplyTo != "" {
		payload["reply_to"] = Object{"email": m.ReplyTo}
	}
	return payload
}

// Send sends an email through /mail/send.
func (s *Sendgrid) Send(ctx context.Context, m Message) (any, error) {
	return s.Post(ctx, "/mail/send", s.Payload(m))
}

// ValidateEmail runs the email validation API.
func (s *Sendgrid) ValidateEmail(ctx context.Context, email string) (any, error) {
	return s.Post(ctx, "/validations/email", Object{"email": email})
}

// Contacts are the marketing contacts.
func (s *Sendgrid) Contacts() Contacts { return Contacts{s} }

// Campaigns are the marketing campaigns.
func (s *Sendgrid) Campaigns() Campaigns { return Campaigns{s} }

// Stats are the global email statistics.
func (s *Sendgrid) Stats() Stats { return Stats{s} }

// Bounces is the bounces suppression list.
func (s *Sendgrid) Bounces() Suppressions { return Suppressions{s, "/suppression/bounces"} }

// SpamReports is the spam reports suppression list.
func (s *Sendgrid) SpamReports() Suppressions { return Suppressions{s, "/suppression/spam_reports"} }

type Contacts struct{ s *Sendgrid }

func (c Contacts) List(ctx context.Context) (any, error) {
	return c.s.Get(ctx, "/marketing/contacts", nil)
}

// Add upserts a contact; empty names and no list ids are left out.
func (c Contacts) Add(ctx context.Context, email, firstName, lastName string, listIDs ...string) (any, error) {
	contact := Object{"email": email}
	if firstName != "" {
		contact["first_name"] = firstName
	}
	if lastName != "" {
		contact["last_name"] = lastName
	}
	body := Object{"contacts": []Object{contact}}
	if len(listIDs) > 0 {
		body["list_ids"] = listIDs
	}
	return c.s.Put(ctx, "/marketing/contacts", body)
}

// Search runs an SGQL query, e.g. email LIKE 'ada%'.
func (c Contacts) Search(ctx context.Context, query string) (any, error) {
	return c.s.Post(ctx, "/marketing/contacts/search", Object{"query": query})
}

type Campaigns struct{ s *Sendgrid }

// List lists campaigns; pageSize 0 leaves it to SendGrid.
func (c Campaigns) List(ctx context.Context, pageSize int) (any, error) {
	query := url.Values{}
	if pageSize > 0 {
		query.Set("page_size", strconv.Itoa(pageSize))
	}
	return c.s.Get(ctx, "/marketing/campaigns", query)
}

func (c Campaigns) Get(ctx context.Context, id string) (any, error) {
	return c.s.Get(ctx, "/marketing/campaigns/"+url.PathEscape(id), nil)
}

type Stats struct{ s *Sendgrid }

// Get returns stats between two YYYY-MM-DD dates; empty dates are left out.
func (st Stats) Get(ctx context.Context, startDate, endDate string) (any, error) {
	query := url.Values{}
	if startDate != "" {
		query.Set("start_date", startDate)
	}
	if endDate != "" {
		query.Set("end_date", endDate)
	}
	return st.s.Get(ctx, "/stats", query)
}

type Suppressions struct {
	s    *Sendgrid
	path string
}

// List lists suppressions between two Unix times; zero values are left out.
func (sp Suppressions) List(ctx context.Context, startTime, endTime int64, limit int) (any, error) {
	query := url.Values{}
	if startTime > 0 {
		query.Set("start_time", strconv.FormatInt(startTime, 10))
	}
	if endTime > 0 {
		query.Set("end_time", strconv.FormatInt(endTime, 10))
	}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	return sp.s.Get(ctx, sp.path, query)
}
