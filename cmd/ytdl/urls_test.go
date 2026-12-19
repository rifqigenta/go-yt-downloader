package main

import (
	"slices"
	"strings"
	"testing"
)

func TestReadURLList(t *testing.T) {
	in := "\ufeff# daftar tes\nhttps://youtu.be/a\n\n  https://youtu.be/b  \n# komentar\n"

	got, err := readURLList(strings.NewReader(in))
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	want := []string{"https://youtu.be/a", "https://youtu.be/b"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDedupe(t *testing.T) {
	got := dedupe([]string{"a", "b", "a", "c", "b"})
	want := []string{"a", "b", "c"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
