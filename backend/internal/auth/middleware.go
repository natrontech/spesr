package auth

import (
	"context"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/natrontech/spesr/backend/internal/apperror"
	"github.com/natrontech/spesr/backend/internal/httpserver"
)

// Principal is the signed-in user who is calling
type Principal struct {
	UserID string
	Name   string
	Email  string
	// ObjectID is the user's ID in Entra
	ObjectID string
	// Finance lets the user read and export everyone's expenses, manage the expense types, delete customers and connect bexio
	Finance bool
}

type principalKey struct{}

// From returns the caller, whom SignedIn put on the context of every operation behind it
func From(ctx context.Context) Principal {
	return ctx.Value(principalKey{}).(Principal)
}

// SignedIn rejects requests without a valid access token and runs only a few of the same user at once
func (s *Service) SignedIn() huma.Middlewares {
	return huma.Middlewares{func(ctx huma.Context, next func(huma.Context)) {
		scheme, token, _ := strings.Cut(ctx.Header("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") {
			httpserver.WriteError(ctx, apperror.InvalidToken())
			return
		}
		p, err := s.verify(ctx.Context(), token)
		if err != nil {
			httpserver.WriteError(ctx, err)
			return
		}

		// The slot is only free again once the response is written, so a client that stalls keeps blocking its own requests
		release, err := s.limits.acquire(ctx.Context(), p.UserID)
		if err != nil {
			httpserver.WriteError(ctx, err)
			return
		}
		defer release()
		next(huma.WithValue(ctx, principalKey{}, p))
	}}
}

// Finance also rejects everyone without the finance role
func (s *Service) Finance() huma.Middlewares {
	return append(s.SignedIn(), func(ctx huma.Context, next func(huma.Context)) {
		if !From(ctx.Context()).Finance {
			httpserver.WriteError(ctx, apperror.Forbidden("This needs the finance role"))
			return
		}
		next(ctx)
	})
}
