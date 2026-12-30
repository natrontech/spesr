package expenses

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/natrontech/spesr/backend/internal/auth"
	"github.com/natrontech/spesr/backend/internal/httpserver"
)

func (s *Service) RegisterRoutes(api huma.API, authn *auth.Service) {
	httpserver.Register(api, huma.Operation{OperationID: "list-expenses", Method: http.MethodGet, Path: "/api/expenses"}, authn.SignedIn(), s.handleList)
	httpserver.Register(api, huma.Operation{OperationID: "create-expense", Method: http.MethodPost, Path: "/api/expenses"}, authn.Metered(), s.handleCreate)
	httpserver.Register(api, huma.Operation{OperationID: "update-expense", Method: http.MethodPut, Path: "/api/expenses/{id}"}, authn.SignedIn(), s.handleUpdate)
	httpserver.Register(api, huma.Operation{OperationID: "delete-expense", Method: http.MethodDelete, Path: "/api/expenses/{id}"}, authn.SignedIn(), s.handleDelete)
}

func (s *Service) handleList(ctx context.Context, in *Filter) (*struct{ Body []Expense }, error) {
	expenses, err := s.List(ctx, *in)
	if err != nil {
		return nil, err
	}
	return &struct{ Body []Expense }{expenses}, nil
}

type createdOutput struct {
	Body struct {
		ID string `json:"id"`
	}
}

func (s *Service) handleCreate(ctx context.Context, in *struct{ Body ExpenseInput }) (*createdOutput, error) {
	id, err := s.create(ctx, in.Body)
	if err != nil {
		return nil, err
	}
	out := &createdOutput{}
	out.Body.ID = id
	return out, nil
}

func (s *Service) handleUpdate(ctx context.Context, in *struct {
	ID   string `path:"id"`
	Body ExpenseInput
}) (*struct{}, error) {
	return nil, s.update(ctx, in.ID, in.Body)
}

func (s *Service) handleDelete(ctx context.Context, in *struct {
	ID string `path:"id"`
}) (*struct{}, error) {
	return nil, s.delete(ctx, in.ID)
}
