package api

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestDetailLinks(t *testing.T) {
	client := testRESTClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/graphql"):
			w.Write([]byte(`{"data":{"repository":{"issue":{"links":{"nodes":[{"url":"https://github.com/team/repo/pull/42"}]}}}}}`))
		case strings.HasSuffix(r.URL.Path, "/pulls/42"):
			w.Write([]byte(`{"html_url":"https://github.com/team/repo/pull/42"}`))
		default:
			w.Write([]byte(`{"html_url":"https://github.com/team/repo/issues/1"}`))
		}
	})
	issue, err := client.GetIssueDetail(context.Background(), 1)
	if err != nil || len(issue.PullRequestURLs) != 1 {
		t.Fatalf("%+v %v", issue, err)
	}
	pr, err := client.GetPullRequestDetail(context.Background(), 42)
	if err != nil || len(pr.PullRequestURLs) != 1 || pr.PullRequestURLs[0] != issue.PullRequestURLs[0] {
		t.Fatalf("%+v %v", pr, err)
	}
}
