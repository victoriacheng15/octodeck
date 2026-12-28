package api

import (
	"context"
	"fmt"
	"net/http"

	"github.com/victoriacheng15/octodeck/internal/types"
)

func (c *GitHubClient) GetPullRequestDetail(ctx context.Context, number int) (types.ItemDetail, error) {
	return c.getDetail(ctx, "pulls", number)
}

func (c *GitHubClient) GetIssueDetail(ctx context.Context, number int) (types.ItemDetail, error) {
	item, err := c.getDetail(ctx, "issues", number)
	if err != nil {
		return item, err
	}
	repo := c.repository()
	const query = `query LinkedPullRequests($owner:String!, $name:String!, $number:Int!, $after:String) {
 repository(owner:$owner,name:$name) {
 issue(number:$number) {
 links: closedByPullRequestsReferences(first:100,after:$after) {
 nodes { url }
 pageInfo { hasNextPage endCursor }
 }
 }
 }
 }`
	vars := map[string]any{"owner": repo.Owner, "name": repo.Name, "number": number}
	for {
		var response struct {
			Repository struct {
				Issue struct {
					Links struct {
						Nodes    []struct{ URL string }
						PageInfo types.PageInfo
					}
				}
			}
		}
		if err := c.gql.DoWithContext(ctx, query, vars, &response); err != nil {
			if ctx.Err() != nil {
				return types.ItemDetail{}, ctx.Err()
			}
			item.LinksUnavailable = true
			break
		}
		links := response.Repository.Issue.Links
		for _, pr := range links.Nodes {
			item.PullRequestURLs = append(item.PullRequestURLs, pr.URL)
		}
		if !links.PageInfo.HasNextPage {
			break
		}
		vars["after"] = links.PageInfo.EndCursor
	}
	return item, nil
}

func (c *GitHubClient) getDetail(ctx context.Context, resource string, number int) (types.ItemDetail, error) {
	repo := c.repository()
	path := fmt.Sprintf("repos/%s/%s/%s/%d", repo.Owner, repo.Name, resource, number)
	var response struct {
		Title, Body string
		URL         string `json:"html_url"`
		User        struct{ Login string }
		Labels      []struct{ Name string }
	}
	if err := c.rest.DoWithContext(ctx, http.MethodGet, path, nil, &response); err != nil {
		return types.ItemDetail{}, err
	}
	item := types.ItemDetail{Number: number, Title: response.Title, Author: response.User.Login, Body: response.Body, URL: response.URL}
	if resource == "pulls" && item.URL != "" {
		item.PullRequestURLs = []string{item.URL}
	}
	for _, label := range response.Labels {
		item.Labels = append(item.Labels, label.Name)
	}
	return item, nil
}

func (m *MockClient) GetPullRequestDetail(ctx context.Context, number int) (types.ItemDetail, error) {
	if m.GetPullRequestDetailFn != nil {
		return m.GetPullRequestDetailFn(ctx, number)
	}
	return types.ItemDetail{Number: number}, nil
}

func (m *MockClient) GetIssueDetail(ctx context.Context, number int) (types.ItemDetail, error) {
	if m.GetIssueDetailFn != nil {
		return m.GetIssueDetailFn(ctx, number)
	}
	return types.ItemDetail{Number: number}, nil
}
