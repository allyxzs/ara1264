package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemoOrdering(t *testing.T) {
	r := Demo()
	if !(r.Items[0].Total < r.Items[1].Total && r.Items[1].Total < r.Items[2].Total) {
		t.Fatalf("expected optimistic < base < conservative: %+v", r.Items)
	}
}
func TestNoEscalationMath(t *testing.T) {
	r, err := Simulate(Input{Monthly: 1000, Months: 12})
	if err != nil || r.Items[1].Total != 12000 {
		t.Fatalf("base=%v err=%v", r.Items[1].Total, err)
	}
}
func TestDiscount(t *testing.T) {
	r, _ := Simulate(Input{Monthly: 1000, Months: 10, DiscountPct: 10})
	if r.Items[1].Total != 9000 {
		t.Fatalf("got %v", r.Items[1].Total)
	}
}
func TestValidation(t *testing.T) {
	if _, err := Simulate(Input{Monthly: 0, Months: 12}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := Simulate(Input{Monthly: 100, Months: 0}); err == nil {
		t.Fatal("expected error")
	}
}
func TestParseWrapper(t *testing.T) {
	r, err := ParseInput([]byte(`{"scenario":{"monthly":100,"months":2}}`))
	if err != nil || r.Items[1].Total != 200 {
		t.Fatalf("%v %v", r, err)
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "Base") {
		t.Fatal("grafico")
	}
}
func TestI18n(t *testing.T) {
	m := regexp.MustCompile(`(?s)const I18N=(\{.*?\});\nconst KEY`).FindStringSubmatch(pageHTML)
	if m == nil {
		t.Fatal("I18N not found")
	}
	var d map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &d); err != nil {
		t.Fatal(err)
	}
	if len(d) != 3 || len(d["en"]) != len(d["pt"]) || len(d["en"]) != len(d["es"]) {
		t.Fatalf("key counts %d %d %d", len(d["en"]), len(d["pt"]), len(d["es"]))
	}
	for k := range d["en"] {
		if _, ok := d["pt"][k]; !ok {
			t.Fatalf("pt missing %s", k)
		}
		if _, ok := d["es"][k]; !ok {
			t.Fatalf("es missing %s", k)
		}
	}
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1264-lang", `||"en"`} {
		if !strings.Contains(pageHTML, s) {
			t.Fatalf("page missing %s", s)
		}
	}
}
func TestReadmes(t *testing.T) {
	en, _ := os.ReadFile("README.md")
	pt, _ := os.ReadFile("README.pt-BR.md")
	es, _ := os.ReadFile("README.es.md")
	if !strings.Contains(string(en), "README.pt-BR.md") || !strings.Contains(string(en), "README.es.md") ||
		!strings.Contains(string(pt), "README.md") || !strings.Contains(string(es), "README.pt-BR.md") {
		t.Fatal("readme links")
	}
}
