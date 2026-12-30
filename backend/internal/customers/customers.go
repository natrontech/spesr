// Package customers keeps the customers expenses are made for
package customers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/natrontech/spesr/backend/internal/apperror"
	"github.com/natrontech/spesr/backend/internal/auth"
	"github.com/natrontech/spesr/backend/internal/customers/customersdb"
	"github.com/natrontech/spesr/backend/internal/database"
	"github.com/natrontech/spesr/backend/internal/httpserver"
)

type Customer struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Service struct {
	queries *customersdb.Queries
}

func New(db *sql.DB) *Service {
	return &Service{queries: customersdb.New(db)}
}

func (s *Service) RegisterRoutes(api huma.API, authn *auth.Service) {
	httpserver.Register(api, huma.Operation{OperationID: "list-customers", Method: http.MethodGet, Path: "/api/customers"}, authn.SignedIn(), s.list)
	httpserver.Register(api, huma.Operation{OperationID: "create-customer", Method: http.MethodPost, Path: "/api/customers"}, authn.Metered(), s.create)
	httpserver.Register(api, huma.Operation{OperationID: "update-customer", Method: http.MethodPut, Path: "/api/customers/{id}"}, authn.SignedIn(), s.update)
}

type CustomerInput struct {
	Name string `json:"name" minLength:"1" maxLength:"200" pattern:"\\S" patternDescription:"a name that isn't blank"`
}

type output struct{ Body Customer }

func (s *Service) list(ctx context.Context, _ *struct{}) (*struct{ Body []Customer }, error) {
	rows, err := s.queries.ListCustomers(ctx, auth.From(ctx).UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to list customers: %w", err)
	}
	customers := make([]Customer, len(rows))
	for i, c := range rows {
		customers[i] = Customer(c)
	}
	return &struct{ Body []Customer }{customers}, nil
}

func (s *Service) create(ctx context.Context, in *struct{ Body CustomerInput }) (*output, error) {
	c, err := s.queries.CreateCustomer(ctx, customersdb.CreateCustomerParams{ID: database.NewID(), Name: in.Body.Name})
	if err != nil {
		return nil, fmt.Errorf("failed to create customer: %w", err)
	}
	return &output{Customer(c)}, nil
}

func (s *Service) update(ctx context.Context, in *struct {
	ID   string `path:"id"`
	Body CustomerInput
}) (*output, error) {
	c, err := s.queries.RenameCustomer(ctx, customersdb.RenameCustomerParams{ID: in.ID, Name: in.Body.Name})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperror.NotFound("Customer")
	} else if err != nil {
		return nil, fmt.Errorf("failed to rename customer: %w", err)
	}
	return &output{Customer(c)}, nil
}
