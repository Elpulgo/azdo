package provider

// Provider is the backend-neutral interface that every view depends on.
// It covers the PR, work-item, pipeline, and log surfaces that the views
// call today. Metrics methods are intentionally excluded (Decision 5 —
// they stay on a concrete *azdevops.MultiClient).
//
// Web URLs are exposed as per-entity methods to avoid type-unsafe any
// parameters (Decision 6). Each method accepts the minimum identifying
// information needed to construct the URL for that entity type.
type Provider interface {
	// Kind returns the backend kind (e.g. KindAzure) so callers can
	// branch on origin when needed without type-asserting the concrete type.
	Kind() Kind

	// --- Pull-request surface ---

	// ListPullRequests returns up to top active pull requests across all
	// projects the provider is configured for. opts carries neutral filter
	// intent; zero value reproduces the current default behavior.
	ListPullRequests(top int, opts ListOpts) ([]PullRequest, error)

	// ListMyPullRequests returns up to top pull requests created by the
	// authenticated user. opts carries additional neutral filter intent;
	// zero value reproduces the current default behavior.
	ListMyPullRequests(top int, opts ListOpts) ([]PullRequest, error)

	// ListPullRequestsAsReviewer returns up to top pull requests where the
	// authenticated user is listed as a reviewer. opts carries additional
	// neutral filter intent; zero value reproduces the current default behavior.
	ListPullRequestsAsReviewer(top int, opts ListOpts) ([]PullRequest, error)

	// GetPRThreads returns the comment threads for the given pull request.
	// scope is the project name used to route to the correct sub-client.
	GetPRThreads(scope, repositoryID string, pullRequestID int) ([]Thread, error)

	// GetPRIterations returns all iterations (pushes) for the given pull request.
	// scope is the project name used to route to the correct sub-client.
	GetPRIterations(scope, repositoryID string, pullRequestID int) ([]Iteration, error)

	// GetPRIterationChanges returns the files changed between the given
	// iteration and its base.
	// scope is the project name used to route to the correct sub-client.
	GetPRIterationChanges(scope, repositoryID string, pullRequestID int, iterationID int) ([]IterationChange, error)

	// VotePullRequest submits a reviewer vote on the given pull request.
	// scope is the project name used to route to the correct sub-client.
	// vote should be one of the Vote* constants from the azdevops package
	// (10 approve, 5 approve-with-suggestions, 0 reset, -5 wait, -10 reject).
	// This surface leaks a wire-level convention; it will be sealed in Phase 1.
	VotePullRequest(scope, repositoryID string, pullRequestID int, vote int) error

	// GetFileContent returns the raw file content at the given branch ref.
	// scope is the project name used to route to the correct sub-client.
	GetFileContent(scope, repositoryID string, filePath string, branchName string) (string, error)

	// AddPRCodeComment creates a new inline code comment on the given line.
	// scope is the project name used to route to the correct sub-client.
	AddPRCodeComment(scope, repositoryID string, pullRequestID int, filePath string, line int, content string) (*Thread, error)

	// AddPRComment creates a new general (non-file) comment thread on the PR.
	// scope is the project name used to route to the correct sub-client.
	AddPRComment(scope, repositoryID string, pullRequestID int, content string) (*Thread, error)

	// ReplyToThread posts a reply to an existing comment thread.
	// scope is the project name used to route to the correct sub-client.
	ReplyToThread(scope, repositoryID string, pullRequestID int, threadID int, content string) (*Comment, error)

	// UpdateThreadStatus sets the status of a comment thread (e.g. "fixed").
	// scope is the project name used to route to the correct sub-client.
	UpdateThreadStatus(scope, repositoryID string, pullRequestID int, threadID int, status string) error

	// --- Work-item surface ---

	// ListWorkItems returns up to top work items across all configured projects.
	// opts carries neutral filter intent; zero value reproduces the current
	// default behavior.
	ListWorkItems(top int, opts ListOpts) ([]WorkItem, error)

	// ListMyWorkItems returns up to top work items assigned to the authenticated
	// user. opts carries additional neutral filter intent; zero value reproduces
	// the current default behavior.
	ListMyWorkItems(top int, opts ListOpts) ([]WorkItem, error)

	// GetWorkItem returns a single work item by ID, including its description.
	// scope is the project name used to route to the correct sub-client.
	GetWorkItem(scope string, id int) (*WorkItem, error)

	// UpdateWorkItem changes the title and/or description of a work item.
	// scope is the project name used to route to the correct sub-client.
	UpdateWorkItem(scope string, id int, u WorkItemUpdate) error

	// GetWorkItemTypeStates returns the valid states for the given work item type.
	// scope is the project name used to route to the correct sub-client.
	GetWorkItemTypeStates(scope, workItemType string) ([]WorkItemTypeState, error)

	// UpdateWorkItemState transitions the given work item to the specified state.
	// scope is the project name used to route to the correct sub-client.
	UpdateWorkItemState(scope string, id int, state string) error

	// AddWorkItemTag adds tag to the given work item, keeping its other tags.
	// The backend creates the tag/label if it does not exist yet. tag is
	// expected to be normalized with NormalizeTag first.
	// scope is the project name used to route to the correct sub-client.
	AddWorkItemTag(scope string, id int, tag string) error

	// RemoveWorkItemTag removes tag from the given work item, keeping its
	// other tags. Removing a tag the item does not have is not an error.
	// scope is the project name used to route to the correct sub-client.
	RemoveWorkItemTag(scope string, id int, tag string) error

	// GetWorkItemComments returns the discussion comments for the given work item,
	// ordered newest first.
	// scope is the project name used to route to the correct sub-client.
	GetWorkItemComments(scope string, id int) ([]WorkItemComment, error)

	// AddWorkItemComment posts a new comment on the given work item.
	// scope is the project name used to route to the correct sub-client.
	AddWorkItemComment(scope string, id int, text string) (*WorkItemComment, error)

	// --- Pipeline surface ---

	// ListPipelineRuns returns up to top recent pipeline/build runs.
	// opts carries neutral filter intent; zero value reproduces the current
	// default behavior.
	ListPipelineRuns(top int, opts ListOpts) ([]PipelineRun, error)

	// GetBuildTimeline returns the timeline (stages, jobs, tasks) for the given build.
	// scope is the project name used to route to the correct sub-client.
	GetBuildTimeline(scope string, buildID int) (*Timeline, error)

	// GetBuildLogContent returns the raw log text for the given log within a build.
	// scope is the project name used to route to the correct sub-client.
	GetBuildLogContent(scope string, buildID, logID int) (string, error)

	// --- Web URL helpers (Decision 6) ---
	// Per-entity methods are used instead of a single WebURL(ref any) to keep
	// the interface type-safe. Each method returns an empty string when the
	// URL cannot be constructed (e.g. missing org or project).

	// WorkItemURL returns the browser URL for the given work item ID.
	// scope is the project name used to route to the correct sub-client.
	WorkItemURL(scope string, id int) string

	// PRURL returns the browser URL for the given pull request in the given
	// repository.
	// scope is the project name used to route to the correct sub-client.
	PRURL(scope, repositoryID string, prID int) string

	// PRThreadWebURL returns the browser URL for a specific comment thread in
	// the given pull request. The URL includes ?discussionId=threadID so the
	// browser anchors directly to that thread. Returns "" when the URL cannot
	// be constructed or when threadID is zero.
	// scope is the project name used to route to the correct sub-client.
	PRThreadWebURL(scope, repositoryID string, prID int, threadID int) string

	// PipelineURL returns the browser URL for the given pipeline build.
	// scope is the project name used to route to the correct sub-client.
	PipelineURL(scope string, id int) string

	// --- Multi-project helpers ---

	// IsMultiProject returns true when the provider spans more than one project,
	// which the list views use to decide whether to show a Project column.
	IsMultiProject() bool

	// Scopes returns the API-name scopes this backend spans: Azure project names
	// or GitHub "owner/repo" slugs. The composite uses this list to build its
	// scope→backend routing index. Returns nil when no client is configured.
	Scopes() []string
}
