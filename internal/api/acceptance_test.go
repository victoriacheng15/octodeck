package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/victoriacheng15/octodeck/internal/types"
)

func testRESTClient(t *testing.T, handler http.HandlerFunc) *GitHubClient {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	client, err := NewGitHubClient(types.RepoContext{Owner: "org", Name: "project"}, GitHubClientOptions{Host: server.Listener.Addr().String(), AuthToken: "test", Transport: server.Client().Transport})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestCancelActiveWorkflowRead(t *testing.T) {
	started := make(chan struct{})
	stopped := make(chan struct{})
	client := testRESTClient(t, func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
			close(stopped)
		case <-time.After(5 * time.Second):
			t.Error("request stayed open")
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := client.ListWorkflowRuns(ctx, "", 30); done <- err }()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("request did not start")
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel returned %v", err)
	}
	select {
	case <-stopped:
	case <-time.After(3 * time.Second):
		t.Fatal("server missed cancellation")
	}
}

func TestWorkflowPagesAndLabels(t *testing.T) {
	client := testRESTClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/actions/runs"):
			if r.URL.Query().Get("page") != "2" || r.URL.Query().Get("head_sha") != "abc" {
				t.Error(r.URL)
			}
			w.Write([]byte(`{"total_count":61,"workflow_runs":[{"id":77}]}`))
		case strings.HasSuffix(r.URL.Path, "/runs/77/jobs"):
			if r.URL.Query().Get("page") != "2" {
				t.Error(r.URL)
			}
			w.Write([]byte(`{"total_count":31,"jobs":[{"id":123}]}`))
		case strings.HasSuffix(r.URL.Path, "/issues/7/labels"):
			if r.Method == http.MethodPut {
				var body struct{ Labels []string }
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Labels == nil || len(body.Labels) != 0 {
					t.Errorf("clear labels: %+v %v", body, err)
				}
			}
			w.Write([]byte("[]"))
		case strings.HasSuffix(r.URL.Path, "/project/labels"):
			w.Write([]byte(`[{"name":"custom"}]`))
		default:
			t.Error(r.URL)
			http.NotFound(w, r)
		}
	})
	ctx := context.Background()
	runs, total, err := client.RunsPage(ctx, "abc", 30, 2)
	if err != nil || total != 61 || len(runs) != 1 || runs[0].ID != 77 {
		t.Fatalf("runs %v %v %v", runs, total, err)
	}
	jobs, total, err := client.JobsPage(ctx, 77, 2)
	if err != nil || total != 31 || len(jobs) != 1 || jobs[0].ID != 123 {
		t.Fatalf("jobs %v %v %v", jobs, total, err)
	}
	labels, current, err := client.ListLabels(ctx, 7)
	if err != nil || len(labels) != 1 || labels[0] != "custom" || len(current) != 0 {
		t.Fatalf("labels %v %v %v", labels, current, err)
	}
	if err = client.SetLabels(ctx, 7, nil); err != nil {
		t.Fatal(err)
	}
}

func TestRepositoryPickerLimitAndCache(t *testing.T) {
	var requests atomic.Int32
	client := testRESTClient(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if !strings.HasSuffix(r.URL.Path, "/user/repos") || r.URL.Query().Get("per_page") != "20" || r.URL.Query().Get("sort") != "updated" || r.URL.Query().Get("direction") != "desc" {
			t.Error(r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "2" {
			w.Write([]byte("[]"))
			return
		}
		w.Header().Set("Link", `<https://example.com/user/repos?page=2>; rel="next"`)
		const row = `{"owner":{"login":"team"},"name":"one"}`
		w.Write([]byte("[" + strings.Repeat(row+",", 20) + row + "]"))
	})
	repos, err := client.ListRepositories(context.Background(), 1)
	if err != nil || !repos.More || len(repos.Repos) != 20 || repos.Repos[19].String() != "team/one" {
		t.Fatalf("got %d repos, error %v", len(repos.Repos), err)
	}
	cached, err := client.ListRepositories(context.Background(), 1)
	if err != nil || len(cached.Repos) != 20 || requests.Load() != 1 {
		t.Fatal("expected cached repository list")
	}
	last, err := client.ListRepositories(context.Background(), 2)
	if err != nil || last.More || len(last.Repos) != 0 || requests.Load() != 2 {
		t.Fatal("expected distinct last page")
	}
}

func TestIssueLabelFilterQuery(t *testing.T) {
	var requests atomic.Int32
	client := testRESTClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query     string
			Variables struct{ Labels []string }
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if !strings.Contains(body.Query, "labels: $labels") {
			t.Error("missing issue label filter")
		}
		if requests.Add(1) == 2 && strings.Join(body.Variables.Labels, ",") != "draft" {
			t.Errorf("labels %v", body.Variables.Labels)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":{"repository":{"issues":{"nodes":[]}}}}`))
	})
	for _, label := range []string{"", "draft", "draft", ""} {
		if _, _, err := client.ListIssuesByLabel(context.Background(), "", 30, label); err != nil {
			t.Fatal(err)
		}
	}
	if requests.Load() != 2 {
		t.Fatal("expected separate cache entries for draft and unfiltered issues")
	}
}
