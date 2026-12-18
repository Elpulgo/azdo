package ticket

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Elpulgo/azdo/internal/provider"
)

// fakeProvider serves one work item and records the write calls Import makes.
// The embedded interface panics on any method Import should not call.
type fakeProvider struct {
	provider.Provider
	wi     provider.WorkItem
	update *provider.WorkItemUpdate
	state  string
	added  []string
	remove []string
}

func (f *fakeProvider) GetWorkItem(string, int) (*provider.WorkItem, error) {
	wi := f.wi
	return &wi, nil
}
func (f *fakeProvider) UpdateWorkItem(_ string, _ int, u provider.WorkItemUpdate) error {
	f.update = &u
	return nil
}
func (f *fakeProvider) UpdateWorkItemState(_ string, _ int, s string) error {
	f.state = s
	return nil
}
func (f *fakeProvider) GetWorkItemTypeStates(string, string) ([]provider.WorkItemTypeState, error) {
	return []provider.WorkItemTypeState{{Name: "New"}, {Name: "Active"}, {Name: "Closed"}}, nil
}
func (f *fakeProvider) AddWorkItemTag(_ string, _ int, t string) error {
	f.added = append(f.added, t)
	return nil
}
func (f *fakeProvider) RemoveWorkItemTag(_ string, _ int, t string) error {
	f.remove = append(f.remove, t)
	return nil
}

func azureItem() provider.WorkItem {
	return provider.WorkItem{
		Identity:    provider.Identity{Kind: provider.KindAzure, Scope: "P", ID: "7"},
		Rev:         3,
		Title:       "Title",
		State:       "New",
		Tags:        "a; b",
		Description: "<div>Some <b>bold</b> text</div>",
	}
}

func TestImport_UnchangedExportSendsNothing(t *testing.T) {
	f := &fakeProvider{wi: azureItem()}
	content, err := Export(f.wi)
	if err != nil {
		t.Fatal(err)
	}
	changed, err := Import(f, []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 0 || f.update != nil || f.state != "" || f.added != nil || f.remove != nil {
		t.Errorf("want no changes, got %v (update=%v state=%q added=%v removed=%v)", changed, f.update, f.state, f.added, f.remove)
	}
}

func TestImport_AppliesChanges(t *testing.T) {
	f := &fakeProvider{wi: azureItem()}
	content := "---\nscope: P\nid: 7\nrev: 3\ntitle: New title\nstate: Active\ntags: [b, c]\n---\n## Heading\n\n- item\n"
	changed, err := Import(f, []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"title", "description", "state", "tags"}; !reflect.DeepEqual(changed, want) {
		t.Errorf("changed = %v, want %v", changed, want)
	}
	if f.update == nil || f.update.Rev != 3 || *f.update.Title != "New title" {
		t.Fatalf("update = %+v", f.update)
	}
	if want := "<h2>Heading</h2>\n<ul>\n<li>item</li>\n</ul>\n"; *f.update.Description != want {
		t.Errorf("description = %q, want %q", *f.update.Description, want)
	}
	if f.state != "Active" || !reflect.DeepEqual(f.added, []string{"c"}) || !reflect.DeepEqual(f.remove, []string{"a"}) {
		t.Errorf("state=%q added=%v removed=%v", f.state, f.added, f.remove)
	}
}

func TestImport_KeepsMentionHTML(t *testing.T) {
	f := &fakeProvider{wi: azureItem()}
	content := "---\nscope: P\nid: 7\nrev: 3\ntitle: Title\nstate: New\ntags: [a, b]\n---\n" +
		`Ask <a href="#" data-vss-mention="version:2.0,x">@Jane</a>` + "\n"
	if _, err := Import(f, []byte(content)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(*f.update.Description, `<a href="#" data-vss-mention="version:2.0,x">@Jane</a>`) {
		t.Errorf("mention lost: %q", *f.update.Description)
	}
}

func TestImport_RejectsStaleRev(t *testing.T) {
	f := &fakeProvider{wi: azureItem()}
	content := "---\nscope: P\nid: 7\nrev: 2\ntitle: Changed\nstate: New\ntags: [a, b]\n---\n"
	if _, err := Import(f, []byte(content)); err == nil || !strings.Contains(err.Error(), "changed on the server") {
		t.Fatalf("want stale rev error, got %v", err)
	}
	if f.update != nil {
		t.Error("stale import must not send an update")
	}
}

func TestImport_MarkdownDescriptionStaysMarkdown(t *testing.T) {
	wi := azureItem()
	wi.Description = "old *md*"
	wi.DescriptionMarkdown = true
	f := &fakeProvider{wi: wi}
	content := "---\nscope: P\nid: 7\nrev: 3\ntitle: Title\nstate: New\ntags: [a, b]\n---\nnew *md*\n"
	if _, err := Import(f, []byte(content)); err != nil {
		t.Fatal(err)
	}
	if *f.update.Description != "new *md*" {
		t.Errorf("description = %q, want raw Markdown", *f.update.Description)
	}
}

func TestParse_Errors(t *testing.T) {
	for name, content := range map[string]string{
		"no front matter": "title: x\n",
		"not closed":      "---\nscope: P\nid: 1\ntitle: x\n",
		"no scope":        "---\nid: 1\ntitle: x\n---\n",
		"no id":           "---\nscope: P\ntitle: x\n---\n",
		"empty title":     "---\nscope: P\nid: 1\ntitle: \"\"\n---\n",
	} {
		if _, _, err := parse([]byte(content)); err == nil {
			t.Errorf("%s: want error, got nil", name)
		}
	}
}

func TestScope(t *testing.T) {
	got, err := Scope([]byte("---\nscope: acme/api\nid: 5\ntitle: T\n---\nbody\n"))
	if err != nil || got != "acme/api" {
		t.Errorf("got %q, %v; want %q", got, err, "acme/api")
	}
	if _, err := Scope([]byte("no front matter")); err == nil {
		t.Error("want error without front matter, got nil")
	}
}

// wrote reports whether Import sent any write request.
func (f *fakeProvider) wrote() bool {
	return f.update != nil || f.state != "" || f.added != nil || f.remove != nil
}

// A file with only the identifying keys and a new title must not clear the
// description, the state or the tags.
func TestImport_PartialFileChangesOnlyTitle(t *testing.T) {
	f := &fakeProvider{wi: azureItem()}
	content := "---\nscope: P\nid: 7\nrev: 3\ntitle: New title\n---\n"
	changed, err := Import(f, []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(changed, []string{"title"}) {
		t.Errorf("changed = %v, want [title]", changed)
	}
	if f.update == nil || f.update.Description != nil || f.state != "" || f.added != nil || f.remove != nil {
		t.Errorf("want only a title update, got update=%+v state=%q added=%v removed=%v", f.update, f.state, f.added, f.remove)
	}
}

func TestImport_EmptyTagListRemovesAllTags(t *testing.T) {
	f := &fakeProvider{wi: azureItem()}
	content := "---\nscope: P\nid: 7\nrev: 3\ntitle: Title\ntags: []\n---\n"
	changed, err := Import(f, []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(changed, []string{"tags"}) || !reflect.DeepEqual(f.remove, []string{"a", "b"}) || f.added != nil {
		t.Errorf("changed=%v removed=%v added=%v, want both tags removed", changed, f.remove, f.added)
	}
}

// Invalid input must be rejected before the first write, so the work item is
// never left half-updated.
func TestImport_InvalidInputWritesNothing(t *testing.T) {
	cases := map[string]string{
		"unknown state": "---\nscope: P\nid: 7\nrev: 3\ntitle: New title\nstate: Doing\n---\nnew body\n",
		"invalid tag":   "---\nscope: P\nid: 7\nrev: 3\ntitle: New title\ntags: [\"bad;tag\"]\n---\nnew body\n",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			f := &fakeProvider{wi: azureItem()}
			if _, err := Import(f, []byte(content)); err == nil {
				t.Fatal("want error, got nil")
			}
			if f.wrote() {
				t.Errorf("nothing may be written, got update=%+v state=%q added=%v removed=%v", f.update, f.state, f.added, f.remove)
			}
		})
	}
}

func TestImport_StateIsComparedCaseInsensitively(t *testing.T) {
	f := &fakeProvider{wi: azureItem()}
	content := "---\nscope: P\nid: 7\nrev: 3\ntitle: Title\nstate: active\n---\n"
	if _, err := Import(f, []byte(content)); err != nil {
		t.Fatal(err)
	}
	if f.state != "active" {
		t.Errorf("state = %q, want the value from the file", f.state)
	}
}
