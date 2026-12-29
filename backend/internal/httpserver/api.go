// Package httpserver holds the Huma API setup and the helpers every module uses to register routes and write errors
package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"reflect"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/natrontech/spesr/backend/internal/apperror"
	"github.com/natrontech/spesr/backend/internal/common"
)

func init() {
	// Every error leaves the API in the apperror shape, whether it came from a handler, validation, or Huma itself
	huma.NewError = toAppError
	// Handlers always answer with a list, even an empty one, so the generated types need no null
	huma.DefaultArrayNullable = false
	// Huma would otherwise check only "date" and then decode "DATE" over it, which gets any value past the validation
	huma.ValidateStrictCasing = true
}

// NewAPI creates the Huma API mounted on the given mux
func NewAPI(mux *http.ServeMux) huma.API {
	cfg := huma.DefaultConfig("Spesr API", common.Version)
	cfg.OpenAPIPath = "/api/openapi"
	cfg.DocsPath = ""
	cfg.SchemasPath = ""
	// Drop the $schema link Huma adds to every response body, so generated TS types stay clean
	cfg.CreateHooks = nil
	cfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"bearer": {Type: "http", Scheme: "bearer", BearerFormat: "JWT", Description: "An Entra ID v2 access token of a signed-in user for Spesr's app registration"},
	}
	api := humago.New(mux, cfg)

	// Errors marshal as apperror.Body, so the spec documents that shape instead of the opaque error type
	api.OpenAPI().Components.Schemas.RegisterTypeAlias(reflect.TypeFor[apperror.Error](), reflect.TypeFor[apperror.Body]())
	return api
}

// Register adds an operation with middlewares, keeping module route tables compact
func Register[I, O any](api huma.API, op huma.Operation, mws huma.Middlewares, handler func(context.Context, *I) (*O, error)) {
	op.Middlewares = mws
	huma.Register(api, op, func(ctx context.Context, input *I) (*O, error) {
		out, err := handler(ctx, input)
		if err != nil {
			return nil, clientError(ctx, err)
		}
		return out, nil
	})
}

// WriteError writes an application error from a Huma middleware
func WriteError(ctx huma.Context, err error) {
	appErr := clientError(ctx.Context(), err)
	ctx.SetHeader("Content-Type", "application/json")
	ctx.SetStatus(appErr.GetStatus())
	_ = json.NewEncoder(ctx.BodyWriter()).Encode(appErr)
}

// clientError turns err into the application error sent to the client
// Server-side causes never reach the response, so this is where they get logged
func clientError(ctx context.Context, err error) *apperror.Error {
	appErr, ok := errors.AsType[*apperror.Error](err)
	if !ok {
		appErr = apperror.Internal(err)
	}
	if appErr.GetStatus() >= 500 {
		slog.ErrorContext(ctx, "Request failed", slog.Any("error", err))
	}
	return appErr
}

func toAppError(status int, msg string, errs ...error) huma.StatusError {
	// Validation problems from Huma's request parsing become structured field errors
	fields := make([]apperror.FieldError, 0, len(errs))
	for _, err := range errs {
		if detail, ok := errors.AsType[*huma.ErrorDetail](err); ok {
			fields = append(fields, apperror.FieldError{Field: detail.Location, Message: detail.Message})
		}
	}

	switch {
	case status >= 500:
		slog.Error("Unhandled API error", slog.String("message", msg), slog.Any("errors", errs))
		return apperror.Internal(errors.Join(errs...))
	case len(fields) > 0:
		return apperror.Validation(fields...)
	case status == http.StatusUnprocessableEntity || status == http.StatusBadRequest:
		return apperror.InvalidRequestBody(errors.Join(errs...))
	default:
		return apperror.New(apperror.CodeInvalidRequestBody, status, msg)
	}
}
