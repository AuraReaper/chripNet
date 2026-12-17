// Package users define user sign-up and login.
package users

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/AuraReaper/chirpNet/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var validHandle = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

type Handler struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Handler {
	return &Handler{
		db: db,
	}
}

// Create signs up a user and returns a token with promise
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Handle string `json:"handle"`
	}
	if err := httpx.Decode(w, r, &input); err != nil || !validHandle.MatchString(input.Handle) {
		httpx.Error(w, http.StatusBadRequest, "handle must be 3 to 20 chars and contain only a-z or 0-9 or _")
		return
	}

	b := make([]byte, 32)
	rand.Read(b)
	token := base64.RawURLEncoding.EncodeToString(b)
	hash := sha256.Sum256([]byte(token))

	var id int64
	err := h.db.QueryRow(r.Context(),
		`insert into users (handle, token_hash) values ($1, $2) returning id`,
		input.Handle, hash[:]).Scan(&id)
	// uinque violation err
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		httpx.Error(w, http.StatusConflict, "handle is not available")
		return
	}
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}

	httpx.JSON(w, http.StatusCreated, map[string]any{"id": id, "handle": input.Handle, "token": token})
}

type ctxKey struct{}

// Auth uses the bearer token for authetication
func (h *Handler) Auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			httpx.Error(w, http.StatusUnauthorized, "missing bearer token")
			return
		}

		hash := sha256.Sum256([]byte(token))

		var id int64
		err := h.db.QueryRow(r.Context(),
			`select id from users where token_hash = $1`,
			hash[:],
		).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.Error(w, http.StatusUnauthorized, "invalid token")
			return
		}
		if err != nil {
			httpx.ServerError(w, r, err)
			return
		}

		// setting the id in the request context
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))
	}
}

// ID return the id of the user after auth
func ID(ctx context.Context) int64 {
	id, _ := ctx.Value(ctxKey{}).(int64)
	return id
}
