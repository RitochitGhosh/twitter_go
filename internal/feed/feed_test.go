package feed_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/RitochitGhosh/twitter/internal/feed"
	"github.com/RitochitGhosh/twitter/internal/platform/testdb"
	"github.com/RitochitGhosh/twitter/internal/posts"
	"github.com/RitochitGhosh/twitter/internal/users"
)

// client talks to a real server on a real database, for one test
type client struct {
	t   *testing.T
	url string
}

func newClient(t *testing.T) *client {
	db := testdb.New(t)
	u, p, f := users.New(db), posts.New(db), feed.New(db)
	mux := http.NewServeMux()

	mux.HandleFunc("POST /users", u.Create)
	mux.HandleFunc("POST /posts", u.Auth(p.Create))
	mux.HandleFunc("POST /users/{handle}/follow", u.Auth(u.Follow))
	mux.HandleFunc("GET /feed", u.Auth(f.List))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return &client{t: t, url: srv.URL}
}

// call sends one resquest, checks the status, and decodes a JSON answer into out (unless out is nil).
func (c *client) call(method, path, token, body string, want int, out any) {
	c.t.Helper()
	req, err := http.NewRequest(method, c.url + path, strings.NewReader(body))
	if err != nil {
		c.t.Fatalf("request url: %v", err)
	}

	req.Header.Set("Authorization", "Bearer " + token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatalf("client request: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != want {
		c.t.Fatalf("%s %s: status %d, want %d", method, path, res.StatusCode, want)
	}
	if out == nil {
		return
	}
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
}

// signup creates a user and returns their token.
func (c *client) signup(handle string) string {
	c.t.Helper()
	var out struct {
		Token string `json:"token"`
	}
	c.call("POST", "/users", "", fmt.Sprintf(`{"handle": %q}`, handle), http.StatusCreated, &out)
	return out.Token
}

// TestFeedPaging tests the feed and cursor based pagination.
func TestFeedPaging(t *testing.T) {
	c := newClient(t)
	ritoToken, antaraToken, tamoToken := c.signup("rito"), c.signup("antara"), c.signup("tamo")
	c.call("POST", "/users/rito/follow", antaraToken, "", http.StatusNoContent, nil)
	c.call("POST", "/users/tamo/follow", antaraToken, "", http.StatusNoContent, nil)
	for i, token := range []string{ritoToken, tamoToken, ritoToken, tamoToken, antaraToken} {
		c.call("POST", "/posts", token, fmt.Sprintf(`{"body": "Posting post_no: %d"}`, i + 1), http.StatusCreated, nil)
	}

	var got []int64
	path := "/feed?limit=2"
	for {
		var page feed.Page
		c.call("GET", path, antaraToken, "", http.StatusOK, &page)
		for _, p := range page.Posts {
			got = append(got, p.ID)
		}
		if page.NextCursor == nil {
			break
		}
		path = fmt.Sprintf("/feed?limit=2&cursor=%d", *page.NextCursor)
		c.call("POST", "/posts", ritoToken, `{"body": "while you were reading"}`, http.StatusCreated, nil)
	}

	if want := []int64{4, 3, 2, 1}; !slices.Equal(got, want) {
		t.Fatalf("feed ids = %v, want %v", got, want)
	}
}
