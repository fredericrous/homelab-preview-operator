// Package forgecomment posts the preview-URL comment on a pull request, on
// GitHub or Gitea/Forgejo.
package forgecomment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	// ProviderGitHub selects the GitHub REST API (api.github.com).
	ProviderGitHub = "github"
	// ProviderGitea selects the Gitea REST API. Forgejo is a Gitea fork and
	// serves the same /api/v1 surface, so self-hosted Forgejo uses this too.
	ProviderGitea = "gitea"
)

const (
	commentMarker = "<!-- preview-operator-comment -->"

	// githubAPIBaseURL is the default API root for ProviderGitHub.
	githubAPIBaseURL = "https://api.github.com"
	// giteaAPIPath is the path prefix every Gitea/Forgejo API route sits under.
	giteaAPIPath = "/api/v1"

	// forgeRequestTimeout bounds a single call to the forge API so a hung
	// endpoint cannot stall a reconcile.
	forgeRequestTimeout = 30 * time.Second

	// maxErrorBodyBytes caps how much of a response body an error echoes.
	maxErrorBodyBytes = 200
	// maxUserBodyBytes bounds the GET /user response the decoder reads.
	maxUserBodyBytes = 1 << 20
)

// Config identifies the forge hosting the pull request to comment on.
type Config struct {
	// Provider is ProviderGitHub or ProviderGitea. Empty means ProviderGitHub.
	Provider string
	// APIBaseURL is the API root. Empty defaults to https://api.github.com for
	// GitHub; for Gitea/Forgejo it must be supplied (the caller derives it from
	// the Flux GitRepository URL when it is not configured explicitly).
	APIBaseURL string
	// Repo is the "owner/repo" slug the PR lives in.
	Repo string
}

// forgeComment represents an issue/PR comment. GitHub and Gitea/Forgejo return
// the same JSON shape for the fields the operator cares about.
type forgeComment struct {
	ID   int       `json:"id"`
	Body string    `json:"body"`
	User forgeUser `json:"user"`
}

// forgeUser is the author of a comment, or the token's own account.
type forgeUser struct {
	Login string `json:"login"`
}

// commentClient posts the preview-URL comment on a pull request.
type commentClient interface {
	// FindComment returns the marker comment authored by the token's own login,
	// or nil when there is none. It fails when that login cannot be resolved.
	FindComment(ctx context.Context, repo, prNumber string) (*forgeComment, error)
	CreateComment(ctx context.Context, repo, prNumber, body string) error
	UpdateComment(ctx context.Context, repo string, commentID int, body string) error
}

// newCommentClient builds the client for the configured provider.
func newCommentClient(cfg Config, token string) (commentClient, error) {
	switch cfg.Provider {
	case "", ProviderGitHub:
		return newGitHubClient(cfg.APIBaseURL, token), nil
	case ProviderGitea:
		if cfg.APIBaseURL == "" {
			return nil, fmt.Errorf("git provider %q requires an API base URL", ProviderGitea)
		}
		return newGiteaClient(cfg.APIBaseURL, token), nil
	default:
		return nil, fmt.Errorf("unsupported git provider %q (want %q or %q)", cfg.Provider, ProviderGitHub, ProviderGitea)
	}
}

// Post posts or updates the preview-URL comment on the PR, using the
// forge token held by the operator-chosen Secret tokenRef.
func Post(ctx context.Context, k8sClient client.Reader, tokenRef types.NamespacedName, forge Config, prNumber, appName, previewURL string, log logr.Logger) error {
	token, err := getForgeToken(ctx, k8sClient, tokenRef)
	if err != nil {
		return fmt.Errorf("getting forge token: %w", err)
	}

	forgeClient, err := newCommentClient(forge, token)
	if err != nil {
		return err
	}

	body := buildCommentBody(appName, prNumber, previewURL)
	ctx = logr.NewContext(ctx, log)

	existing, err := forgeClient.FindComment(ctx, forge.Repo, prNumber)
	if err != nil {
		return fmt.Errorf("finding existing comment (token Secret %s): %w", tokenRef, err)
	}

	if existing != nil {
		log.Info("Updating existing PR comment", "pr", prNumber, "commentID", existing.ID)
		return forgeClient.UpdateComment(ctx, forge.Repo, existing.ID, body)
	}

	log.Info("Creating new PR comment", "pr", prNumber)
	return forgeClient.CreateComment(ctx, forge.Repo, prNumber, body)
}

// getForgeToken reads the forge API token from the Secret tokenRef, under the
// "password" key and then the "token" key. Errors name the Secret, never the
// token.
func getForgeToken(ctx context.Context, k8sClient client.Reader, tokenRef types.NamespacedName) (string, error) {
	var secret corev1.Secret
	if err := k8sClient.Get(ctx, tokenRef, &secret); err != nil {
		return "", fmt.Errorf("reading forge token secret %s: %w", tokenRef, err)
	}

	for _, dataKey := range []string{"password", "token"} {
		if token := strings.TrimSpace(string(secret.Data[dataKey])); token != "" {
			return token, nil
		}
	}

	return "", fmt.Errorf("forge token secret %s has no non-empty 'password' or 'token' key", tokenRef)
}

// buildCommentBody constructs the markdown comment body with a preview URL.
func buildCommentBody(appName, prNumber, previewURL string) string {
	return fmt.Sprintf(`%s
## :rocket: Preview Environment Ready

**App:** `+"`%s`"+`
**PR:** #%s

:link: **Preview URL:** [%s](%s)

---
*Posted by homelab-preview-operator*`,
		commentMarker, appName, prNumber, previewURL, previewURL)
}

// APIBaseURLFromCloneURL derives a forge's web origin from a git clone URL, so
// a self-hosted Gitea/Forgejo needs no explicit API base URL: the Flux
// GitRepository already points at the host.
// HTTP(S), SSH and the scp-like git@host:owner/repo.git clone URLs are
// accepted. An http clone URL keeps its scheme; every other form becomes an
// https:// origin. The result has no path.
func APIBaseURLFromCloneURL(cloneURL string) (string, error) {
	trimmed := strings.TrimSpace(cloneURL)
	if trimmed == "" {
		return "", fmt.Errorf("empty git clone URL")
	}

	// scp-like syntax (git@host:owner/repo.git) is not a parseable URL.
	if !strings.Contains(trimmed, "://") {
		host, _, found := strings.Cut(trimmed, ":")
		if !found {
			return "", fmt.Errorf("cannot derive API base URL from %q", cloneURL)
		}
		if _, after, ok := strings.Cut(host, "@"); ok {
			host = after
		}
		if host == "" {
			return "", fmt.Errorf("cannot derive API base URL from %q", cloneURL)
		}
		return "https://" + host, nil
	}

	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("parsing git clone URL %q: %w", cloneURL, err)
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("git clone URL %q has no host", cloneURL)
	}

	// url.URL.Host is already free of any embedded credentials.
	if parsed.Scheme == "http" || parsed.Scheme == "https" {
		return parsed.Scheme + "://" + parsed.Host, nil
	}

	// ssh:// and git:// clone URLs: the API is served over https on the
	// standard port, so the SSH port is dropped.
	return "https://" + parsed.Hostname(), nil
}

// restCommentClient implements commentClient against the issue-comment REST
// API that GitHub and Gitea/Forgejo both expose — same routes, same status
// codes. Only the API root, the Accept header and the name used in error
// messages differ between the two.
type restCommentClient struct {
	baseURL  string
	token    string
	accept   string
	provider string
	client   *http.Client

	// ownLogin is the token's account login, resolved lazily by tokenLogin and
	// set only on success. It is not synchronised: a client is built per
	// Post call and is not safe for concurrent use.
	ownLogin string
}

// tokenLogin resolves the login the forge token authenticates as, once per
// client. A failure is never cached.
func (c *restCommentClient) tokenLogin(requestContext context.Context) (string, error) {
	if c.ownLogin != "" {
		return c.ownLogin, nil
	}

	req, err := c.newRequest(requestContext, http.MethodGet, c.baseURL+"/user", "")
	if err != nil {
		return "", fmt.Errorf("resolving token login (GET /user): %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("resolving token login (GET /user): %w", err)
	}
	defer func() { _ = resp.Body.Close() }() // read-only response; a close failure loses no data

	if resp.StatusCode != http.StatusOK {
		msg := fmt.Sprintf("resolving token login (GET /user): %s API returned %d", c.provider, resp.StatusCode)
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			msg += "; the token needs the read:user scope"
		}
		return "", errors.New(msg)
	}

	var user forgeUser
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxUserBodyBytes)).Decode(&user); err != nil {
		return "", fmt.Errorf("resolving token login (GET /user): decoding response: %w", err)
	}
	if user.Login == "" {
		return "", fmt.Errorf("resolving token login (GET /user): %s API returned an empty login", c.provider)
	}

	c.ownLogin = user.Login
	return c.ownLogin, nil
}

// FindComment lists the PR's comments and returns the marker comment authored
// by the token's own login. Marker comments by other logins are skipped, so a
// foreign comment is never edited.
func (c *restCommentClient) FindComment(ctx context.Context, repo, prNumber string) (*forgeComment, error) {
	ownLogin, err := c.tokenLogin(ctx)
	if err != nil {
		return nil, err
	}

	req, err := c.newRequest(ctx, http.MethodGet, c.commentsURL(repo, prNumber), "")
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("listing comments: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if err := c.checkStatus(resp, http.StatusOK); err != nil {
		return nil, err
	}

	var comments []forgeComment
	if err := json.NewDecoder(resp.Body).Decode(&comments); err != nil {
		return nil, fmt.Errorf("decoding comments: %w", err)
	}

	for i := range comments {
		if !strings.Contains(comments[i].Body, commentMarker) {
			continue
		}
		if strings.EqualFold(comments[i].User.Login, ownLogin) {
			return &comments[i], nil
		}
		logr.FromContextOrDiscard(ctx).Info("Skipping marker comment authored by another login",
			"pr", prNumber, "commentID", comments[i].ID, "author", comments[i].User.Login, "tokenLogin", ownLogin)
	}
	return nil, nil
}

// CreateComment posts a new comment on the PR.
func (c *restCommentClient) CreateComment(ctx context.Context, repo, prNumber, body string) error {
	payload, err := json.Marshal(map[string]string{"body": body})
	if err != nil {
		return err
	}

	req, err := c.newRequest(ctx, http.MethodPost, c.commentsURL(repo, prNumber), string(payload))
	if err != nil {
		return err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("creating comment: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	return c.checkStatus(resp, http.StatusCreated)
}

// UpdateComment rewrites an existing comment in place.
func (c *restCommentClient) UpdateComment(ctx context.Context, repo string, commentID int, body string) error {
	payload, err := json.Marshal(map[string]string{"body": body})
	if err != nil {
		return err
	}

	req, err := c.newRequest(ctx, http.MethodPatch, c.commentURL(repo, commentID), string(payload))
	if err != nil {
		return err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("updating comment: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	return c.checkStatus(resp, http.StatusOK)
}

// commentsURL is the collection route: list and create.
func (c *restCommentClient) commentsURL(repo, prNumber string) string {
	return fmt.Sprintf("%s/repos/%s/issues/%s/comments", c.baseURL, repo, prNumber)
}

// commentURL is the single-comment route: update.
func (c *restCommentClient) commentURL(repo string, commentID int) string {
	return fmt.Sprintf("%s/repos/%s/issues/comments/%d", c.baseURL, repo, commentID)
}

func (c *restCommentClient) newRequest(ctx context.Context, method, url, body string) (*http.Request, error) {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "token "+c.token)
	req.Header.Set("Accept", c.accept)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

func (c *restCommentClient) checkStatus(resp *http.Response, want int) error {
	if resp.StatusCode == want {
		return nil
	}
	// An auth failure's body may echo the credential, so it is left out.
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("%s API returned %d", c.provider, resp.StatusCode)
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes)) // best effort: the status already says what failed
	return fmt.Errorf("%s API returned %d: %s", c.provider, resp.StatusCode, strings.ToValidUTF8(string(body), ""))
}
