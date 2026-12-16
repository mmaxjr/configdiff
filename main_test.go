package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestNormalizeConfigJSON(t *testing.T) {
	got, err := normalizeConfig("config.json", []byte(`{"b":2,"a":{"enabled":true}}`))
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"a\": {\n    \"enabled\": true\n  },\n  \"b\": 2\n}"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestNormalizeConfigYAML(t *testing.T) {
	got, err := normalizeConfig("config.yaml", []byte("service:\n  port: 8080\n  enabled: true\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"service\": {\n    \"enabled\": true,\n    \"port\": 8080\n  }\n}"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDiffLinesShowsChanges(t *testing.T) {
	got := diffLines("port=80\nhost=old", "port=8080\nhost=old\nmode=prod")
	want := []string{"- port=80", "+ port=8080", "  host=old", "+ mode=prod"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestDiffLinesIdenticalFiles(t *testing.T) {
	if got := diffLines("a\nb", "a\nb"); !reflect.DeepEqual(got, []string{"  a", "  b"}) {
		t.Fatalf("got %v", got)
	}
}

func TestMaskSecrets(t *testing.T) {
	got := maskSecrets("token=abc123 password: hunter2 mode=prod")
	want := "token=*** password: *** mode=prod"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDiffEntries(t *testing.T) {
	got := diffEntries("token=old\nmode=prod", "token=new\nmode=dev")
	if got[0].Status != "changed" || got[0].Old != "token=***" || got[0].New != "token=***" {
		t.Fatalf("unexpected secret diff: %+v", got[0])
	}
}

func TestStructuredConfigSecretsAreMasked(t *testing.T) {
	left, err := normalizeConfig("config.json", []byte(`{"credentials":{"api_key":"old-value"}}`))
	if err != nil {
		t.Fatal(err)
	}
	right, err := normalizeConfig("config.yaml", []byte("credentials:\n  api_key: new-value\n"))
	if err != nil {
		t.Fatal(err)
	}
	entries := diffEntries(left, right)
	for _, entry := range entries {
		if strings.Contains(entry.Old+entry.New, "old-value") || strings.Contains(entry.Old+entry.New, "new-value") {
			t.Fatalf("secret leaked in structured diff: %+v", entry)
		}
	}
	if len(entries) == 0 {
		t.Fatal("expected a structured configuration change")
	}
}

func TestStructuredDiffReportsNestedPaths(t *testing.T) {
	left, err := parseStructuredConfig("config.yaml", []byte("service:\n  port: 8080\n  labels:\n    tier: web\n"))
	if err != nil {
		t.Fatal(err)
	}
	right, err := parseStructuredConfig("config.yaml", []byte("service:\n  port: 9090\n  labels:\n    tier: api\n"))
	if err != nil {
		t.Fatal(err)
	}
	got := structuredDiff(left, right, "")
	if len(got) != 2 || got[0].Path != "service.labels.tier" || got[1].Path != "service.port" {
		t.Fatalf("unexpected recursive diff: %+v", got)
	}
}
