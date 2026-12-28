package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *GitHubClient) labelNames(ctx context.Context, path string) ([]string, error) {
	var names []string
	for page := 1; ; page++ {
		var labels []struct{ Name string }
		url := fmt.Sprintf("%s?per_page=100&page=%d", path, page)
		if err := c.rest.DoWithContext(ctx, http.MethodGet, url, nil, &labels); err != nil {
			return nil, err
		}
		for _, label := range labels {
			names = append(names, label.Name)
		}
		if len(labels) < 100 {
			return names, nil
		}
	}
}

// ListLabels loads the complete selection because table rows only include ten labels.
func (c *GitHubClient) ListLabels(ctx context.Context, number int) ([]string, []string, error) {
	repo := c.repository()
	base := fmt.Sprintf("repos/%s/%s", repo.Owner, repo.Name)
	available, err := c.labelNames(ctx, base+"/labels")
	if err != nil {
		return nil, nil, err
	}
	selected, err := c.labelNames(ctx, fmt.Sprintf("%s/issues/%d/labels", base, number))
	return available, selected, err
}

func (c *GitHubClient) SetLabels(ctx context.Context, number int, labels []string) error {
	repo := c.repository()
	path := fmt.Sprintf("repos/%s/%s/issues/%d/labels", repo.Owner, repo.Name, number)
	if labels == nil {
		labels = []string{}
	}
	body, err := json.Marshal(map[string][]string{"labels": labels})
	if err != nil {
		return err
	}
	if err = c.rest.DoWithContext(ctx, http.MethodPut, path, bytes.NewReader(body), nil); err != nil {
		return err
	}
	c.cache.Clear()
	return nil
}
