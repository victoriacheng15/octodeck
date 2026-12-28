package api

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/victoriacheng15/octodeck/internal/types"
)

type workflowRunsRESTResponse struct {
	Total        int `json:"total_count"`
	WorkflowRuns []struct {
		ID         int64  `json:"id"`
		Name       string `json:"name"`
		HeadBranch string `json:"head_branch"`
		HeadSHA    string `json:"head_sha"`
		Status     string `json:"status"`
		Conclusion string `json:"conclusion"`
		Event      string `json:"event"`
		CreatedAt  string `json:"created_at"`
		Actor      struct {
			Login string `json:"login"`
		} `json:"actor"`
	} `json:"workflow_runs"`
}

type workflowJobsRESTResponse struct {
	Total int `json:"total_count"`
	Jobs  []struct {
		ID         int64  `json:"id"`
		Name       string `json:"name"`
		Status     string `json:"status"`
		Conclusion string `json:"conclusion"`
		StartedAt  string `json:"started_at"`
		Steps      []struct {
			Name       string `json:"name"`
			Status     string `json:"status"`
			Conclusion string `json:"conclusion"`
			Number     int    `json:"number"`
		} `json:"steps"`
	} `json:"jobs"`
}

// ListWorkflowRuns queries workflow runs, optionally filtered by commit SHA.
func (c *GitHubClient) ListWorkflowRuns(ctx context.Context, commitSHA string, limit int) ([]types.WorkflowRun, error) {
	result, _, err := c.RunsPage(ctx, commitSHA, limit, 1)
	return result, err
}

func (c *GitHubClient) RunsPage(ctx context.Context, commitSHA string, limit, page int) ([]types.WorkflowRun, bool, error) {
	select {
	case <-ctx.Done():
		return nil, false, ctx.Err()
	default:
	}

	if limit <= 0 {
		limit = 25
	}

	repo := c.repository()
	path := fmt.Sprintf("repos/%s/%s/actions/runs?per_page=%d&page=%d", repo.Owner, repo.Name, limit, page)
	if commitSHA != "" {
		path += fmt.Sprintf("&head_sha=%s", commitSHA)
	}

	type runPage struct {
		runs []types.WorkflowRun
		more bool
	}
	if cached, ok := c.cache.Get(path); ok {
		result := cached.(runPage)
		return result.runs, result.more, nil
	}
	var resp workflowRunsRESTResponse
	if err := c.rest.DoWithContext(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, false, fmt.Errorf("failed to list workflow runs: %w", err)
	}

	var runs []types.WorkflowRun
	for _, r := range resp.WorkflowRuns {
		runs = append(runs, types.WorkflowRun{
			ID:         r.ID,
			Name:       r.Name,
			HeadBranch: r.HeadBranch,
			HeadSha:    r.HeadSHA,
			Status:     r.Status,
			Conclusion: r.Conclusion,
			Event:      r.Event,
		})
	}

	more := page*limit < resp.Total
	c.cache.Set(path, runPage{runs, more}, 0)
	return runs, more, nil
}

// ListWorkflowJobs queries individual jobs for a workflow run.
func (c *GitHubClient) ListWorkflowJobs(ctx context.Context, runID int64) ([]types.Job, error) {
	result, _, err := c.JobsPage(ctx, runID, 1)
	return result, err
}

func (c *GitHubClient) JobsPage(ctx context.Context, runID int64, page int) ([]types.Job, bool, error) {
	select {
	case <-ctx.Done():
		return nil, false, ctx.Err()
	default:
	}

	repo := c.repository()
	path := fmt.Sprintf("repos/%s/%s/actions/runs/%d/jobs?per_page=30&page=%d", repo.Owner, repo.Name, runID, page)
	var resp workflowJobsRESTResponse
	if err := c.rest.DoWithContext(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, false, fmt.Errorf("failed to list workflow jobs: %w", err)
	}

	limit := 30
	var jobs []types.Job
	for _, j := range resp.Jobs {
		var steps []types.JobStep
		for _, s := range j.Steps {
			steps = append(steps, types.JobStep{
				Number:     s.Number,
				Name:       s.Name,
				Status:     s.Status,
				Conclusion: s.Conclusion,
			})
		}
		jobs = append(jobs, types.Job{
			ID:         j.ID,
			Name:       j.Name,
			Status:     j.Status,
			Conclusion: j.Conclusion,
			Steps:      steps,
		})
	}

	return jobs, page*limit < resp.Total, nil
}

// GetJobLogs fetches plain-text logs for a job, capped at maxBytes.
func (c *GitHubClient) GetJobLogs(ctx context.Context, jobID int64, maxBytes int64) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
	}

	if maxBytes <= 0 {
		maxBytes = 2 * 1024 * 1024 // 2MB default cap
	}

	repo := c.repository()
	path := fmt.Sprintf("repos/%s/%s/actions/jobs/%d/logs", repo.Owner, repo.Name, jobID)
	httpResp, err := c.rest.RequestWithContext(ctx, http.MethodGet, path, nil)
	if err != nil {
		return "", fmt.Errorf("failed to request job logs: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code fetching logs: %d", httpResp.StatusCode)
	}

	return readLogTail(httpResp.Body, maxBytes)
}

// readLogTail fills a circular buffer, keeping only the newest bytes.
func readLogTail(reader io.Reader, limit int64) (string, error) {
	buf := make([]byte, min(limit, 2*1024*1024))
	full := false
	for {
		n, err := io.ReadFull(reader, buf)
		switch err {
		case nil:
			full = true
		case io.EOF, io.ErrUnexpectedEOF:
			if full {
				return string(buf[n:]) + string(buf[:n]), nil
			}
			return string(buf[:n]), nil
		default:
			return "", fmt.Errorf("failed to read logs: %w", err)
		}
	}
}

// RerunFailedJobs triggers a re-run of failed jobs in a workflow run via REST.
func (c *GitHubClient) RerunFailedJobs(ctx context.Context, runID int64) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	repo := c.repository()
	path := fmt.Sprintf("repos/%s/%s/actions/runs/%d/rerun-failed-jobs", repo.Owner, repo.Name, runID)
	if err := c.rest.DoWithContext(ctx, http.MethodPost, path, nil, nil); err != nil {
		return fmt.Errorf("failed to rerun failed jobs: %w", err)
	}
	c.cache.Clear()
	return nil
}

// CancelWorkflowRun cancels an active workflow run via REST.
func (c *GitHubClient) CancelWorkflowRun(ctx context.Context, runID int64) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	repo := c.repository()
	path := fmt.Sprintf("repos/%s/%s/actions/runs/%d/cancel", repo.Owner, repo.Name, runID)
	if err := c.rest.DoWithContext(ctx, http.MethodPost, path, nil, nil); err != nil {
		return fmt.Errorf("failed to cancel workflow run: %w", err)
	}
	c.cache.Clear()
	return nil
}
