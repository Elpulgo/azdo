package main

import "testing"

func TestResolveScope(t *testing.T) {
	if got, err := resolveScope("", []string{"only"}); err != nil || got != "only" {
		t.Errorf("single scope: got %q, %v", got, err)
	}
	if got, err := resolveScope("b", []string{"a", "b"}); err != nil || got != "b" {
		t.Errorf("flag wins: got %q, %v", got, err)
	}
	if _, err := resolveScope("", []string{"a", "b"}); err == nil {
		t.Error("several scopes without flag: want error, got nil")
	}
	if _, err := resolveScope("", nil); err == nil {
		t.Error("no scopes: want error, got nil")
	}
}
