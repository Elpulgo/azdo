package main

import (
	"testing"

	"github.com/Elpulgo/azdo/internal/config"
)

func TestResolveScope(t *testing.T) {
	azure := &config.Config{Organization: "org", Projects: []string{"P"}}
	both := &config.Config{Organization: "org", Projects: []string{"P"}}
	both.GitHub.Repos = []string{"acme/api"}
	noOrg := &config.Config{Projects: []string{"P"}}
	noOrg.GitHub.Repos = []string{"acme/api"}

	cases := []struct {
		name, flag string
		cfg        *config.Config
		want       string
		wantErr    bool
	}{
		{"single scope is the default", "", azure, "P", false},
		{"flag selects Azure project", "P", both, "P", false},
		{"flag selects GitHub repo", "acme/api", both, "acme/api", false},
		{"several scopes need the flag", "", both, "", true},
		{"unknown flag scope", "Other", both, "", true},
		{"projects without organization are ignored", "", noOrg, "acme/api", false},
		{"nothing configured", "", &config.Config{}, "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveScope(tc.flag, tc.cfg)
			if (err != nil) != tc.wantErr || got != tc.want {
				t.Errorf("got %q, %v; want %q, error=%v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}
