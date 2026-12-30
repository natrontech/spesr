// Package auth checks the Entra ID access tokens people call the API with and keeps their accounts
package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"

	"github.com/natrontech/spesr/backend/internal/apperror"
	"github.com/natrontech/spesr/backend/internal/auth/authdb"
	"github.com/natrontech/spesr/backend/internal/config"
	"github.com/natrontech/spesr/backend/internal/database"
)

// The app role and the delegated scope Spesr's app registration exposes
const (
	roleFinance = "Spesr.Finance"
	scopeUser   = "access_as_user"
)

// Service verifies access tokens and keeps the users they name
type Service struct {
	cfg     *config.Config
	queries *authdb.Queries
	limits  limits

	// The provider is cached after the first successful discovery, which is safe because it is immutable configuration
	mu       sync.Mutex
	provider *oidc.Provider
}

func New(cfg *config.Config, db *sql.DB) *Service {
	return &Service{cfg: cfg, queries: authdb.New(db)}
}

// accessTokenClaims are the claims of an Entra v2 access token Spesr reads
type accessTokenClaims struct {
	Version  string `json:"ver"`
	TenantID string `json:"tid"`
	ObjectID string `json:"oid"`
	// Scope is only set in tokens of a signed-in user, and never in ID tokens or tokens an app got for itself
	Scope             string   `json:"scp"`
	Roles             []string `json:"roles"`
	Name              string   `json:"name"`
	PreferredUsername string   `json:"preferred_username"`
}

// verify resolves the access token of a signed-in user
func (s *Service) verify(ctx context.Context, raw string) (Principal, error) {
	provider, err := s.discover(ctx)
	if err != nil {
		return Principal{}, err
	}

	// In v2 tokens the audience is always the client ID, never the App ID URI
	token, err := provider.Verifier(&oidc.Config{ClientID: s.cfg.EntraClientID}).Verify(ctx, raw)
	if err != nil {
		slog.DebugContext(ctx, "Rejected an access token", slog.Any("error", err))
		return Principal{}, apperror.InvalidToken()
	}

	// ID tokens carry the same issuer and audience, so only the scope tells that this is an access token
	var claims accessTokenClaims
	err = token.Claims(&claims)
	if err != nil || claims.Version != "2.0" || claims.TenantID != s.cfg.EntraTenantID || claims.ObjectID == "" || !slices.Contains(strings.Fields(claims.Scope), scopeUser) {
		return Principal{}, apperror.InvalidToken()
	}

	user, err := s.ensureUser(ctx, claims)
	if err != nil {
		return Principal{}, err
	}
	return Principal{UserID: user.ID, Name: user.Name, Email: user.Email, ObjectID: user.EntraObjectID, Finance: slices.Contains(claims.Roles, roleFinance)}, nil
}

// discover fetches the tenant's metadata lazily, so the app starts even when Entra is briefly unreachable
func (s *Service) discover(ctx context.Context) (*oidc.Provider, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.provider == nil {
		discoverCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		provider, err := oidc.NewProvider(discoverCtx, s.cfg.EntraAuthority)
		if err != nil {
			return nil, apperror.Unavailable(err, "Entra ID is unreachable")
		}
		s.provider = provider
	}
	return s.provider, nil
}

// ensureUser returns the account the token names, which follows the name and email address in Entra
func (s *Service) ensureUser(ctx context.Context, claims accessTokenClaims) (authdb.User, error) {
	name := claims.Name
	if name == "" {
		name = claims.PreferredUsername
	}

	// Most requests change nothing about the user, so they only read
	user, err := s.queries.GetUserByObjectID(ctx, claims.ObjectID)
	if err == nil && user.Name == name && user.Email == claims.PreferredUsername {
		return user, nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return authdb.User{}, fmt.Errorf("failed to load user: %w", err)
	}

	user, err = s.queries.UpsertUser(ctx, authdb.UpsertUserParams{ID: database.NewID(), EntraObjectID: claims.ObjectID, Email: claims.PreferredUsername, Name: name})
	if err != nil {
		return authdb.User{}, fmt.Errorf("failed to save user: %w", err)
	}
	return user, nil
}
