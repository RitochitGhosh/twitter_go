package feed

import (
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/RitochitGhosh/twitter/internal/platfrom/httpx"
	"github.com/RitochitGhosh/twitter/internal/timeline"
	"github.com/RitochitGhosh/twitter/internal/users"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Post is one post in a feed, with it's author's handle.
type Post struct {
	ID        int64     `json:"id"`
	Handle    string    `json:"handle"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

// Page is one page in the feed. NextCursor is null on the last page.
type Page struct {
	NextCursor *int64 `json:"next_cursor"`
	Posts      []Post `json:"posts"`

}

type Handler struct {
	db *pgxpool.Pool
	tl *timeline.Store
}

func New(db *pgxpool.Pool, tl *timeline.Store) *Handler {
	return &Handler{db: db, tl: tl}
}

// List returns a page of the caller's home feed, newest first.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit < 1 {
		limit = 20
	}
	limit = min(limit, 100)

	// offset, _ := strconv.Atoi(q.Get("offset"))
	cursor := int64(math.MaxInt64)
	if s := q.Get("cursor"); s != "" {
		id, err := strconv.ParseInt(s, 10, 64)
		if err != nil || id < 1 {
			httpx.Error(w, http.StatusBadRequest, "cursor must be a post id")
			return
		}
		cursor = id
	}

	ids, err := h.tl.Page(r.Context(), users.ID(r.Context()), cursor, limit + 1)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	rows, _ := h.db.Query(r.Context(),
		`SELECT p.id, u.handle, p.body, p.created_at
		FROM posts p
		JOIN users u on u.id = p.user_id
		WHERE p.id = ANY($1)
		ORDER BY p.id DESC`, ids)

	posts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Post])
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	page := Page{Posts: posts}
	if (len(posts) > limit) {
		page.Posts = posts[:limit]
		page.NextCursor = &posts[limit - 1].ID
	}

	httpx.JSON(w, http.StatusOK, page)
}
