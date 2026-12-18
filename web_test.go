package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	status, _, body := handle("GET", "/api/health", nil)
	if status != 200 {
		t.Fatal(status)
	}
	var got map[string]any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if got["ok"] != true || got["agente"] != "ara1764" || got["porta"] != float64(17640) {
		t.Fatalf("health %v", got)
	}
}

func TestDemoAndScoreEndpoints(t *testing.T) {
	if status, _, _ := handle("GET", "/api/demo", nil); status != 200 {
		t.Fatal("demo", status)
	}
	body, _ := json.Marshal(DemoInput())
	if status, _, _ := handle("POST", "/api/score", body); status != 200 {
		t.Fatal("score", status)
	}
	if status, _, _ := handle("POST", "/api/score", []byte("{bad")); status != 400 {
		t.Fatal("bad input", status)
	}
	if status, _, _ := handle("GET", "/nope", nil); status != 404 {
		t.Fatal("404", status)
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1764-lang") || "en"`,
		`"disclaimerText"`,
	} {
		if !strings.Contains(PAGE, needle) {
			t.Fatal("missing", needle)
		}
	}
	// Same keys in the three dictionaries: anchors appear exactly 3 times.
	for _, key := range []string{`"subtitle":`, `"calculate":`, `"footer":`} {
		if got := strings.Count(PAGE, key); got != 3 {
			t.Fatalf("key %s appears %d times, want 3", key, got)
		}
	}
	// Full key-set equality, parsed from the embedded dictionary.
	start := strings.Index(PAGE, "var I18N = ") + len("var I18N = ")
	end := strings.Index(PAGE, ";\nvar FIELDS")
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(PAGE[start:end]), &dicts); err != nil {
		t.Fatal(err)
	}
	if len(dicts["en"]) != len(dicts["pt"]) || len(dicts["en"]) != len(dicts["es"]) {
		t.Fatal("dictionary sizes differ")
	}
	for k := range dicts["en"] {
		if dicts["pt"][k] == "" || dicts["es"][k] == "" {
			t.Fatal("missing translation", k)
		}
	}
}

func TestReadmes(t *testing.T) {
	en, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, needle := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
		if !strings.Contains(string(en), needle) {
			t.Fatal("README missing", needle)
		}
	}
	for _, name := range []string{"README.pt-BR.md", "README.es.md"} {
		if _, err := os.Stat(name); err != nil {
			t.Fatal(name, err)
		}
	}
}
