// Package customers keeps the customers expenses are made for, which people add themselves or which come from bexio
package customers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/danielgtaylor/huma/v2"
	"golang.org/x/oauth2"

	"github.com/natrontech/spesr/backend/internal/apperror"
	"github.com/natrontech/spesr/backend/internal/auth"
	"github.com/natrontech/spesr/backend/internal/config"
	"github.com/natrontech/spesr/backend/internal/customers/customersdb"
	"github.com/natrontech/spesr/backend/internal/database"
	"github.com/natrontech/spesr/backend/internal/httpserver"
)

type Customer struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	FromBexio bool   `json:"fromBexio" doc:"Whether the name comes from bexio, so the next sync would undo another one"`
}

type ListedCustomer struct {
	Customer
	Used bool `json:"used" doc:"Whether anybody has expenses for the customer, which have to move before it can be deleted"`
}

type Service struct {
	cfg     *config.Config
	db      *sql.DB
	queries *customersdb.Queries
	oauth   oauth2.Config
	// syncing is held while the connection to bexio is in use, since its refresh token only works once
	syncing sync.Mutex
}

func New(cfg *config.Config, db *sql.DB) *Service {
	return &Service{cfg: cfg, db: db, queries: customersdb.New(db), oauth: newOAuth(cfg)}
}

func (s *Service) RegisterRoutes(api huma.API, authn *auth.Service) {
	httpserver.Register(api, huma.Operation{OperationID: "list-customers", Method: http.MethodGet, Path: "/api/customers"}, authn.SignedIn(), s.list)
	httpserver.Register(api, huma.Operation{OperationID: "create-customer", Method: http.MethodPost, Path: "/api/customers"}, authn.Metered(), s.create)
	httpserver.Register(api, huma.Operation{OperationID: "update-customer", Method: http.MethodPut, Path: "/api/customers/{id}"}, authn.SignedIn(), s.update)
	httpserver.Register(api, huma.Operation{OperationID: "delete-customer", Method: http.MethodDelete, Path: "/api/customers/{id}"}, authn.Finance(), s.delete)
	httpserver.Register(api, huma.Operation{OperationID: "get-bexio", Method: http.MethodGet, Path: "/api/bexio"}, authn.Finance(), s.getBexio)
	httpserver.Register(api, huma.Operation{OperationID: "start-bexio-sign-in", Method: http.MethodPost, Path: "/api/bexio/sign-in"}, authn.Finance(), s.startBexioSignIn)
	httpserver.Register(api, huma.Operation{OperationID: "connect-bexio", Method: http.MethodPut, Path: "/api/bexio/connection"}, authn.Finance(), s.connectBexio)
}

type CustomerInput struct {
	Name string `json:"name" minLength:"1" maxLength:"200" pattern:"\\S" patternDescription:"a name that isn't blank"`
}

type output struct{ Body Customer }

func (s *Service) customer(c customersdb.Customer) Customer {
	// Without the sync, people manage the customers it left behind themselves
	return Customer{ID: c.ID, Name: c.Name, FromBexio: c.BexioID != nil && s.cfg.BexioClientID != ""}
}

func (s *Service) list(ctx context.Context, _ *struct{}) (*struct{ Body []ListedCustomer }, error) {
	rows, err := s.queries.ListCustomers(ctx, auth.From(ctx).UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to list customers: %w", err)
	}
	customers := make([]ListedCustomer, len(rows))
	for i, r := range rows {
		customers[i] = ListedCustomer{Customer: s.customer(r.Customer), Used: r.Used}
	}
	return &struct{ Body []ListedCustomer }{customers}, nil
}

func (s *Service) create(ctx context.Context, in *struct{ Body CustomerInput }) (*output, error) {
	c, err := s.queries.CreateCustomer(ctx, customersdb.CreateCustomerParams{ID: database.NewID(), Name: in.Body.Name})
	if err != nil {
		return nil, fmt.Errorf("failed to create customer: %w", err)
	}
	return &output{s.customer(c)}, nil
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
	return &output{s.customer(c)}, nil
}

func (s *Service) delete(ctx context.Context, in *struct {
	ID     string `path:"id"`
	MoveTo string `query:"moveTo" doc:"The customer that takes over the expenses, only needed if there are any"`
}) (*struct{}, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	queries := s.queries.WithTx(tx)

	// The database refuses to leave expenses without a customer, so either step fails when they have nowhere to go
	var deleted int64
	err = queries.MoveExpenses(ctx, customersdb.MoveExpensesParams{ID: in.ID, MoveTo: in.MoveTo, Now: database.Now()})
	if err == nil {
		deleted, err = queries.DeleteCustomer(ctx, in.ID)
	}
	if database.IsForeignKeyViolation(err) {
		return nil, apperror.Conflict("Expenses use this customer, so choose another one to move them to")
	} else if err != nil {
		return nil, fmt.Errorf("failed to delete customer: %w", err)
	}
	if deleted == 0 {
		return nil, apperror.NotFound("Customer")
	}
	err = tx.Commit()
	if err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil, nil
}
