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
// A missing state or tags key, or an empty body, leaves that field unchanged.
// It fails if the work item changed on the server since the export, and
// checks state and tags before the first write.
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

	// Validate everything that can fail before the first write, so a
	// rejected import leaves the work item untouched.
	stateChanged := fm.State != "" && fm.State != wi.State
	if stateChanged {
		if err := checkState(p, fm.Scope, wi.WorkItemType, fm.State); err != nil {
			return nil, err
		}
	}
	var add, remove []string
	if fm.Tags != nil {
		if add, remove, err = tagChanges(wi.Tags, *fm.Tags, wi.Identity.Kind); err != nil {
			return nil, err
		}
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
	if body != "" && body != current {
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

	if stateChanged {
		if err := p.UpdateWorkItemState(fm.Scope, fm.ID, fm.State); err != nil {
			return changed, err
		}
		changed = append(changed, "state")
	}

	for _, t := range add {
		if err := p.AddWorkItemTag(fm.Scope, fm.ID, t); err != nil {
			return changed, err
		}
	}
	for _, t := range remove {
		if err := p.RemoveWorkItemTag(fm.Scope, fm.ID, t); err != nil {
			return changed, err
		}
	}
	if len(add)+len(remove) > 0 {
		changed = append(changed, "tags")
	}
	return changed, nil
}

// checkState fails unless state is valid for the work item type.
func checkState(p provider.Provider, scope, workItemType, state string) error {
	states, err := p.GetWorkItemTypeStates(scope, workItemType)
	if err != nil {
		return err
	}
	for _, s := range states {
		if strings.EqualFold(s.Name, state) {
			return nil
		}
	}
	return fmt.Errorf("state %q is not valid for %s", state, workItemType)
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

// tagChanges returns the tags to add (normalized) and remove so that the
// work item's "; "-separated tags have becomes want. Tags are compared
// case-insensitively.
func tagChanges(have string, want []string, kind provider.Kind) (add, remove []string, err error) {
	haveSet := map[string]bool{}
	for _, t := range splitTags(have) {
		haveSet[strings.ToLower(t)] = true
	}
	wantSet := map[string]bool{}
	for _, t := range want {
		wantSet[strings.ToLower(t)] = true
		if haveSet[strings.ToLower(t)] {
			continue
		}
		tag, err := provider.NormalizeTag(t, kind)
		if err != nil {
			return nil, nil, err
		}
		add = append(add, tag)
	}
	for _, t := range splitTags(have) {
		if !wantSet[strings.ToLower(t)] {
			remove = append(remove, t)
		}
	}
	return add, remove, nil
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
