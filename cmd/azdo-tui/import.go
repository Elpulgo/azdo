package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Elpulgo/azdo/internal/config"
	"github.com/Elpulgo/azdo/internal/ticket"
)

// runImport updates the work item named in a file written by 'azdo ticket export'.
func runImport(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: azdo ticket import FILE")
	}
	content, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	scope, err := ticket.Scope(content)
	if err != nil {
		return err
	}
	s, err := resolveScope(scope, cfg)
	if err != nil {
		return err
	}
	p, err := newCLIProvider(cfg, s)
	if err != nil {
		return err
	}
	changed, err := ticket.Import(p, content)
	if len(changed) > 0 {
		fmt.Printf("updated %s\n", strings.Join(changed, ", "))
	}
	if err != nil {
		return err
	}
	if len(changed) == 0 {
		fmt.Println("no changes")
	}
	return nil
}
