package main

import (
	"reflect"
	"testing"
)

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
