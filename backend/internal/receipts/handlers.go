package receipts

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/natrontech/spesr/backend/internal/auth"
	"github.com/natrontech/spesr/backend/internal/httpserver"
)

// maxFileSize is the largest file people can upload
const maxFileSize = 20 << 20

func (s *Service) RegisterRoutes(api huma.API, authn *auth.Service) {
	httpserver.Register(api, huma.Operation{
		OperationID: "create-receipt", Method: http.MethodPost, Path: "/api/receipts",
		MaxBodyBytes: maxFileSize,
		// Huma's default of five seconds is too short for a slow mobile connection
		BodyReadTimeout: 2 * time.Minute,
	}, authn.Metered(), s.handleCreate)
	httpserver.Register(api, huma.Operation{OperationID: "get-receipt-file", Method: http.MethodGet, Path: "/api/receipts/{id}/file"}, authn.SignedIn(), s.handleFile)
}

func (s *Service) handleCreate(ctx context.Context, in *struct {
	Filename string `query:"filename" required:"true" minLength:"1" maxLength:"255"`
	RawBody  []byte
}) (*struct{ Body Receipt }, error) {
	r, err := s.create(ctx, in.Filename, in.RawBody)
	if err != nil {
		return nil, err
	}
	return &struct{ Body Receipt }{r}, nil
}

func (s *Service) handleFile(ctx context.Context, in *struct {
	ID string `path:"id"`
}) (*huma.StreamResponse, error) {
	r, file, err := s.Open(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	return &huma.StreamResponse{Body: func(hctx huma.Context) {
		defer func() { _ = file.Close() }()
		hctx.SetHeader("Content-Type", r.ContentType)
		hctx.SetHeader("Cache-Control", "no-store")
		req, w := humago.Unwrap(hctx)
		http.ServeContent(w, req, "", time.Time{}, file)
	}}, nil
}
