package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/helix-acme-corp-demo/cachex"
	"github.com/helix-acme-corp-demo/envelope"
	"github.com/helix-acme-corp-demo/logpipe"

	"github.com/helix-acme-corp-demo/user-service/internal/domain"
	"github.com/helix-acme-corp-demo/user-service/internal/store"
)

// UserHandler handles user CRUD HTTP requests.
type UserHandler struct {
	store  *store.Store
	cache  cachex.Cache
	logger logpipe.Logger
}

// NewUser creates a UserHandler.
func NewUser(store *store.Store, cache cachex.Cache, logger logpipe.Logger) *UserHandler {
	return &UserHandler{
		store:  store,
		cache:  cache,
		logger: logger,
	}
}

// Create returns an HTTP handler that creates a new user.
func (h *UserHandler) Create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req domain.CreateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			envelope.Write(w, envelope.BadRequest("invalid_body", "invalid request body"))
			return
		}

		if req.Email == "" || req.Name == "" {
			envelope.Write(w, envelope.BadRequest("validation_error", "email and name are required"))
			return
		}

		now := time.Now()
		user := &domain.User{
			ID:        logpipe.GenerateID(),
			Email:     req.Email,
			Name:      req.Name,
			Role:      "user",
			Password:  req.Password,
			CreatedAt: now,
			UpdatedAt: now,
		}

		h.store.Save(user)
		h.logger.Info("user created", logpipe.String("user_id", user.ID), logpipe.String("email", user.Email))
		envelope.Write(w, envelope.Created(user))
	}
}

// Get returns an HTTP handler that retrieves a user by ID.
// Results are cached for 5 minutes.
func (h *UserHandler) Get() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		ctx := context.Background()

		// Check cache first
		if data, err := h.cache.Get(ctx, "user:"+id); err == nil {
			var user domain.User
			if err := json.Unmarshal(data, &user); err == nil {
				h.logger.Info("cache hit", logpipe.String("user_id", id))
				envelope.Write(w, envelope.OK(user))
				return
			}
		}

		user, ok := h.store.Find(id)
		if !ok {
			envelope.Write(w, envelope.NotFound("user not found"))
			return
		}

		// Cache the result
		if data, err := json.Marshal(user); err == nil {
			h.cache.Set(ctx, "user:"+id, data, 5*time.Minute)
		}

		envelope.Write(w, envelope.OK(user))
	}
}

// List returns an HTTP handler that retrieves all users.
func (h *UserHandler) List() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		users := h.store.All()
		envelope.Write(w, envelope.OK(users))
	}
}

// Delete returns an HTTP handler that removes a user by ID.
func (h *UserHandler) Delete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		ctx := context.Background()

		h.store.Delete(id)
		h.cache.Delete(ctx, "user:"+id)

		h.logger.Info("user deleted", logpipe.String("user_id", id))
		envelope.Write(w, envelope.OK(map[string]string{"deleted": id}))
	}
}
