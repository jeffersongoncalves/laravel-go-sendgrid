package sendgrid_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	sendgrid "github.com/jeffersongoncalves/laravel-go-sendgrid"
)

func newApp(t *testing.T, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{Packages: []laravel.Package{sendgrid.New()}}, with...)
}

func TestPayload(t *testing.T) {
	s := sendgrid.WithConfig(sendgrid.Config{FromEmail: "no-reply@example.com", FromName: "Acme"})

	m := sendgrid.To("ada@example.com, bob@example.com")
	m.Subject, m.Text, m.HTML, m.ReplyTo = "Hi", "Hello", "Hello in HTML", "help@example.com"
	got, _ := json.Marshal(s.Payload(m))
	want := `{"content":[{"type":"text/plain","value":"Hello"},{"type":"text/html","value":"Hello in HTML"}],` +
		`"from":{"email":"no-reply@example.com","name":"Acme"},` +
		`"personalizations":[{"to":[{"email":"ada@example.com"},{"email":"bob@example.com"}]}],` +
		`"reply_to":{"email":"help@example.com"},"subject":"Hi"}`
	if string(got) != want {
		t.Errorf("payload = %s", got)
	}

	tpl := sendgrid.To("ada@example.com")
	tpl.TemplateID, tpl.TemplateData, tpl.Text, tpl.From = "d-123", map[string]any{"name": "Ada"}, "ignored", "sales@example.com"
	payload := s.Payload(tpl)
	if payload["template_id"] != "d-123" || payload["content"] != nil {
		t.Errorf("template payload = %v", payload)
	}
	if from := payload["from"].(sendgrid.Object); from["email"] != "sales@example.com" {
		t.Errorf("from = %v", from)
	}
}

func TestSendsWithTheEnvironmentAndReportsErrors(t *testing.T) {
	client := newApp(t, laraveltest.Env(map[string]string{
		"SENDGRID_API_KEY": "SG.key", "SENDGRID_BASE_URL": "http://sendgrid.test/v3",
	}))
	fake := httpclienttest.New(client).
		Respond("*/suppression/bounces*", httpclienttest.JSON(map[string]any{"errors": []any{map[string]any{"message": "forbidden"}}}).WithStatus(403)).
		Respond("*", httpclienttest.JSON(map[string]any{}).WithStatus(202))
	s := sendgrid.From(client.Context())

	if _, err := s.Send(client.Context(), sendgrid.To("ada@example.com")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Contacts().Add(client.Context(), "ada@example.com", "Ada", "", "list-1"); err != nil {
		t.Fatal(err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.URL == "http://sendgrid.test/v3/mail/send" && req.HasHeader("Authorization", "Bearer SG.key")
	})
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		var body map[string]any
		_ = json.Unmarshal(req.Body, &body)
		contact, _ := body["contacts"].([]any)
		return strings.HasSuffix(req.URL, "/marketing/contacts") && len(contact) == 1 && len(contact[0].(map[string]any)) == 2
	})

	var apiErr *sendgrid.APIError
	_, err := s.Bounces().List(client.Context(), 0, 0, 100)
	if !errors.As(err, &apiErr) || apiErr.Status != 403 || apiErr.Message != "forbidden" {
		t.Errorf("err = %v", err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/suppression/bounces?limit=100")
	})
}
