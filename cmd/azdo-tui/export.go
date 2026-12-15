package main

import (
	"flag"
	"fmt"
	"slices"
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
	s, err := resolveScope(*scope, cfg)
	if err != nil {
		return err
	}
	p, err := newCLIProvider(cfg, s)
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

// resolveScope returns flagScope if it is configured, or the only configured
// scope when the flag is empty.
func resolveScope(flagScope string, cfg *config.Config) (string, error) {
	var scopes []string
	if cfg.HasAzure() {
		scopes = append(scopes, cfg.Projects...)
	}
	if cfg.HasGitHub() {
		scopes = append(scopes, cfg.GitHub.Repos...)
	}
	switch {
	case flagScope != "" && slices.Contains(scopes, flagScope):
		return flagScope, nil
	case flagScope != "":
		return "", fmt.Errorf("scope %q is not configured; configured scopes: %s", flagScope, strings.Join(scopes, ", "))
	case len(scopes) == 1:
		return scopes[0], nil
	case len(scopes) == 0:
		return "", fmt.Errorf("no provider configured: run 'azdo' once to set up Azure DevOps or GitHub")
	default:
		return "", fmt.Errorf("several scopes configured, choose one with --scope: %s", strings.Join(scopes, ", "))
	}
}

// newCLIProvider builds only the backend that serves scope, for
// non-interactive subcommands: no notification stores, and no PAT prompt.
// scope must come from resolveScope.
func newCLIProvider(cfg *config.Config, scope string) (provider.Provider, error) {
	store := config.NewKeyringStore()
	if cfg.HasAzure() && slices.Contains(cfg.Projects, scope) {
		pat, err := store.GetPAT()
		if err != nil {
			return nil, fmt.Errorf("Azure DevOps PAT not found: run 'azdo auth': %w", err)
		}
		mc, err := azdevops.NewMultiClient(cfg.Organization, cfg.Projects, pat, cfg.DisplayNames)
		if err != nil {
			return nil, fmt.Errorf("failed to create Azure DevOps client: %w", err)
		}
		return azdevops.NewAdapter(mc), nil
	}
	token, err := store.GetGitHubToken()
	if err != nil {
		return nil, fmt.Errorf("GitHub token not found: run 'azdo auth' or set GITHUB_TOKEN: %w", err)
	}
	conv := github.LabelConvention{TypePrefix: cfg.GitHub.TypePrefix, PriorityPrefix: cfg.GitHub.PriorityPrefix}
	mc, err := github.NewMultiClient(cfg.GitHub.Repos, token, conv, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create GitHub client: %w", err)
	}
	return github.NewAdapter(mc), nil
}
