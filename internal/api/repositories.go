package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/victoriacheng15/octodeck/internal/types"
)

const RepositoryPageSize = 20

type RepositoryPage struct {
	Repos []types.RepoContext
	More  bool
}

func (c *GitHubClient) ListRepositories(ctx context.Context, page int) (RepositoryPage, error) {
	path := fmt.Sprintf("user/repos?sort=updated&direction=desc&per_page=%d&page=%d", RepositoryPageSize, page)
	if cached, ok := c.cache.Get(path); ok {
		return cached.(RepositoryPage), nil
	}
	resp, err := c.rest.RequestWithContext(ctx, http.MethodGet, path, nil)
	if err != nil {
		return RepositoryPage{}, fmt.Errorf("list repositories: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return RepositoryPage{}, fmt.Errorf("list repositories: %s", resp.Status)
	}
	var rows []struct {
		Name  string
		Owner struct{ Login string }
	}
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return RepositoryPage{}, err
	}
	result := RepositoryPage{More: strings.Contains(resp.Header.Get("Link"), `rel="next"`)}
	host := c.repository().Host
	for _, row := range rows[:min(len(rows), RepositoryPageSize)] {
		result.Repos = append(result.Repos, types.RepoContext{Host: host, Owner: row.Owner.Login, Name: row.Name})
	}
	c.cache.Set(path, result, 0)
	return result, nil
}

// CheckRepository verifies read access without changing the active client.
func (c *GitHubClient) CheckRepository(ctx context.Context, repo types.RepoContext) error {
	const query = `query CheckRepository($owner: String!, $name: String!) {
 repository(owner: $owner, name: $name) { id }
 }`
	vars := map[string]interface{}{"owner": repo.Owner, "name": repo.Name}
	var result struct{ Repository struct{ ID string } }
	if err := c.gql.DoWithContext(ctx, query, vars, &result); err != nil {
		return err
	}
	if result.Repository.ID == "" {
		return fmt.Errorf("repository unavailable")
	}
	return nil
}
