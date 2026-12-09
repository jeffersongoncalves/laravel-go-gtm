// Package gtm renders the Google Tag Manager snippets for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same gtm group as the PHP package.
// [Render] returns the HTML for your layout.
package gtm

import (
	"context"
	"encoding/json"
	"html/template"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the gtm settings group.
type Settings struct {
	// GtmID is the container ID, GTM-XXXXXXX. Anything else = no snippet.
	GtmID string `json:"gtm_id"`
}

// Group is the spatie settings group.
func (Settings) Group() string { return "gtm" }

// HasValidID reports whether the ID is "GTM-" followed by uppercase letters and digits.
func (s Settings) HasValidID() bool {
	rest, ok := strings.CutPrefix(s.GtmID, "GTM-")
	return ok && rest != "" && !strings.ContainsFunc(rest, func(c rune) bool {
		return !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9')
	})
}

// Script returns the <head> snippet, or "" without a valid container ID.
func Script(s Settings, nonce string) template.HTML {
	if !s.HasValidID() {
		return ""
	}
	return template.HTML(`<!-- Google Tag Manager -->
<script` + nonceAttribute(nonce) + `>(function(w,d,s,l,i){w[l]=w[l]||[];w[l].push({'gtm.start':
new Date().getTime(),event:'gtm.js'});var f=d.getElementsByTagName(s)[0],
j=d.createElement(s),dl=l!='dataLayer'?'&l='+l:'';j.async=true;j.src=
'https://www.googletagmanager.com/gtm.js?id='+i+dl;var n=d.querySelector('[nonce]');
n&&j.setAttribute('nonce',n.nonce||n.getAttribute('nonce'));f.parentNode.insertBefore(j,f);
})(window,document,'script','dataLayer',` + js(s.GtmID) + `);</script>
<!-- End Google Tag Manager -->`)
}

// Noscript returns the <noscript> iframe for right after <body>, or "" without a valid
// container ID. Leave it out when a cookie banner holds GTM until consent.
func Noscript(s Settings) template.HTML {
	if !s.HasValidID() {
		return ""
	}
	return template.HTML(`<!-- Google Tag Manager (noscript) -->
<noscript><iframe src="https://www.googletagmanager.com/ns.html?id=` + s.GtmID + `" height="0" width="0" style="display:none;visibility:hidden"></iframe></noscript>
<!-- End Google Tag Manager (noscript) -->`)
}

// RenderBody is [Noscript] with the stored settings. It fails when the settings can't be read.
func RenderBody(ctx context.Context) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Noscript(s), nil
}

// Render is [Script] with the stored settings and the request's CSP nonce ([vite.CSPNonce],
// set by e.g. laravel-go-security-headers). It fails when the settings can't be read.
func Render(ctx context.Context) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Script(s, vite.CSPNonce(ctx)), nil
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

// e HTML-escapes text for content and quoted attributes.
func e(text string) string { return htmlEscaper.Replace(text) }

func nonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + e(nonce) + `"`
}

var jsEscaper = strings.NewReplacer("<", `\u003C`, ">", `\u003E`, "&", `\u0026`, "'", `\u0027`)

// js returns value as JSON safe inside a <script>, like Laravel's Js::from.
func js(value any) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if enc.Encode(value) != nil {
		return ""
	}
	return jsEscaper.Replace(strings.TrimSuffix(b.String(), "\n"))
}
