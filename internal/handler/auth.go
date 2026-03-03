package handler

import (
	"encoding/json"
	"net/http"

	"github.com/helix-acme-corp-demo/authtokens"
	"github.com/helix-acme-corp-demo/envelope"
	"github.com/helix-acme-corp-demo/logpipe"

	"github.com/helix-acme-corp-demo/user-service/internal/domain"
	"github.com/helix-acme-corp-demo/user-service/internal/store"
)

// Auth handles authentication-related HTTP requests.
type Auth struct {
	store     *store.Store
	issuer    authtokens.Issuer
	validator authtokens.Validator
	logger    logpipe.Logger
}

// NewAuth creates an Auth handler.
func NewAuth(store *store.Store, issuer authtokens.Issuer, validator authtokens.Validator, logger logpipe.Logger) *Auth {
	return &Auth{
		store:     store,
		issuer:    issuer,
		validator: validator,
		logger:    logger,
	}
}

// Login returns an HTTP handler for user authentication.
// It validates credentials and issues a JWT on success.
// Note: password comparison is plain text for demo purposes only.
func (a *Auth) Login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req domain.LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			envelope.Write(w, envelope.BadRequest("invalid_body", "invalid request body"))
			return
		}

		user, ok := a.store.FindByEmail(req.Email)
		if !ok || user.Password != req.Password {
			a.logger.Warn("login failed", logpipe.String("email", req.Email))
			envelope.Write(w, envelope.Unauthorized("invalid credentials"))
			return
		}

		token, err := a.issuer.Issue(authtokens.Claims{
			Subject: user.ID,
			Extra: map[string]string{
				"role":  user.Role,
				"email": user.Email,
			},
		})
		if err != nil {
			a.logger.Error("failed to issue token", logpipe.Err(err))
			envelope.Write(w, envelope.InternalError("failed to issue token"))
			return
		}

		a.logger.Info("user logged in", logpipe.String("user_id", user.ID))
		envelope.Write(w, envelope.OK(domain.LoginResponse{
			Token: token.Raw,
			User:  *user,
		}))
	}
}
