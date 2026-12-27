package tui

import (
	"reflect"
	"testing"
)

func TestParseStringArrayValid(t *testing.T) {
	got, err := parseStringArray(`["Balanced","Performance"]`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Balanced", "Performance"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestParseStringArrayRejectsMalformedJSON(t *testing.T) {
	if _, err := parseStringArray(`not-json`); err == nil {
		t.Fatal("expected malformed JSON to return an error")
	}
}
