package types

import "context"

// NavigateMsg requests the root router to transition to another view.
type NavigateMsg struct {
	Target ViewState
}

// PRsLoadedMsg carries fetched pull requests and pagination state.
type PRsLoadedMsg struct {
	Ctx      context.Context
	Cursor   string
	PRs      []PullRequest
	PageInfo PageInfo
	Err      error
}

// IssuesLoadedMsg carries fetched issues and pagination state.
type IssuesLoadedMsg struct {
	Ctx      context.Context
	Cursor   string
	Issues   []Issue
	PageInfo PageInfo
	Err      error
}

// WorkflowsLoadedMsg carries workflow runs, optionally filtered by commit SHA.
type WorkflowsLoadedMsg struct {
	Ctx        context.Context
	Page       int
	TotalCount int
	Runs       []WorkflowRun
	CommitSHA  string
	Err        error
}

// FilterWorkflowsMsg requests navigating to Workflows filtered by commit SHA.
type FilterWorkflowsMsg struct {
	CommitSHA string
	PRNumber  int
}

// OpenJobLogsMsg requests the root router to open the logs viewer for a specific job.
type OpenJobLogsMsg struct {
	JobID   int64
	JobName string
}

// JobsLoadedMsg carries the jobs belonging to a workflow run.
type JobsLoadedMsg struct {
	Ctx        context.Context
	Page       int
	TotalCount int
	RunID      int64
	Jobs       []Job
	Err        error
}

// LogsLoadedMsg delivers plain-text job logs for display in the viewport.
type LogsLoadedMsg struct {
	Ctx context.Context

	JobID   int64
	Content string
	Err     error
}

// RateLimitUpdatedMsg delivers updated GitHub API quota metrics to the UI.
type RateLimitUpdatedMsg struct {
	RateLimit RateLimit
}

// ViewerResolvedMsg delivers the authenticated viewer context after hydration.
type ViewerResolvedMsg struct {
	Viewer Viewer
	Err    error
}

// RepoSwitchedMsg delivers a newly targeted repository context after in-TUI switching.
type RepoSwitchedMsg struct {
	Repo RepoContext
}

// ActionMsg represents a user command dispatched from the command bar.
type ActionMsg struct {
	Action string
	Arg    string
}

// MutationResultMsg communicates the outcome of a triage mutation (assign, close, approve, rerun).
type MutationResultMsg struct {
	Repo      RepoContext
	Operation string
	Success   bool
	Message   string
	Err       error
}

// ErrMsg represents an application-wide error message.
type ErrMsg struct {
	Err error
}

func (e ErrMsg) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return ""
}

type LabelsLoadedMsg struct {
	Ctx context.Context

	Available, Selected []string
	Err                 error
}
