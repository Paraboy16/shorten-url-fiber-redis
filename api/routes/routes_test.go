package routes

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gofiber/fiber/v2"

	"github.com/Paraboy16/shorten-url-fiber-redis/config"
	"github.com/Paraboy16/shorten-url-fiber-redis/database"
)

// newTestApp runs the real app against an in-memory Redis.
func newTestApp(t *testing.T, change func(*config.Config)) (*fiber.App, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	store := database.New(mr.Addr(), "")
	t.Cleanup(func() { store.Close() })

	cfg := config.Config{BaseURL: "https://sho.rt", Host: "sho.rt", Quota: 100, QuotaWindow: 30 * time.Minute}
	if change != nil {
		change(&cfg)
	}
	return NewApp(cfg, store), mr
}

type result struct {
	status int
	header http.Header
	body   map[string]any
}

func send(t *testing.T, app *fiber.App, method, path, body string, headers ...string) result {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := app.Test(req, 5000)
	if err != nil {
		t.Errorf("%s %s: %v", method, path, err)
		return result{}
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := result{status: res.StatusCode, header: res.Header}
	_ = json.Unmarshal(raw, &out.body)
	return out
}

func wantStatus(t *testing.T, got result, want int) {
	t.Helper()
	if got.status != want {
		t.Fatalf("status = %d, want %d (body %v)", got.status, want, got.body)
	}
}

func TestShortenVisitAndCount(t *testing.T) {
	app, _ := newTestApp(t, nil)

	created := send(t, app, "POST", "/api/v1", `{"url":"example.com/page"}`)
	wantStatus(t, created, 201)
	short := created.body["short"].(string)
	if created.body["short_url"] != "https://sho.rt/"+short {
		t.Errorf("short_url = %v", created.body["short_url"])
	}
	if created.body["expiry"] != float64(24) || created.body["rate_limit"] != float64(99) {
		t.Errorf("unexpected defaults: %v", created.body)
	}

	for range 2 {
		visit := send(t, app, "GET", "/"+short, "")
		wantStatus(t, visit, 302)
		if got := visit.header.Get("Location"); got != "http://example.com/page" {
			t.Errorf("Location = %q", got)
		}
	}

	stats := send(t, app, "GET", "/api/v1/"+short, "")
	wantStatus(t, stats, 200)
	if stats.body["clicks"] != float64(2) {
		t.Errorf("clicks = %v, want 2", stats.body["clicks"])
	}
}

func TestCustomAlias(t *testing.T) {
	app, _ := newTestApp(t, nil)

	wantStatus(t, send(t, app, "POST", "/api/v1", `{"url":"https://example.com","short":"docs"}`), 201)
	wantStatus(t, send(t, app, "POST", "/api/v1", `{"url":"https://other.com","short":"docs"}`), 409)
	wantStatus(t, send(t, app, "POST", "/api/v1", `{"url":"https://other.com","short":"API"}`), 409)

	if got := send(t, app, "GET", "/docs", "").header.Get("Location"); got != "https://example.com" {
		t.Errorf("alias was overwritten, now points to %q", got)
	}
}

func TestAliasRaceHasOneWinner(t *testing.T) {
	app, _ := newTestApp(t, nil)
	statuses := make(chan int, 20)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			statuses <- send(t, app, "POST", "/api/v1", `{"url":"https://example.com","short":"race"}`).status
		})
	}
	wg.Wait()
	close(statuses)

	won := 0
	for status := range statuses {
		if status == 201 {
			won++
		}
	}
	if won != 1 {
		t.Errorf("%d requests got the alias, want 1", won)
	}
}

func TestRejectsBadInput(t *testing.T) {
	app, _ := newTestApp(t, nil)
	for name, body := range map[string]string{
		"broken JSON":     `{`,
		"missing URL":     `{}`,
		"bad URL":         `{"url":"nope"}`,
		"own domain":      `{"url":"https://sho.rt/x"}`,
		"short alias":     `{"url":"https://example.com","short":"ab"}`,
		"alias with path": `{"url":"https://example.com","short":"a/b/c"}`,
		"negative expiry": `{"url":"https://example.com","expiry":-1}`,
		"huge expiry":     `{"url":"https://example.com","expiry":99999}`,
	} {
		t.Run(name, func(t *testing.T) {
			got := send(t, app, "POST", "/api/v1", body)
			wantStatus(t, got, 400)
			if got.body["error"] == "" || got.body["error"] == nil {
				t.Error("no error message")
			}
		})
	}
}

func TestLinksExpire(t *testing.T) {
	app, mr := newTestApp(t, nil)
	wantStatus(t, send(t, app, "POST", "/api/v1", `{"url":"https://example.com","short":"brief","expiry":1}`), 201)

	mr.FastForward(59 * time.Minute)
	wantStatus(t, send(t, app, "GET", "/brief", ""), 302)

	mr.FastForward(2 * time.Minute)
	wantStatus(t, send(t, app, "GET", "/brief", ""), 404)
	wantStatus(t, send(t, app, "GET", "/api/v1/brief", ""), 404)
}

func TestRateLimit(t *testing.T) {
	app, mr := newTestApp(t, func(cfg *config.Config) { cfg.Quota = 2 })
	const body = `{"url":"https://example.com"}`

	// Rejected input must not use up the allowance.
	wantStatus(t, send(t, app, "POST", "/api/v1", `{"url":"nope"}`), 400)

	wantStatus(t, send(t, app, "POST", "/api/v1", body), 201)
	wantStatus(t, send(t, app, "POST", "/api/v1", body), 201)

	limited := send(t, app, "POST", "/api/v1", body)
	wantStatus(t, limited, 429)
	if limited.body["rate_limit_reset"] != float64(30) || limited.header.Get("Retry-After") != "1800" {
		t.Errorf("unexpected reset: %v, Retry-After %q", limited.body, limited.header.Get("Retry-After"))
	}

	mr.FastForward(31 * time.Minute)
	wantStatus(t, send(t, app, "POST", "/api/v1", body), 201)
}

func TestClientIPHeader(t *testing.T) {
	const body = `{"url":"https://example.com"}`

	// app.Test requests come from 0.0.0.0.
	t.Run("trusted proxy", func(t *testing.T) {
		app, _ := newTestApp(t, func(cfg *config.Config) {
			cfg.Quota = 1
			cfg.TrustedProxies = []string{"0.0.0.0"}
		})
		wantStatus(t, send(t, app, "POST", "/api/v1", body, "X-Real-IP", "203.0.113.1"), 201)
		wantStatus(t, send(t, app, "POST", "/api/v1", body, "X-Real-IP", "203.0.113.2"), 201)
		wantStatus(t, send(t, app, "POST", "/api/v1", body, "X-Real-IP", "203.0.113.1"), 429)
	})
	t.Run("untrusted client can't dodge the limit", func(t *testing.T) {
		app, _ := newTestApp(t, func(cfg *config.Config) {
			cfg.Quota = 1
			cfg.TrustedProxies = []string{"10.0.0.0/8"}
		})
		wantStatus(t, send(t, app, "POST", "/api/v1", body, "X-Real-IP", "203.0.113.1"), 201)
		wantStatus(t, send(t, app, "POST", "/api/v1", body, "X-Real-IP", "203.0.113.2"), 429)
	})
}

func TestUnknownLink(t *testing.T) {
	app, _ := newTestApp(t, nil)
	wantStatus(t, send(t, app, "GET", "/missing", ""), 404)
	wantStatus(t, send(t, app, "GET", "/favicon.ico", ""), 404)
}

func TestRedisDown(t *testing.T) {
	app, mr := newTestApp(t, nil)
	wantStatus(t, send(t, app, "GET", "/health", ""), 200)

	mr.SetError("LOADING")
	wantStatus(t, send(t, app, "GET", "/health", ""), 503)
	got := send(t, app, "POST", "/api/v1", `{"url":"https://example.com"}`)
	wantStatus(t, got, 500)
	if strings.Contains(got.body["error"].(string), "LOADING") {
		t.Error("internal error leaked to the client")
	}
}
