package ticket

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Elpulgo/azdo/internal/provider"
	"gopkg.in/yaml.v3"
)

func TestExport_Azure(t *testing.T) {
	wi := provider.WorkItem{
		Identity: provider.Identity{Kind: provider.KindAzure, Scope: "My Project", ID: "1234"},
		Rev:      7,
		Title:    "Add uptime check: client portal",
		State:    "Active",
		Tags:     "observability; monitoring",
		Description: `<div><b>Bold</b> text, <a href="#" data-vss-mention="version:2.0,abc">@Jane Doe</a></div>` +
			`<ul><li>one</li><li>two</li></ul>`,
	}
	got, err := Export(wi)
	if err != nil {
		t.Fatal(err)
	}
	want := `---
scope: My Project
id: 1234
rev: 7
title: 'Add uptime check: client portal'
state: Active
tags: [observability, monitoring]
---
**Bold** text, <a data-vss-mention="version:2.0,abc" href="#">@Jane Doe</a>

- one
- two
`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestExport_AzureBugUsesReproSteps(t *testing.T) {
	wi := provider.WorkItem{
		Identity:     provider.Identity{Kind: provider.KindAzure, Scope: "P", ID: "1"},
		WorkItemType: "Bug",
		Description:  "<p>unused</p>",
		ReproSteps:   "<p>steps</p>",
	}
	got, err := Export(wi)
	if err != nil {
		t.Fatal(err)
	}
	want := "---\nscope: P\nid: 1\ntitle: \"\"\nstate: \"\"\ntags: []\n---\nsteps\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestExport_GitHubKeepsMarkdown(t *testing.T) {
	wi := provider.WorkItem{
		Identity:            provider.Identity{Kind: provider.KindGitHub, Scope: "acme/api", ID: "5"},
		ChangedDate:         time.Date(2026, 12, 10, 15, 35, 52, 0, time.UTC),
		Title:               "T",
		State:               "open",
		Description:         "Some *markdown* <b>kept</b>",
		DescriptionMarkdown: true,
	}
	got, err := Export(wi)
	if err != nil {
		t.Fatal(err)
	}
	want := "---\nscope: acme/api\nid: 5\nupdated_at: \"2026-12-10T15:35:52Z\"\ntitle: T\nstate: open\ntags: []\n---\nSome *markdown* <b>kept</b>\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestExport_AzureMarkdownFieldIsNotConverted(t *testing.T) {
	wi := provider.WorkItem{
		Identity:            provider.Identity{Kind: provider.KindAzure, Scope: "P", ID: "1"},
		Description:         "already *Markdown* with a_b",
		DescriptionMarkdown: true,
	}
	got, err := Export(wi)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(got, "---\nalready *Markdown* with a_b\n") {
		t.Errorf("Markdown description was changed:\n%s", got)
	}
}

func TestExport_EmptyDescriptionHasNoBody(t *testing.T) {
	wi := provider.WorkItem{
		Identity:    provider.Identity{Kind: provider.KindAzure, Scope: "P", ID: "1"},
		Description: "  ",
	}
	got, err := Export(wi)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(got, "tags: []\n---\n") {
		t.Errorf("want file to end after the front matter, got:\n%s", got)
	}
}

func TestHTMLToMarkdown(t *testing.T) {
	cases := map[string]struct{ html, want string }{
		"table": {
			"<table><tr><th>Env</th><th>Days</th></tr><tr><td>dev</td><td>30</td></tr></table>",
			"| Env | Days |\n|-----|------|\n| dev | 30   |",
		},
		"adjacent lists get no end-of-list comment": {
			"<ul><li>a</li></ul><ul><li>b</li></ul>",
			"- a\n\n- b",
		},
		"code block": {
			"<pre><code>echo hi</code></pre>",
			"```\necho hi\n```",
		},
		"plain link becomes Markdown": {
			`<a href="https://example.com">site</a>`,
			"[site](https://example.com)",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := htmlToMarkdown(tc.html)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

// The front matter must stay valid YAML whatever the title contains.
func TestExport_FrontMatterRoundTripsThroughYAML(t *testing.T) {
	titles := []string{
		"a: b", "#hash", `"quoted"`, "- dash", "yes", "123", "[brackets]",
		"it's", "trailing space ", "Ümlaut – dash", "{curly}", "multi\nline",
	}
	for _, title := range titles {
		wi := provider.WorkItem{
			Identity: provider.Identity{Kind: provider.KindAzure, Scope: "P: x", ID: "9"},
			Rev:      2,
			Title:    title,
			State:    "To Do",
			Tags:     "a b; c:d",
		}
		got, err := Export(wi)
		if err != nil {
			t.Fatal(err)
		}
		parts := strings.SplitN(got, "---\n", 3)
		var fm frontMatter
		if err := yaml.Unmarshal([]byte(parts[1]), &fm); err != nil {
			t.Fatalf("title %q: invalid YAML: %v\n%s", title, err, got)
		}
		want := frontMatter{Scope: "P: x", ID: 9, Rev: 2, Title: title, State: "To Do", Tags: &[]string{"a b", "c:d"}}
		if !reflect.DeepEqual(fm, want) {
			t.Errorf("title %q: got %+v, want %+v", title, fm, want)
		}
	}
}

func TestExport_NonNumericIDFails(t *testing.T) {
	wi := provider.WorkItem{Identity: provider.Identity{Kind: provider.KindAzure, Scope: "P", ID: "abc"}}
	if _, err := Export(wi); err == nil {
		t.Error("want error for non-numeric ID, got nil")
	}
}

func TestSplitTags(t *testing.T) {
	cases := map[string][]string{
		"":             {},
		"a":            {"a"},
		"a; b":         {"a", "b"},
		" a ;b; ;c ; ": {"a", "b", "c"},
		"two words; x": {"two words", "x"},
	}
	for in, want := range cases {
		if got := splitTags(in); !reflect.DeepEqual(got, want) {
			t.Errorf("splitTags(%q) = %q, want %q", in, got, want)
		}
	}
}
