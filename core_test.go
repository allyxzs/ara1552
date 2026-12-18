package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	r, err := Analyze(DemoPayload())
	if err != nil {
		t.Fatal(err)
	}
	if r.Areas != 6 || r.FlaggedAreas != 2 || r.LowestArea != "Transport" || r.HighestArea != "Culture" {
		t.Fatalf("unexpected report: %+v", r)
	}
	if r.ExecutionPct < 88 || r.ExecutionPct > 90 {
		t.Fatalf("execution pct %v", r.ExecutionPct)
	}
}
func TestInvalid(t *testing.T) {
	if _, err := Analyze(Payload{}); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := Analyze(Payload{Items: []BudgetItem{{"X", -1, 0}}}); err == nil {
		t.Fatal("negative should fail")
	}
}
func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), "#60a5fa") {
		t.Fatal("chart not deterministic")
	}
}
func TestTrilingual(t *testing.T) {
	for _, tok := range []string{`"en"`, `"pt"`, `"es"`, `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage"} {
		if !strings.Contains(paginaHTML, tok) {
			t.Fatalf("page missing %s", tok)
		}
	}
	for _, key := range []string{"title", "run", "disclaimer", "heroTitle"} {
		if strings.Count(paginaHTML, `"`+key+`"`) < 3 {
			t.Fatalf("key %s not in 3 languages", key)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		if _, err := os.Stat(f); err != nil {
			t.Fatalf("missing %s", f)
		}
	}
	b, _ := os.ReadFile("README.md")
	if !strings.Contains(string(b), "README.pt-BR.md") || !strings.Contains(string(b), "README.es.md") {
		t.Fatal("README links missing")
	}
}
