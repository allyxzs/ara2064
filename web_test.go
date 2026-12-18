package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var h map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&h)
	if h["agente"] != "ara2064" || h["porta"].(float64) != 20640 {
		t.Fatalf("health = %v", h)
	}
	resp, err = http.Post(srv.URL+"/api/plan", "application/json",
		strings.NewReader(`{"students":640,"teachers":32,"ai_hours":2.5,"budget_per_student":420,"device_access_pct":86,"training_hours":24}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("plan status %v %v", resp.StatusCode, err)
	}
	var r Result
	_ = json.NewDecoder(resp.Body).Decode(&r)
	if r.Agente != "ara2064" || len(r.Metrics) != 6 {
		t.Fatalf("result = %+v", r)
	}
}
func TestI18nThreeLanguages(t *testing.T) {
	for _, lang := range []string{`"en":`, `"pt":`, `"es":`} {
		if !strings.Contains(pageHTML, lang) {
			t.Fatalf("missing %s", lang)
		}
	}
	for _, key := range []string{`"noFlags":`, `"run":`, `"limits":`, `"flag_access_gap":`} {
		if strings.Count(pageHTML, key) != 3 {
			t.Fatalf("key %s count != 3", key)
		}
	}
	if !strings.Contains(pageHTML, "localStorage") {
		t.Fatal("language preference must persist")
	}
}
func TestReadmesLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(b), other) {
				t.Fatalf("%s does not link %s", f, other)
			}
		}
	}
}
