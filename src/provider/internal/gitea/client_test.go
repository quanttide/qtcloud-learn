package gitea_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/quanttide/qtcloud-learn-provider/internal/gitea"
)

func TestNewFromEnvRequiresBaseAndToken(t *testing.T) {
	t.Setenv("GITEA_API_BASE", "")
	t.Setenv("GITEA_TOKEN", "")
	if gitea.NewFromEnv() != nil {
		t.Fatal("expected nil client when Gitea env is missing")
	}
	t.Setenv("GITEA_ORG", "")
	t.Setenv("GITEA_API_BASE", "https://gitea.example.com/")
	t.Setenv("GITEA_TOKEN", "tok")
	c := gitea.NewFromEnv()
	if c == nil || c.Org != "quanttide-class" || c.BaseURL != "https://gitea.example.com" {
		t.Fatalf("client = %+v", c)
	}
}

func TestClientReadOnlyAPI(t *testing.T) {
	var oldPage, oldLimit string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "token test-token" {
			t.Errorf("Authorization = %q", got)
		}
		switch r.URL.Path {
		case "/api/v1/user":
			_, _ = w.Write([]byte(`{"login":"qtcloud-learn-bot","is_admin":false}`))
		case "/api/v1/orgs/quanttide-class/repos":
			oldPage, oldLimit = r.URL.Query().Get("page"), r.URL.Query().Get("limit")
			_, _ = w.Write([]byte(`[{"name":"a","full_name":"quanttide-class/a"},{"name":"b"}]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	t.Setenv("GITEA_API_BASE", srv.URL)
	t.Setenv("GITEA_TOKEN", "test-token")
	t.Setenv("GITEA_ORG", "")

	c := gitea.NewFromEnv()
	user, err := c.CurrentUser(context.Background())
	if err != nil || user.Login != "qtcloud-learn-bot" || user.IsAdmin {
		t.Fatalf("user = %+v, err=%v", user, err)
	}
	repos, err := c.ListOrgRepos(context.Background())
	if err != nil {
		t.Fatalf("list repos: %v", err)
	}
	if len(repos) != 2 || repos[0].Name != "a" || repos[1].Name != "b" {
		t.Fatalf("repos = %+v", repos)
	}
	if oldPage != "1" || oldLimit != "100" {
		t.Fatalf("query page=%q limit=%q", oldPage, oldLimit)
	}
}

func TestClientErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"token is required"}`))
	}))
	defer srv.Close()
	t.Setenv("GITEA_API_BASE", srv.URL)
	t.Setenv("GITEA_TOKEN", "bad")
	c := gitea.NewFromEnv()
	if _, err := c.ListOrgRepos(context.Background()); err == nil {
		t.Fatal("expected error on non-2xx response")
	}
}

func TestClientTreeAndRawFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "token test-token" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		switch r.URL.Path {
		case "/api/v1/repos/quanttide-class/demo/git/trees/main":
			_, _ = w.Write([]byte(`{"tree":[{"path":"index.html","type":"blob"},{"path":"assets","type":"tree"}]}`))
		case "/api/v1/repos/quanttide-class/demo/raw/index.html":
			_, _ = w.Write([]byte("<html>ok</html>"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("GITEA_API_BASE", srv.URL)
	t.Setenv("GITEA_TOKEN", "test-token")
	t.Setenv("GITEA_ORG", "quanttide-class")
	c := gitea.NewFromEnv()
	tree, err := c.ListRepoTree(context.Background(), "quanttide-class", "demo", "")
	if err != nil || len(tree) != 2 || tree[0].Path != "index.html" {
		t.Fatalf("tree = %+v err=%v", tree, err)
	}
	body, err := c.RawFile(context.Background(), "quanttide-class", "demo", "index.html")
	if err != nil || string(body) != "<html>ok</html>" {
		t.Fatalf("raw = %q err=%v", body, err)
	}
	if _, err := c.RawFile(context.Background(), "quanttide-class", "demo", "missing.js"); !errors.Is(err, gitea.ErrNotFound) {
		t.Fatalf("missing raw err = %v, want ErrNotFound", err)
	}
}
