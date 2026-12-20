package users

import (
	"errors"
	"net/http"

	"github.com/RitochitGhosh/twitter/internal/platfrom/httpx"
	"github.com/jackc/pgx/v5"
)

// target finds the user named in the path, or answers 404
func (h *Handler) target(w http.ResponseWriter, r *http.Request) (int64, bool) {
	var id int64
	err := h.db.QueryRow(r.Context(),
		`SELECT id
		FROM users
		WHERE handle = $1`, r.PathValue("handle")).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "no such user")
		return 0, false
	}

	if err != nil {
		httpx.ServerError(w, r, err)
		return 0, false
	}

	return id, true
}

// Follow makes the caller follow the user in the path. Doing it twice is fine.
func (h *Handler) Follow(w http.ResponseWriter, r *http.Request) {
	followee, ok := h.target(w, r)
	if !ok {
		return
	}
	if followee == ID(r.Context()) {
		httpx.Error(w, http.StatusBadRequest, "you can't follow yourself")
		return
	}

	_, err := h.db.Exec(r.Context(),
		`WITH added AS (
			INSERT INTO follows (follower_id, followee_id) VALUES($1, $2)
			ON CONFLICT DO NOTHING
			RETURNING followee_id
		)
		UPDATE users SET followers_count = followers_count + 1
		WHERE id IN (SELECT followee_id FROM added)
		`, ID(r.Context()), followee)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	// Author followed a new person. So we must invalidate existing timeline of the author to include the new followee's post(s) if any.
	if err := h.tl.Drop(r.Context(), ID(r.Context())); err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Unfollow(w http.ResponseWriter, r *http.Request) {
	followee, ok := h.target(w, r)
	if !ok {
		return
	}

	_, err := h.db.Exec(r.Context(),
		`WITH removed AS (
			DELETE FROM follows
			WHERE follower_id = $1 and followee_id = $2
			RETURNING followee_id
		)
		UPDATE user SET followers_count = followers_count - 1
		WHERE id IN (SELECT followee_id FROM removed)
		`, ID(r.Context()), followee)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	// Author unfollowed a person. So we must invalidate existing timeline of the author to exclude the post(s) of the former followee if any.
	if err := h.tl.Drop(r.Context(), ID(r.Context())); err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
