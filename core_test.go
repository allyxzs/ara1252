package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDemoPanel(t *testing.T) {
	res, err := Panel(Demo)
	if err != nil || len(res.Items) != 4 {
		t.Fatalf("demo: %v %+v", err, res)
	}
	if res.Summary.OnTarget != 2 || res.Summary.BelowTarget != 2 {
		t.Fatalf("counts: %+v", res.Summary)
	}
}
func TestAttainment(t *testing.T) {
	res, _ := Panel(Input{Items: []Item{{Name: "X", Current: 15, Target: 20, Units: 10}}})
	if res.Items[0].AttainmentPct != 75 || res.Items[0].Gap != 50 || res.Items[0].Status != "below" {
		t.Fatalf("row: %+v", res.Items[0])
	}
}
func TestInvalid(t *testing.T) {
	if _, err := Panel(Input{}); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := Panel(Input{Items: []Item{{Name: "X", Current: 1, Target: 0, Units: 1}}}); err == nil {
		t.Fatal("target 0 should fail")
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "<svg") {
		t.Fatal("grafico")
	}
}
func TestHealthEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":12520`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
}
func TestI18nDictionaries(t *testing.T) {
	for _, lg := range []string{"en:", "pt:", "es:"} {
		if !strings.Contains(Page, lg) {
			t.Fatalf("missing %s", lg)
		}
	}
	for _, k := range []string{"title", "subtitle", "hero1", "hero2", "hero3", "run", "demo", "input", "result", "summary", "items", "ok", "err", "note", "footer"} {
		if strings.Count(Page, `"`+k+`"`) < 3 {
			t.Fatalf("key %s not in 3 languages", k)
		}
	}
}
func TestI18nSelector(t *testing.T) {
	for _, lg := range []string{"en", "pt", "es"} {
		if !strings.Contains(Page, `data-lang="`+lg+`"`) {
			t.Fatalf("selector %s", lg)
		}
	}
	if !strings.Contains(Page, `localStorage.getItem("ara1252-lang")||"en"`) ||
		!strings.Contains(Page, `localStorage.setItem("ara1252-lang",lang)`) {
		t.Fatal("localStorage preference / EN default")
	}
}
func TestReadmes(t *testing.T) {
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		s := string(raw)
		if !strings.Contains(s, "README.pt-BR.md") || !strings.Contains(s, "README.es.md") || !strings.Contains(s, "assets/demo.gif") {
			t.Fatalf("%s links", name)
		}
	}
}
