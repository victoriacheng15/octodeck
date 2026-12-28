package types

// ItemDetail contains the fields shared by issue and pull request details.
type ItemDetail struct {
	Number           int
	Title            string
	Author           string
	Labels           []string
	Body             string
	URL              string
	PullRequestURLs  []string
	LinksUnavailable bool
}
