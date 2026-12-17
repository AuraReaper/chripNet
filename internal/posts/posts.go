// Package posts writes and lists posts.
package posts

import (
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/AuraReaper/chirpNet/internal/platform/httpx"
	"github.com/AuraReaper/chirpNet/internal/users"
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
}

func New(db *pgxpool.Pool) *Handler {
	return &Handler{
		db: db,
	}
}

// Creates saves a post by the user
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Body string `json:"body"`
	}

	err := httpx.Decode(w, r, &input)
	if n := utf8.RuneCountInString(input.Body); err != nil || n < 1 || n > 280 {
		httpx.Error(w, http.StatusBadRequest, "post must be between 1 and 280 characters")
		return
	}

	post := Post{
		UserID: users.ID(r.Context()),
		Body:   input.Body,
	}

	err = h.db.QueryRow(r.Context(),
		`insert into posts (user_id, body) values ($1, $2) returning id, created_at`,
		post.UserID, post.Body,
	).Scan(&post.ID, &post.CreatedAt)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	httpx.JSON(w, http.StatusCreated, post)
}

// List returns the last 20 posts of a user
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	rows, _ := h.db.Query(r.Context(),
		`
			select id, user_id, body, created_at
			from posts
			where user_id = (select id from users where handle = $1)
			order by id desc
			limit 20
		`,
		r.PathValue("handle"),
	)

	posts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Post])
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	httpx.JSON(w, http.StatusCreated, map[string]any{"posts": posts})
}
