// Package ticket converts work items to Markdown files with YAML front
// matter, for editing outside azdo.
package ticket

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Elpulgo/azdo/internal/provider"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/strikethrough"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/table"
	"golang.org/x/net/html"
	"gopkg.in/yaml.v3"
)

// frontMatter is the YAML header of an exported work item. Rev is the
// concurrency token for Azure DevOps, UpdatedAt the one for GitHub. Tags is a
// pointer so that import can tell a missing key (leave tags alone) from
// `tags: []` (remove all tags).
type frontMatter struct {
	Scope     string    `yaml:"scope"`
	ID        int       `yaml:"id"`
	Rev       int       `yaml:"rev,omitempty"`
	UpdatedAt string    `yaml:"updated_at,omitempty"`
	Title     string    `yaml:"title"`
	State     string    `yaml:"state"`
	Tags      *[]string `yaml:"tags,flow"`
}

// Export renders wi as Markdown with YAML front matter. An HTML description
// is converted to Markdown; Azure DevOps mentions stay inline HTML because
// Markdown has no equivalent.
func Export(wi provider.WorkItem) (string, error) {
	id, err := strconv.Atoi(wi.Identity.ID)
	if err != nil {
		return "", fmt.Errorf("work item id %q is not a number", wi.Identity.ID)
	}
	tags := splitTags(wi.Tags)
	fm := frontMatter{
		Scope: wi.Identity.Scope,
		ID:    id,
		Rev:   wi.Rev,
		Title: wi.Title,
		State: wi.State,
		Tags:  &tags,
	}
	if wi.Identity.Kind == provider.KindGitHub {
		fm.UpdatedAt = wi.ChangedDate.UTC().Format(time.RFC3339)
	}
	header, err := yaml.Marshal(fm)
	if err != nil {
		return "", err
	}

	desc, err := descriptionMarkdown(wi)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString("---\n")
	sb.Write(header)
	sb.WriteString("---\n")
	if desc != "" {
		sb.WriteString(desc + "\n")
	}
	return sb.String(), nil
}

// descriptionMarkdown returns the description (Repro Steps for bugs that use
// it) as trimmed Markdown.
func descriptionMarkdown(wi provider.WorkItem) (string, error) {
	desc := wi.EffectiveDescription()
	if !wi.DescriptionMarkdown {
		var err error
		if desc, err = htmlToMarkdown(desc); err != nil {
			return "", fmt.Errorf("convert description: %w", err)
		}
	}
	return strings.TrimSpace(desc), nil
}

// splitTags splits the "; "-separated tag string both backends use.
func splitTags(s string) []string {
	tags := []string{}
	for _, t := range strings.Split(s, ";") {
		if t = strings.TrimSpace(t); t != "" {
			tags = append(tags, t)
		}
	}
	return tags
}

var conv = newConverter()

func newConverter() *converter.Converter {
	c := converter.NewConverter(converter.WithPlugins(
		base.NewBasePlugin(),
		commonmark.NewCommonmarkPlugin(commonmark.WithListEndComment(false)),
		table.NewTablePlugin(),
		strikethrough.NewStrikethroughPlugin(),
	))
	c.Register.RendererFor("a", converter.TagTypeInline, func(ctx converter.Context, w converter.Writer, n *html.Node) converter.RenderStatus {
		for _, a := range n.Attr {
			if a.Key == "data-vss-mention" {
				return base.RenderAsHTML(ctx, w, n)
			}
		}
		return converter.RenderTryNext
	}, converter.PriorityEarly)
	return c
}

func htmlToMarkdown(s string) (string, error) {
	if strings.TrimSpace(s) == "" {
		return "", nil
	}
	return conv.ConvertString(s)
}
