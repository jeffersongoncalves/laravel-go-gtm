package gtm_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	gtm "github.com/jeffersongoncalves/laravel-go-gtm"
)

func TestRendersHeadAndBodySnippets(t *testing.T) {
	s := gtm.Settings{GtmID: "GTM-AB12"}
	head := string(gtm.Script(s, "n"))
	if !strings.Contains(head, `<script nonce="n">`) || !strings.Contains(head, `'script','dataLayer',"GTM-AB12");</script>`) {
		t.Fatal(head)
	}
	if body := string(gtm.Noscript(s)); !strings.Contains(body, `ns.html?id=GTM-AB12"`) {
		t.Fatal(body)
	}
}

func TestValidatesTheContainerID(t *testing.T) {
	for _, id := range []string{"", "GTM-", "GTM-ab12", "UA-123", "GTM-AB 12"} {
		s := gtm.Settings{GtmID: id}
		if string(gtm.Script(s, "")) != "" || string(gtm.Noscript(s)) != "" {
			t.Fatal(id)
		}
	}
}

func TestRenderReadsTheStoredSettingsAndTheNonce(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := vite.WithCSPNonce(client.Context(), "n")

	html, err := gtm.Render(ctx)
	if err != nil || html != "" {
		t.Fatalf("Render without settings = %q, %v", html, err)
	}
	if err := settings.Save(ctx, gtm.Settings{GtmID: "GTM-AB12"}); err != nil {
		t.Fatal(err)
	}
	html, err = gtm.Render(ctx)
	if err != nil || !strings.Contains(string(html), `<script nonce="n"`) {
		t.Fatalf("Render = %q, %v", html, err)
	}

	body, err := gtm.RenderBody(ctx)
	if err != nil || !strings.Contains(string(body), "ns.html?id=GTM-AB12") {
		t.Fatalf("RenderBody = %q, %v", body, err)
	}
}
