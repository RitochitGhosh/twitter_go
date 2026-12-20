package feed_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/RitochitGhosh/twitter/internal/feed"
	"github.com/RitochitGhosh/twitter/internal/platfrom/testdb"
	"github.com/RitochitGhosh/twitter/internal/posts"
	"github.com/RitochitGhosh/twitter/internal/timeline"
	"github.com/RitochitGhosh/twitter/internal/users"
	"github.com/redis/go-redis/v9"
)

// client talks to a real server on a real database, for one test
type client struct {
	t   *testing.T
	url string
	rdb *redis.Client
}

func newClient(t *testing.T) *client {
	db, rdb := testdb.New(t), testdb.Redis(t)
	tl := timeline.New(db, rdb, 2)
	u, p, f := users.New(db, tl), posts.New(db, tl), feed.New(db, tl)
	mux := http.NewServeMux()

	mux.HandleFunc("POST /users", u.Create)
	mux.HandleFunc("POST /posts", u.Auth(p.Create))
	mux.HandleFunc("POST /users/{handle}/follow", u.Auth(u.Follow))
	mux.HandleFunc("GET /feed", u.Auth(f.List))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return &client{t: t, url: srv.URL, rdb: rdb}
}

// call sends one resquest, checks the status, and decodes a JSON answer into out (unless out is nil).
func (c *client) call(method, path, token, body string, want int, out any) {
	c.t.Helper()
	req, err := http.NewRequest(method, c.url+path, strings.NewReader(body))
	if err != nil {
		c.t.Fatalf("request url: %v", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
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
		c.call("POST", "/posts", token, fmt.Sprintf(`{"body": "Posting post_no: %d"}`, i+1), http.StatusCreated, nil)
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

func TestTimeline(t *testing.T) {
	c := newClient(t)
	ctx := context.Background()
	ritoToken, tamoToken := c.signup("rito"), c.signup("tamo")
	c.call("POST", "/users/rito/follow", tamoToken, "", http.StatusNoContent, nil)
	post := func(token string) {
		c.call("POST", "/posts", token, `{"body": "hello"}`, http.StatusCreated, nil)
	}
	post(ritoToken)
	post(ritoToken)

	// Tamo has never read his feed, so those two posts must not start a timeline for him.
	if n := c.rdb.Exists(ctx, "timeline:2").Val(); n != 0 {
		t.Fatalf("a post started a timeline for a reader who has none.")
	}

	// His first read builds it, with both posts.
	var tamoPage feed.Page
	c.call("GET", "/feed", tamoToken, "", http.StatusOK, &tamoPage)
	if len(tamoPage.Posts) != 2 {
		t.Fatalf("first read: %d, posts, want 2", len(tamoPage.Posts))
	}

	// From now on, a new post reaches it. The zero is the marker.
	post(ritoToken)
	got := c.rdb.ZRange(ctx, "timeline:2", 0, -1).Val()
	if want := []string{"0", "1", "2", "3"}; !slices.Equal(got, want) {
		t.Fatalf("cached timeline = %v, want %v", got, want)
	}

	// Reads come from Redis. To prove it, we plant one of Tamo's own posts.
	post(tamoToken)
	c.rdb.ZAdd(ctx, "timeline:2", redis.Z{Score: 4, Member: 4})
	c.call("GET", "/feed?limit=1", tamoToken, "", http.StatusOK, &tamoPage)
	if len(tamoPage.Posts) != 1 || tamoPage.Posts[0].ID != 4 {
		t.Fatalf("page = %+v, want post 4: the read didn't come from Redis", tamoPage.Posts)
	}
}

func TestBigAccount(t *testing.T) {
	c := newClient(t) // in these tests, two followers make an account big
	ctx := context.Background()

	ritoToken, doomToken, tamoToken, samayToken := c.signup("rito"), c.signup("doom"), c.signup("tamo"), c.signup("samay")

	c.call("POST", "/users/rito/follow", doomToken, "", http.StatusNoContent, nil)
	c.call("POST", "/users/rito/follow", tamoToken, "", http.StatusNoContent, nil)

	c.call("POST", "/users/samay/follow", doomToken, "", http.StatusNoContent, nil)
	c.call("POST", "/users/samay/follow", doomToken, "", http.StatusNoContent, nil)

	// Doom reads once, so he has a timeline for posts to land in.
	c.call("GET", "/feed", doomToken, "", http.StatusOK, nil)
	for _, token := range []string{
		samayToken,
		ritoToken,
		samayToken,
		ritoToken,
	} {
		c.call("POST", "/posts", token, `{"body": "hello"}`, http.StatusCreated, nil)
	}

	// Samay is small, so his posts were pushed to doom's timeline. Rito is big, so his were not.
	got := c.rdb.ZRange(ctx, "timeline:2", 0, -1).Val()
	if want := []string{"0", "1", "3"}; !slices.Equal(got, want) {
		t.Fatalf("doom's timeline = %v, want = %v", got, want)
	}

	// And still, rito's newest post is on top if doom's feed.
	var page feed.Page
	c.call("GET", "/feed?limit=1", doomToken, "", http.StatusOK, &page)
	if len(page.Posts) != 1 || page.Posts[0].ID != 4 {
		t.Fatalf("page = %+v, want post 4, pulled from a big account", page.Posts)
	}

}
