package main

import (
	"flag"
	"fmt"
	"strconv"
	"strings"

	"github.com/Elpulgo/azdo/internal/azdevops"
	"github.com/Elpulgo/azdo/internal/config"
	"github.com/Elpulgo/azdo/internal/github"
	"github.com/Elpulgo/azdo/internal/provider"
	"github.com/Elpulgo/azdo/internal/ticket"
)

// runExport prints one work item as Markdown to stdout. --scope is the
// Azure DevOps project or GitHub owner/repo; it may be omitted when only one
// is configured.
func runExport(args []string) error {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	scope := fs.String("scope", "", "Azure DevOps project or GitHub owner/repo")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: azdo ticket export [--scope SCOPE] ID")
	}
	id, err := strconv.Atoi(fs.Arg(0))
	if err != nil {
		return fmt.Errorf("invalid work item ID %q", fs.Arg(0))
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	p, err := newCLIProvider(cfg)
	if err != nil {
		return err
	}
	s, err := resolveScope(*scope, p.Scopes())
	if err != nil {
		return err
	}

	wi, err := p.GetWorkItem(s, id)
	if err != nil {
		return err
	}
	out, err := ticket.Export(*wi)
	if err != nil {
		return err
	}
	fmt.Print(out)
	return nil
}

// resolveScope returns flagScope, or the only configured scope when the flag
// is empty.
func resolveScope(flagScope string, scopes []string) (string, error) {
	if flagScope != "" {
		return flagScope, nil
	}
	if len(scopes) != 1 {
		return "", fmt.Errorf("several scopes configured, choose one with --scope: %s", strings.Join(scopes, ", "))
	}
	return scopes[0], nil
}

// newCLIProvider builds the configured backends for non-interactive
// subcommands: no notification stores, and no PAT prompt.
func newCLIProvider(cfg *config.Config) (*provider.CompositeProvider, error) {
	store := config.NewKeyringStore()
	var backends []provider.Provider
	if cfg.HasAzure() {
		pat, err := store.GetPAT()
		if err != nil {
			return nil, fmt.Errorf("Azure DevOps PAT not found: run 'azdo auth' or set AZDO_PAT: %w", err)
		}
		mc, err := azdevops.NewMultiClient(cfg.Organization, cfg.Projects, pat, cfg.DisplayNames)
		if err != nil {
			return nil, fmt.Errorf("failed to create Azure DevOps client: %w", err)
		}
		backends = append(backends, azdevops.NewAdapter(mc))
	}
	if cfg.HasGitHub() {
		token, err := store.GetGitHubToken()
		if err != nil {
			return nil, fmt.Errorf("GitHub token not found: run 'azdo auth' or set GITHUB_TOKEN: %w", err)
		}
		conv := github.LabelConvention{TypePrefix: cfg.GitHub.TypePrefix, PriorityPrefix: cfg.GitHub.PriorityPrefix}
		mc, err := github.NewMultiClient(cfg.GitHub.Repos, token, conv, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create GitHub client: %w", err)
		}
		backends = append(backends, github.NewAdapter(mc))
	}
	if len(backends) == 0 {
		return nil, fmt.Errorf("no provider configured: run 'azdo' once to set up Azure DevOps or GitHub")
	}
	return provider.NewCompositeProvider(backends...), nil
}
