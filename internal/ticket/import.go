package ticket

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/Elpulgo/azdo/internal/provider"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"gopkg.in/yaml.v3"
)

// Import applies a file written by Export to the work item it names and
// returns the names of the changed fields. Only fields that differ from the
// server are sent, so an unchanged description keeps its original HTML.
// It fails if the work item changed on the server since the export.
func Import(p provider.Provider, content []byte) ([]string, error) {
	fm, body, err := parse(content)
	if err != nil {
		return nil, err
	}
	wi, err := p.GetWorkItem(fm.Scope, fm.ID)
	if err != nil {
		return nil, err
	}
	if wi.Identity.Kind == provider.KindGitHub {
		if fm.UpdatedAt != wi.ChangedDate.UTC().Format(time.RFC3339) {
			return nil, fmt.Errorf("work item %d changed on the server since export (updated_at %s); export it again",
				fm.ID, wi.ChangedDate.UTC().Format(time.RFC3339))
		}
	} else if fm.Rev != wi.Rev {
		return nil, fmt.Errorf("work item %d changed on the server since export (rev %d, file has %d); export it again",
			fm.ID, wi.Rev, fm.Rev)
	}

	var changed []string
	u := provider.WorkItemUpdate{Rev: wi.Rev}
	if fm.Title != wi.Title {
		u.Title = &fm.Title
		changed = append(changed, "title")
	}
	current, err := descriptionMarkdown(*wi)
	if err != nil {
		return nil, err
	}
	if body != current {
		desc := body
		if !wi.DescriptionMarkdown {
			if desc, err = markdownToHTML(body); err != nil {
				return nil, fmt.Errorf("convert description: %w", err)
			}
		}
		u.Description = &desc
		changed = append(changed, "description")
	}
	if u.Title != nil || u.Description != nil {
		if err := p.UpdateWorkItem(fm.Scope, fm.ID, u); err != nil {
			return nil, err
		}
	}

	if fm.State != wi.State {
		if err := p.UpdateWorkItemState(fm.Scope, fm.ID, fm.State); err != nil {
			return changed, err
		}
		changed = append(changed, "state")
	}

	tagsChanged, err := syncTags(p, *wi, fm)
	if tagsChanged {
		changed = append(changed, "tags")
	}
	return changed, err
}

// Scope returns the scope named in the front matter of content, so callers
// can pick the backend before calling Import.
func Scope(content []byte) (string, error) {
	fm, _, err := parse(content)
	return fm.Scope, err
}

// parse splits content into front matter and trimmed Markdown body.
func parse(content []byte) (frontMatter, string, error) {
	var fm frontMatter
	lines := strings.Split(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n")
	if len(lines) == 0 || lines[0] != "---" {
		return fm, "", fmt.Errorf("file must start with a '---' front matter line")
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if lines[i] == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return fm, "", fmt.Errorf("front matter has no closing '---' line")
	}
	if err := yaml.Unmarshal([]byte(strings.Join(lines[1:end], "\n")), &fm); err != nil {
		return fm, "", fmt.Errorf("parse front matter: %w", err)
	}
	switch {
	case fm.Scope == "":
		return fm, "", fmt.Errorf("front matter: scope is missing")
	case fm.ID == 0:
		return fm, "", fmt.Errorf("front matter: id is missing")
	case strings.TrimSpace(fm.Title) == "":
		return fm, "", fmt.Errorf("front matter: title is empty")
	}
	return fm, strings.TrimSpace(strings.Join(lines[end+1:], "\n")), nil
}

// syncTags adds and removes tags (compared case-insensitively) so that the
// work item has the tags listed in fm.
func syncTags(p provider.Provider, wi provider.WorkItem, fm frontMatter) (bool, error) {
	have := map[string]bool{}
	for _, t := range splitTags(wi.Tags) {
		have[strings.ToLower(t)] = true
	}
	want := map[string]bool{}
	changed := false
	for _, t := range fm.Tags {
		want[strings.ToLower(t)] = true
		if have[strings.ToLower(t)] {
			continue
		}
		tag, err := provider.NormalizeTag(t, wi.Identity.Kind)
		if err != nil {
			return changed, err
		}
		if err := p.AddWorkItemTag(fm.Scope, fm.ID, tag); err != nil {
			return changed, err
		}
		changed = true
	}
	for _, t := range splitTags(wi.Tags) {
		if want[strings.ToLower(t)] {
			continue
		}
		if err := p.RemoveWorkItemTag(fm.Scope, fm.ID, t); err != nil {
			return changed, err
		}
		changed = true
	}
	return changed, nil
}

// md renders Markdown to HTML. Raw HTML passes through so that mentions kept
// by Export survive. Linkify stays off: it would wrap URLs inside link text
// again on every round trip.
var md = goldmark.New(
	goldmark.WithExtensions(extension.Table, extension.Strikethrough, extension.TaskList),
	goldmark.WithRendererOptions(gmhtml.WithUnsafe()),
)

func markdownToHTML(s string) (string, error) {
	var buf bytes.Buffer
	if err := md.Convert([]byte(s), &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}
