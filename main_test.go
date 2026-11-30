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
