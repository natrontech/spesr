// Package expensetypes keeps the kinds of expenses, each counted in Swiss francs or kilometres
package expensetypes

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/natrontech/spesr/backend/internal/apperror"
	"github.com/natrontech/spesr/backend/internal/auth"
	"github.com/natrontech/spesr/backend/internal/database"
	"github.com/natrontech/spesr/backend/internal/expensetypes/expensetypesdb"
	"github.com/natrontech/spesr/backend/internal/httpserver"
)

// UnitKilometre is the unit of types whose expenses are distances instead of money
const UnitKilometre = "km"

type ExpenseType struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Unit string `json:"unit" enum:"CHF,km"`
}

type Service struct {
	queries *expensetypesdb.Queries
}

func New(db *sql.DB) *Service {
	return &Service{queries: expensetypesdb.New(db)}
}

func (s *Service) RegisterRoutes(api huma.API, authn *auth.Service) {
	httpserver.Register(api, huma.Operation{OperationID: "list-expense-types", Method: http.MethodGet, Path: "/api/expense-types"}, authn.SignedIn(), s.list)
	httpserver.Register(api, huma.Operation{OperationID: "create-expense-type", Method: http.MethodPost, Path: "/api/expense-types"}, authn.Finance(), s.create)
	httpserver.Register(api, huma.Operation{OperationID: "update-expense-type", Method: http.MethodPut, Path: "/api/expense-types/{id}"}, authn.Finance(), s.update)
}

// Get loads a type by ID
func (s *Service) Get(ctx context.Context, id string) (ExpenseType, error) {
	t, err := s.queries.GetExpenseType(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ExpenseType{}, apperror.NotFound("Expense type")
	} else if err != nil {
		return ExpenseType{}, fmt.Errorf("failed to load expense type: %w", err)
	}
	return ExpenseType(t), nil
}

// List returns every type, with the ones the user has most expenses of first
func (s *Service) List(ctx context.Context, userID string) ([]ExpenseType, error) {
	rows, err := s.queries.ListExpenseTypes(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list expense types: %w", err)
	}
	types := make([]ExpenseType, len(rows))
	for i, t := range rows {
		types[i] = ExpenseType(t)
	}
	return types, nil
}

type ExpenseTypeInput struct {
	Name string `json:"name" minLength:"1" maxLength:"200" pattern:"\\S" patternDescription:"a name that isn't blank"`
	Unit string `json:"unit" enum:"CHF,km"`
}

type output struct{ Body ExpenseType }

func (s *Service) list(ctx context.Context, _ *struct{}) (*struct{ Body []ExpenseType }, error) {
	types, err := s.List(ctx, auth.From(ctx).UserID)
	if err != nil {
		return nil, err
	}
	return &struct{ Body []ExpenseType }{types}, nil
}

func (s *Service) create(ctx context.Context, in *struct{ Body ExpenseTypeInput }) (*output, error) {
	t, err := s.queries.CreateExpenseType(ctx, expensetypesdb.CreateExpenseTypeParams{ID: database.NewID(), Name: in.Body.Name, Unit: in.Body.Unit})
	if err != nil {
		return nil, fmt.Errorf("failed to create expense type: %w", err)
	}
	return &output{ExpenseType(t)}, nil
}

func (s *Service) update(ctx context.Context, in *struct {
	ID   string `path:"id"`
	Body ExpenseTypeInput
}) (*output, error) {
	t, err := s.queries.UpdateExpenseType(ctx, expensetypesdb.UpdateExpenseTypeParams{ID: in.ID, Name: in.Body.Name, Unit: in.Body.Unit})
	if errors.Is(err, sql.ErrNoRows) {
		// The update also skips a type whose unit is fixed, so a missing type is told apart by looking it up
		_, err = s.Get(ctx, in.ID)
		if err != nil {
			return nil, err
		}
		return nil, apperror.Conflict("Expenses already use this type, so its unit can't change")
	} else if err != nil {
		return nil, fmt.Errorf("failed to update expense type: %w", err)
	}
	return &output{ExpenseType(t)}, nil
}
