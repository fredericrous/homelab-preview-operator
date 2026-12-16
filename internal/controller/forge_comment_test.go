package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	logr "github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	kustomizev1 "github.com/fluxcd/kustomize-controller/api/v1"
	sourcev1 "github.com/fluxcd/source-controller/api/v1"
)

func forgeScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	s := runtime.NewScheme()
	if err := corev1.AddToScheme(s); err != nil {
		t.Fatalf("adding corev1 to scheme: %v", err)
	}
	if err := sourcev1.AddToScheme(s); err != nil {
		t.Fatalf("adding sourcev1 to scheme: %v", err)
	}
	if err := kustomizev1.AddToScheme(s); err != nil {
		t.Fatalf("adding kustomizev1 to scheme: %v", err)
	}
	return s
}

// serveUser answers GET .../user with the given login and reports whether the
// request was that route.
func serveUser(w http.ResponseWriter, r *http.Request, login string) bool {
	if !strings.HasSuffix(r.URL.Path, "/user") {
		return false
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(forgeUser{Login: login})
	return true
}

func TestNewCommentClient(t *testing.T) {
	tests := []struct {
		name     string
		cfg      ForgeConfig
		wantType string
		wantErr  string
	}{
		{"empty provider defaults to github", ForgeConfig{}, "*controller.githubClient", ""},
		{"github", ForgeConfig{Provider: ProviderGitHub}, "*controller.githubClient", ""},
		{"gitea with base URL", ForgeConfig{Provider: ProviderGitea, APIBaseURL: "https://git.daddyshome.fr"}, "*controller.giteaClient", ""},
		{"gitea without base URL", ForgeConfig{Provider: ProviderGitea}, "", "requires an API base URL"},
		{"unknown provider", ForgeConfig{Provider: "bitbucket"}, "", "unsupported git provider"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := newCommentClient(tt.cfg, "token")
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected an error containing %q", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("expected error containing %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("newCommentClient: %v", err)
			}
			if got := typeName(c); got != tt.wantType {
				t.Errorf("expected %s, got %s", tt.wantType, got)
			}
		})
	}
}

func typeName(v any) string {
	switch v.(type) {
	case *githubClient:
		return "*controller.githubClient"
	case *giteaClient:
		return "*controller.giteaClient"
	default:
		return "unknown"
	}
}

func TestAPIBaseURLFromCloneURL(t *testing.T) {
	tests := []struct {
		name     string
		cloneURL string
		expected string
		wantErr  bool
	}{
		{"https with .git", "https://git.daddyshome.fr/fredericrous/homelab.git", "https://git.daddyshome.fr", false},
		{"https without .git", "https://git.daddyshome.fr/fredericrous/homelab", "https://git.daddyshome.fr", false},
		{"https with port", "https://git.daddyshome.fr:3000/fredericrous/homelab.git", "https://git.daddyshome.fr:3000", false},
		{"https with credentials", "https://user:pass@git.daddyshome.fr/fredericrous/homelab.git", "https://git.daddyshome.fr", false},
		{"plain http", "http://gitea.internal/owner/repo.git", "http://gitea.internal", false},
		{"ssh scheme drops port", "ssh://git@git.daddyshome.fr:2222/fredericrous/homelab.git", "https://git.daddyshome.fr", false},
		{"scp-like", "git@git.daddyshome.fr:fredericrous/homelab.git", "https://git.daddyshome.fr", false},
		{"github", "https://github.com/fredericrous/homelab.git", "https://github.com", false},
		{"surrounding whitespace", "  https://git.daddyshome.fr/o/r.git\n", "https://git.daddyshome.fr", false},
		{"empty", "", "", true},
		{"no host", "https:///owner/repo.git", "", true},
		{"not a URL", "just-a-string", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := apiBaseURLFromCloneURL(tt.cloneURL)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("apiBaseURLFromCloneURL(%q): %v", tt.cloneURL, err)
			}
			if got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

var testTokenRef = types.NamespacedName{Namespace: "preview-system", Name: "forgejo-git-token"}

func TestGetForgeToken(t *testing.T) {
	tests := []struct {
		name     string
		data     map[string][]byte
		expected string
		wantErr  bool
	}{
		{"password key", map[string][]byte{"password": []byte("gh-token\n")}, "gh-token", false},
		{"token key", map[string][]byte{"token": []byte(" forgejo-token ")}, "forgejo-token", false},
		{"password wins", map[string][]byte{"password": []byte("first"), "token": []byte("second")}, "first", false},
		{"empty password falls back to token", map[string][]byte{"password": []byte(""), "token": []byte("second")}, "second", false},
		{"no usable key", map[string][]byte{"username": []byte("bot")}, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			secret := &corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{Name: "forgejo-git-token", Namespace: "preview-system"},
				Data:       tt.data,
			}
			c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).WithObjects(secret).Build()

			token, err := getForgeToken(context.Background(), c, testTokenRef)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got token %q", token)
				}
				return
			}
			if err != nil {
				t.Fatalf("getForgeToken: %v", err)
			}
			if token != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, token)
			}
		})
	}
}

func TestShouldPostComment(t *testing.T) {
	ref := types.NamespacedName{Namespace: "preview-system", Name: "forgejo-git-token"}
	tests := []struct {
		name        string
		gitRepo     string
		ref         types.NamespacedName
		annotations map[string]string
		want        bool
	}{
		{"owed", "owner/repo", ref, map[string]string{}, true},
		{"no token Secret named: comments off", "owner/repo", types.NamespacedName{}, map[string]string{}, false},
		{"no repo", "", ref, map[string]string{}, false},
		{"already posted", "owner/repo", ref, map[string]string{PRCommentedAnnotation: "true"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &KustomizationReconciler{GitRepo: tt.gitRepo, ForgeTokenSecret: tt.ref}
			if got := r.shouldPostComment(tt.annotations); got != tt.want {
				t.Errorf("shouldPostComment() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetForgeTokenMissingNamedSecretIgnoresPreviewGithubToken(t *testing.T) {
	preview := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "github-token", Namespace: "preview-pr-7"},
		Data:       map[string][]byte{"password": []byte("token-from-preview-ns")},
	}
	c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).WithObjects(preview).Build()

	_, err := getForgeToken(context.Background(), c, testTokenRef)
	if err == nil {
		t.Fatal("expected an error when the named secret is absent")
	}
	if !strings.Contains(err.Error(), "preview-system/forgejo-git-token") {
		t.Errorf("error does not name the secret: %v", err)
	}
	if strings.Contains(err.Error(), "token-from-preview-ns") {
		t.Errorf("error leaks token text: %v", err)
	}
}

func TestPostPRCommentUsesOnlyNamedSecret(t *testing.T) {
	var authorizations []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorizations = append(authorizations, r.Header.Get("Authorization"))
		switch r.Method {
		case http.MethodGet:
			if serveUser(w, r, "operator-bot") {
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode([]forgeComment{})
		case http.MethodPost:
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(`{"id": 2}`))
		}
	}))
	defer server.Close()

	tokenA := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "github-token", Namespace: "preview-pr-7"},
		Data:       map[string][]byte{"password": []byte("token-A")},
	}
	tokenB := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "forgejo-git-token", Namespace: "preview-system"},
		Data:       map[string][]byte{"password": []byte("token-B")},
	}
	c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).WithObjects(tokenA, tokenB).Build()

	forge := ForgeConfig{Provider: ProviderGitea, APIBaseURL: server.URL, Repo: "fredericrous/homelab"}
	if err := PostPRComment(context.Background(), c, testTokenRef, forge, "7", "myapp", "https://pr-7-myapp.daddyshome.fr", logr.Discard()); err != nil {
		t.Fatalf("PostPRComment: %v", err)
	}
	if len(authorizations) == 0 {
		t.Fatal("server received no requests")
	}
	for _, got := range authorizations {
		if got != "token token-B" {
			t.Errorf("Authorization = %q, want token B only", got)
		}
	}
}

// previewKustomization builds a preview Kustomization pointing at a Flux
// GitRepository source.
func previewKustomization(sourceName, sourceNamespace string) *kustomizev1.Kustomization {
	return &kustomizev1.Kustomization{
		ObjectMeta: metav1.ObjectMeta{Name: "myapp", Namespace: "preview-pr-7"},
		Spec: kustomizev1.KustomizationSpec{
			SourceRef: kustomizev1.CrossNamespaceSourceReference{
				Kind:      sourcev1.GitRepositoryKind,
				Name:      sourceName,
				Namespace: sourceNamespace,
			},
		},
	}
}

func TestForgeConfigDefaultsToGitHub(t *testing.T) {
	r := &KustomizationReconciler{GitRepo: "fredericrous/homelab"}

	cfg, err := r.forgeConfig(context.Background(), previewKustomization("flux-system", "flux-system"))
	if err != nil {
		t.Fatalf("forgeConfig: %v", err)
	}
	if cfg.Provider != ProviderGitHub {
		t.Errorf("expected provider %q, got %q", ProviderGitHub, cfg.Provider)
	}
	// GitHub resolves its default base URL in the client, not here.
	if cfg.APIBaseURL != "" {
		t.Errorf("expected no base URL, got %q", cfg.APIBaseURL)
	}
	if cfg.Repo != "fredericrous/homelab" {
		t.Errorf("unexpected repo %q", cfg.Repo)
	}
}

func TestForgeConfigGiteaDerivesBaseURLFromSource(t *testing.T) {
	source := &sourcev1.GitRepository{
		ObjectMeta: metav1.ObjectMeta{Name: "flux-system", Namespace: "flux-system"},
		Spec:       sourcev1.GitRepositorySpec{URL: "https://git.daddyshome.fr/fredericrous/homelab.git"},
	}
	c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).WithObjects(source).Build()
	r := &KustomizationReconciler{Client: c, GitRepo: "fredericrous/homelab", GitProvider: ProviderGitea}

	cfg, err := r.forgeConfig(context.Background(), previewKustomization("flux-system", "flux-system"))
	if err != nil {
		t.Fatalf("forgeConfig: %v", err)
	}
	if cfg.APIBaseURL != "https://git.daddyshome.fr" {
		t.Errorf("expected derived base URL, got %q", cfg.APIBaseURL)
	}
}

func TestForgeConfigGiteaSourceRefDefaultsToKustomizationNamespace(t *testing.T) {
	source := &sourcev1.GitRepository{
		ObjectMeta: metav1.ObjectMeta{Name: "app-src", Namespace: "preview-pr-7"},
		Spec:       sourcev1.GitRepositorySpec{URL: "ssh://git@git.daddyshome.fr:2222/fredericrous/homelab.git"},
	}
	c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).WithObjects(source).Build()
	r := &KustomizationReconciler{Client: c, GitRepo: "fredericrous/homelab", GitProvider: ProviderGitea}

	cfg, err := r.forgeConfig(context.Background(), previewKustomization("app-src", ""))
	if err != nil {
		t.Fatalf("forgeConfig: %v", err)
	}
	if cfg.APIBaseURL != "https://git.daddyshome.fr" {
		t.Errorf("expected derived base URL, got %q", cfg.APIBaseURL)
	}
}

func TestForgeConfigExplicitBaseURLSkipsSourceLookup(t *testing.T) {
	// No GitRepository exists: an explicit base URL must short-circuit the lookup.
	c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).Build()
	r := &KustomizationReconciler{
		Client:        c,
		GitRepo:       "fredericrous/homelab",
		GitProvider:   ProviderGitea,
		GitAPIBaseURL: "https://forge.example.com/api/v1",
	}

	cfg, err := r.forgeConfig(context.Background(), previewKustomization("flux-system", "flux-system"))
	if err != nil {
		t.Fatalf("forgeConfig: %v", err)
	}
	if cfg.APIBaseURL != "https://forge.example.com/api/v1" {
		t.Errorf("expected the configured base URL, got %q", cfg.APIBaseURL)
	}
}

func TestForgeConfigGiteaMissingSource(t *testing.T) {
	c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).Build()
	r := &KustomizationReconciler{Client: c, GitRepo: "fredericrous/homelab", GitProvider: ProviderGitea}

	if _, err := r.forgeConfig(context.Background(), previewKustomization("flux-system", "flux-system")); err == nil {
		t.Fatal("expected an error when the GitRepository is absent")
	}
}

func TestForgeConfigGiteaNonGitSource(t *testing.T) {
	c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).Build()
	r := &KustomizationReconciler{Client: c, GitRepo: "fredericrous/homelab", GitProvider: ProviderGitea}

	ks := previewKustomization("charts", "flux-system")
	ks.Spec.SourceRef.Kind = "OCIRepository"

	if _, err := r.forgeConfig(context.Background(), ks); err == nil {
		t.Fatal("expected an error for a non-GitRepository source")
	}
}

func TestPostPRCommentCreatesOnForgejo(t *testing.T) {
	var createdPath string
	var createdBody map[string]string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			if serveUser(w, r, "operator-bot") {
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode([]forgeComment{{ID: 1, Body: "unrelated"}})
		case http.MethodPost:
			createdPath = r.URL.Path
			json.NewDecoder(r.Body).Decode(&createdBody)
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(`{"id": 2}`))
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	}))
	defer server.Close()

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "forgejo-git-token", Namespace: "preview-system"},
		Data:       map[string][]byte{"token": []byte("forgejo-token")},
	}
	c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).WithObjects(secret).Build()

	forge := ForgeConfig{Provider: ProviderGitea, APIBaseURL: server.URL, Repo: "fredericrous/homelab"}
	err := PostPRComment(context.Background(), c, testTokenRef, forge, "7", "myapp", "https://pr-7-myapp.daddyshome.fr", logr.Discard())
	if err != nil {
		t.Fatalf("PostPRComment: %v", err)
	}

	if createdPath != "/api/v1/repos/fredericrous/homelab/issues/7/comments" {
		t.Errorf("unexpected create path: %s", createdPath)
	}
	if !strings.Contains(createdBody["body"], "https://pr-7-myapp.daddyshome.fr") {
		t.Errorf("comment body missing preview URL: %q", createdBody["body"])
	}
}

func TestPostPRCommentUpdatesExistingOnForgejo(t *testing.T) {
	var updatedPath string
	var updatedBody map[string]string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			if serveUser(w, r, "operator-bot") {
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode([]forgeComment{{ID: 42, Body: commentMarker + "\nstale", User: forgeUser{Login: "operator-bot"}}})
		case http.MethodPatch:
			updatedPath = r.URL.Path
			json.NewDecoder(r.Body).Decode(&updatedBody)
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"id": 42}`))
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	}))
	defer server.Close()

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "forgejo-git-token", Namespace: "preview-system"},
		Data:       map[string][]byte{"password": []byte("forgejo-token")},
	}
	c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).WithObjects(secret).Build()

	forge := ForgeConfig{Provider: ProviderGitea, APIBaseURL: server.URL, Repo: "fredericrous/homelab"}
	err := PostPRComment(context.Background(), c, testTokenRef, forge, "7", "myapp", "https://pr-7-myapp.daddyshome.fr", logr.Discard())
	if err != nil {
		t.Fatalf("PostPRComment: %v", err)
	}

	if updatedPath != "/api/v1/repos/fredericrous/homelab/issues/comments/42" {
		t.Errorf("unexpected update path: %s", updatedPath)
	}
	if !strings.Contains(updatedBody["body"], "https://pr-7-myapp.daddyshome.fr") {
		t.Errorf("updated body missing preview URL: %q", updatedBody["body"])
	}
}

func TestPostPRCommentRejectsUnknownProvider(t *testing.T) {
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "forgejo-git-token", Namespace: "preview-system"},
		Data:       map[string][]byte{"password": []byte("t")},
	}
	c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).WithObjects(secret).Build()

	forge := ForgeConfig{Provider: "svn", Repo: "owner/repo"}
	err := PostPRComment(context.Background(), c, testTokenRef, forge, "7", "myapp", "https://example.test", logr.Discard())
	if err == nil {
		t.Fatal("expected an error for an unsupported provider")
	}
}

type forgeCounters struct {
	user, post, patch int
}

// ownershipServer lists comments, resolves /user to login (or a status) and
// counts the writes.
func ownershipServer(t *testing.T, comments []forgeComment, userStatus int, userBody string, counts *forgeCounters) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/user"):
			counts.user++
			w.WriteHeader(userStatus)
			w.Write([]byte(userBody))
		case r.Method == http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(comments)
		case r.Method == http.MethodPost:
			counts.post++
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(`{"id": 99}`))
		case r.Method == http.MethodPatch:
			counts.patch++
			if !strings.HasSuffix(r.URL.Path, "/comments/42") {
				t.Errorf("PATCH went to %s, want comment 42", r.URL.Path)
			}
			w.Write([]byte(`{"id": 42}`))
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func postWith(t *testing.T, forge ForgeConfig, log logr.Logger) error {
	t.Helper()
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "forgejo-git-token", Namespace: "preview-system"},
		Data:       map[string][]byte{"token": []byte("secret-token")},
	}
	c := fake.NewClientBuilder().WithScheme(forgeScheme(t)).WithObjects(secret).Build()
	return PostPRComment(context.Background(), c, testTokenRef, forge, "7", "myapp", "https://x.example", log)
}

func TestPostPRCommentOwnership(t *testing.T) {
	own := forgeUser{Login: "Operator-Bot"}
	foreign := forgeUser{Login: "mallory"}
	marker := commentMarker + "\nbody"
	tests := []struct {
		name          string
		comments      []forgeComment
		post, patch   int
		skippedLogged bool
	}{
		{"foreign only", []forgeComment{{ID: 41, Body: marker, User: foreign}}, 1, 0, true},
		{"own only", []forgeComment{{ID: 42, Body: marker, User: own}}, 0, 1, false},
		{"foreign first then own", []forgeComment{{ID: 41, Body: marker, User: foreign}, {ID: 42, Body: marker, User: own}}, 0, 1, true},
	}
	for _, provider := range []string{ProviderGitea, ProviderGitHub} {
		for _, tt := range tests {
			t.Run(provider+"/"+tt.name, func(t *testing.T) {
				var counts forgeCounters
				server := ownershipServer(t, tt.comments, http.StatusOK, `{"login":"operator-bot"}`, &counts)
				sink := &captureSink{}
				err := postWith(t, ForgeConfig{Provider: provider, APIBaseURL: server.URL, Repo: "o/r"}, logr.New(sink))
				if err != nil {
					t.Fatalf("PostPRComment: %v", err)
				}
				if counts.post != tt.post || counts.patch != tt.patch {
					t.Errorf("POST/PATCH = %d/%d, want %d/%d", counts.post, counts.patch, tt.post, tt.patch)
				}
				skipLines := sink.matching("Skipping marker comment")
				if tt.skippedLogged {
					if len(skipLines) != 1 || skipLines[0]["pr"] != "7" || skipLines[0]["commentID"] != 41 || skipLines[0]["author"] != "mallory" || skipLines[0]["tokenLogin"] != "operator-bot" {
						t.Errorf("skip log = %v", skipLines)
					}
				} else if len(skipLines) != 0 {
					t.Errorf("unexpected skip log %v", skipLines)
				}
				for _, line := range sink.lines {
					if text := fmt.Sprint(line.msg, line.kv); strings.Contains(text, "secret-token") {
						t.Errorf("log leaks token: %s", text)
					}
				}
			})
		}
	}
}

func TestPostPRCommentFailsClosedWithoutLogin(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		hint   bool
	}{
		{"unauthorized", http.StatusUnauthorized, "token secret-token rejected", true},
		{"forbidden", http.StatusForbidden, "no", true},
		{"server error", http.StatusInternalServerError, "boom", false},
		{"empty login", http.StatusOK, `{"login":""}`, false},
	}
	for _, provider := range []string{ProviderGitea, ProviderGitHub} {
		for _, tt := range tests {
			t.Run(provider+"/"+tt.name, func(t *testing.T) {
				var counts forgeCounters
				comments := []forgeComment{{ID: 42, Body: commentMarker, User: forgeUser{Login: "operator-bot"}}}
				server := ownershipServer(t, comments, tt.status, tt.body, &counts)
				err := postWith(t, ForgeConfig{Provider: provider, APIBaseURL: server.URL, Repo: "o/r"}, logr.Discard())
				if err == nil {
					t.Fatal("expected an error")
				}
				if counts.post != 0 || counts.patch != 0 {
					t.Errorf("writes happened: POST %d PATCH %d", counts.post, counts.patch)
				}
				if !strings.Contains(err.Error(), "resolving token login (GET /user)") {
					t.Errorf("error = %v", err)
				}
				if strings.Contains(err.Error(), "secret-token") || strings.Contains(err.Error(), "boom") {
					t.Errorf("error echoes the body: %v", err)
				}
				if got := strings.Contains(err.Error(), "read:user"); got != tt.hint {
					t.Errorf("read:user hint = %v, want %v: %v", got, tt.hint, err)
				}
				if !strings.Contains(err.Error(), testTokenRef.String()) {
					t.Errorf("error does not name the token Secret: %v", err)
				}
			})
		}
	}
}

func TestTokenNotInErrorWhenBodyEchoesAuthorization(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(r.Header.Get("Authorization")))
	}))
	defer server.Close()

	c := newGiteaClient(server.URL, "tok-abc123")
	_, findErr := c.FindComment(context.Background(), "o/r", "7")
	createErr := c.CreateComment(context.Background(), "o/r", "7", "b")
	updateErr := c.UpdateComment(context.Background(), "o/r", 41, "b")
	for _, err := range []error{findErr, createErr, updateErr} {
		if err == nil {
			t.Fatal("expected an error")
		}
		if strings.Contains(err.Error(), "tok-abc123") {
			t.Errorf("error leaks the token: %v", err)
		}
	}
}

func TestFindCommentResolvesLoginOnce(t *testing.T) {
	var counts forgeCounters
	server := ownershipServer(t, nil, http.StatusOK, `{"login":"operator-bot"}`, &counts)
	for _, c := range []commentClient{newGiteaClient(server.URL, "t"), newGitHubClient(server.URL, "t")} {
		counts.user = 0
		for range 2 {
			if _, err := c.FindComment(context.Background(), "o/r", "7"); err != nil {
				t.Fatal(err)
			}
		}
		if counts.user != 1 {
			t.Errorf("/user hit %d times, want 1", counts.user)
		}
	}
}

func TestLoginFailureIsNotCached(t *testing.T) {
	var counts forgeCounters
	status := http.StatusInternalServerError
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/user") {
			counts.user++
			w.WriteHeader(status)
			w.Write([]byte(`{"login":"operator-bot"}`))
			return
		}
		w.Write([]byte(`[]`))
	}))
	defer server.Close()

	c := newGiteaClient(server.URL, "t")
	if _, err := c.FindComment(context.Background(), "o/r", "7"); err == nil {
		t.Fatal("expected failure")
	}
	status = http.StatusOK
	if _, err := c.FindComment(context.Background(), "o/r", "7"); err != nil {
		t.Fatalf("retry should succeed: %v", err)
	}
	if counts.user != 2 {
		t.Errorf("/user hit %d times, want 2", counts.user)
	}
}

func TestUserRoutePaths(t *testing.T) {
	var gitea, github string
	record := func(dst *string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/user") {
				*dst = r.URL.Path
				w.Write([]byte(`{"login":"operator-bot"}`))
				return
			}
			w.Write([]byte(`[]`))
		}))
	}
	s1, s2 := record(&gitea), record(&github)
	defer s1.Close()
	defer s2.Close()
	if _, err := newGiteaClient(s1.URL, "t").FindComment(context.Background(), "o/r", "7"); err != nil {
		t.Fatal(err)
	}
	if _, err := newGitHubClient(s2.URL, "t").FindComment(context.Background(), "o/r", "7"); err != nil {
		t.Fatal(err)
	}
	if gitea != "/api/v1/user" || github != "/user" {
		t.Errorf("paths = %q, %q", gitea, github)
	}
}

func TestCheckStatusTruncatesBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(strings.Repeat("x", 1000)))
	}))
	defer server.Close()

	err := newGiteaClient(server.URL, "t").CreateComment(context.Background(), "o/r", "7", "b")
	if err == nil {
		t.Fatal("expected an error")
	}
	if n := strings.Count(err.Error(), "x"); n != 200 {
		t.Errorf("echoed %d body bytes, want 200", n)
	}
}

// captureSink records each Info line's message and key/value pairs.
type captureSink struct{ lines []capturedLine }

type capturedLine struct {
	msg string
	kv  map[string]any
}

func (s *captureSink) Init(logr.RuntimeInfo) {}
func (s *captureSink) Enabled(int) bool      { return true }
func (s *captureSink) Error(err error, msg string, kv ...any) {
	s.Info(0, "ERR "+msg, append(kv, "error", err)...)
}
func (s *captureSink) Info(_ int, msg string, kv ...any) {
	pairs := map[string]any{}
	for i := 0; i+1 < len(kv); i += 2 {
		pairs[fmt.Sprint(kv[i])] = kv[i+1]
	}
	s.lines = append(s.lines, capturedLine{msg: msg, kv: pairs})
}
func (s *captureSink) WithValues(...any) logr.LogSink { return s }
func (s *captureSink) WithName(string) logr.LogSink   { return s }

// matching returns the key/value pairs of each line whose message starts with prefix.
func (s *captureSink) matching(prefix string) []map[string]any {
	var out []map[string]any
	for _, l := range s.lines {
		if strings.HasPrefix(l.msg, prefix) {
			out = append(out, l.kv)
		}
	}
	return out
}
