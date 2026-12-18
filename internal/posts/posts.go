// Package postswrites and lists posts.
package posts

import (
	"log/slog"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/RitochitGhosh/twitter/internal/platfrom/httpx"
	"github.com/RitochitGhosh/twitter/internal/timeline"
	"github.com/RitochitGhosh/twitter/internal/users"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Post struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type Handler struct {
	db *pgxpool.Pool
	tl *timeline.Store
}

func New(db *pgxpool.Pool, tl *timeline.Store) *Handler {
	return &Handler{
		db: db,
		tl: tl,
	}
}

// Create savesa post by the user who is calling
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Body string `json:"body"`
	}
	err := httpx.Decode(w, r, &in)
	// INFO: Why Rune count not len ? (len counts byte, emojee is 4 byte but is only 1 char)
	if n := utf8.RuneCountInString(in.Body); err != nil || n < 1 || n > 280 {
		httpx.Error(w, http.StatusBadRequest, "body must be 1 to 280 characters")
		return
	}

	post := Post{UserID: users.ID(r.Context()), Body: in.Body}
	err = h.db.QueryRow(
		r.Context(),
		`INSERT INTO posts (user_id, body)
     VALUES ($1, $2)
     RETURNING id, created_at`,
		post.UserID,
		post.Body,
	).Scan(&post.ID, &post.CreatedAt)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	// The post is saved. If the fan out fails we log it, and the author still gets a 201.
	if err := h.tl.Push(r.Context(), post.UserID, post.ID); err != nil {
		slog.ErrorContext(r.Context(), "fan-out failed", "post", post.ID, "err", err)
	}

	httpx.JSON(w, http.StatusCreated, post)
}

// List returns one user's posts, newest first, 20 at most.
func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	rows, _ := h.db.Query(r.Context(),
		`SELECT id, user_id,body, created_at
		FROM posts
		WHERE user_id = (
			SELECT id
			FROM users
			WHERE handle = $1
		)
		ORDER BY id DESC
		LIMIT 20`, r.PathValue("handle"))
	// INFO: What is RowToFunc?
	posts, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByPos[Post])

	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{"posts": posts})
}
