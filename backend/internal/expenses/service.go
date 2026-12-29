// Package expenses keeps what people spent, which only they themselves change and finance reads
package expenses

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/text/currency"

	"github.com/natrontech/spesr/backend/internal/apperror"
	"github.com/natrontech/spesr/backend/internal/auth"
	"github.com/natrontech/spesr/backend/internal/database"
	"github.com/natrontech/spesr/backend/internal/expenses/expensesdb"
	"github.com/natrontech/spesr/backend/internal/expensetypes"
	"github.com/natrontech/spesr/backend/internal/receipts"
)

// currencyCHF is the currency every amount of money is converted to
const currencyCHF = "CHF"

// Ref names a record an expense refers to
type Ref struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Person is who an expense belongs to
type Person struct {
	Ref
	ObjectID string `json:"objectId" doc:"The ID in Entra, which Microsoft Graph has the profile picture under"`
}

type Expense struct {
	ID          string                   `json:"id"`
	User        Person                   `json:"user"`
	Customer    Ref                      `json:"customer"`
	Type        expensetypes.ExpenseType `json:"type"`
	Date        string                   `json:"date" format:"date"`
	Description string                   `json:"description"`
	Amount      int64                    `json:"amount" doc:"Hundredths of the currency, or of a kilometre for types counted in kilometres"`
	Currency    *string                  `json:"currency" doc:"ISO 4217 code, null for kilometres"`
	AmountCHF   *int64                   `json:"amountChf" doc:"Amount in hundredths of Swiss francs, null for kilometres"`
	CompanyCard bool                     `json:"companyCard" doc:"Whether it was paid with a company card"`
	Receipt     *receipts.Receipt        `json:"receipt,omitempty"`
}

type ExpenseInput struct {
	CustomerID  string  `json:"customerId"`
	TypeID      string  `json:"typeId"`
	Date        string  `json:"date" format:"date"`
	Description string  `json:"description" maxLength:"2000"`
	Amount      int64   `json:"amount" minimum:"1" maximum:"100000000000" doc:"Hundredths of the currency, or of a kilometre for types counted in kilometres"`
	Currency    *string `json:"currency,omitempty" doc:"ISO 4217 code, ignored for kilometres"`
	AmountCHF   *int64  `json:"amountChf,omitempty" minimum:"1" maximum:"100000000000" doc:"Amount in hundredths of Swiss francs, only needed for other currencies"`
	CompanyCard bool    `json:"companyCard"`
	ReceiptID   *string `json:"receiptId,omitempty"`
}

type Service struct {
	queries *expensesdb.Queries
	types   *expensetypes.Service
}

func New(db *sql.DB, types *expensetypes.Service) *Service {
	return &Service{queries: expensesdb.New(db), types: types}
}

// Filter limits a list of expenses, where an empty field matches everything
type Filter struct {
	UserID string `query:"userId" doc:"Only expenses of this user, which has no effect without the finance role"`
	From   string `query:"from" format:"date" doc:"First day"`
	To     string `query:"to" format:"date" doc:"Last day"`
}

// List returns the expenses the caller may see, oldest first
func (s *Service) List(ctx context.Context, f Filter) ([]Expense, error) {
	caller := auth.From(ctx)
	if !caller.Finance {
		f.UserID = caller.UserID
	}
	rows, err := s.queries.ListExpenses(ctx, expensesdb.ListExpensesParams{UserID: f.UserID, FromDate: f.From, ToDate: f.To})
	if err != nil {
		return nil, fmt.Errorf("failed to list expenses: %w", err)
	}

	expenses := make([]Expense, len(rows))
	for i, r := range rows {
		expenses[i] = Expense{
			ID:       r.ID,
			User:     Person{Ref: Ref{ID: r.UserID, Name: r.UserName}, ObjectID: r.UserObjectID},
			Customer: Ref{ID: r.CustomerID, Name: r.CustomerName},
			Type:     expensetypes.ExpenseType{ID: r.ExpenseTypeID, Name: r.ExpenseTypeName, Unit: r.Unit},
			Date:     r.Date, Description: r.Description,
			Amount: r.Amount, Currency: r.Currency, AmountCHF: r.AmountChf,
			CompanyCard: r.CompanyCard,
		}
		if r.ReceiptID != nil {
			expenses[i].Receipt = &receipts.Receipt{ID: *r.ReceiptID, Filename: *r.ReceiptFilename, ContentType: *r.ReceiptContentType}
		}
	}
	return expenses, nil
}

// create adds an expense of the caller and returns its ID
func (s *Service) create(ctx context.Context, in ExpenseInput) (string, error) {
	if isPastMonth(in.Date) {
		return "", errPastMonth
	}
	err := s.settleAmount(ctx, &in)
	if err != nil {
		return "", err
	}
	id := database.NewID()
	err = s.queries.CreateExpense(ctx, expensesdb.CreateExpenseParams{
		ID: id, UserID: auth.From(ctx).UserID, CustomerID: in.CustomerID, ExpenseTypeID: in.TypeID, Date: in.Date, Description: in.Description,
		Amount: in.Amount, Currency: in.Currency, AmountChf: in.AmountCHF, CompanyCard: in.CompanyCard, ReceiptID: in.ReceiptID, Now: database.Now(),
	})
	return id, saveError(err)
}

// update changes an expense of the caller
func (s *Service) update(ctx context.Context, id string, in ExpenseInput) error {
	// An expense of a past month can still be corrected, but none can be moved into one
	if isPastMonth(in.Date) {
		date, err := s.queries.GetExpenseDate(ctx, expensesdb.GetExpenseDateParams{ID: id, UserID: auth.From(ctx).UserID})
		if errors.Is(err, sql.ErrNoRows) {
			return apperror.NotFound("Expense")
		}
		if err != nil {
			return fmt.Errorf("failed to get expense date: %w", err)
		}
		if date != in.Date {
			return errPastMonth
		}
	}

	err := s.settleAmount(ctx, &in)
	if err != nil {
		return err
	}
	n, err := s.queries.UpdateExpense(ctx, expensesdb.UpdateExpenseParams{
		ID: id, UserID: auth.From(ctx).UserID, CustomerID: in.CustomerID, ExpenseTypeID: in.TypeID, Date: in.Date, Description: in.Description,
		Amount: in.Amount, Currency: in.Currency, AmountChf: in.AmountCHF, CompanyCard: in.CompanyCard, ReceiptID: in.ReceiptID, Now: database.Now(),
	})
	if err != nil {
		return saveError(err)
	}
	if n == 0 {
		return apperror.NotFound("Expense")
	}
	return nil
}

// delete removes an expense of the caller, whose receipt goes with the unattached ones
func (s *Service) delete(ctx context.Context, id string) error {
	n, err := s.queries.DeleteExpense(ctx, expensesdb.DeleteExpenseParams{ID: id, UserID: auth.From(ctx).UserID})
	if err != nil {
		return fmt.Errorf("failed to delete expense: %w", err)
	}
	if n == 0 {
		return apperror.NotFound("Expense")
	}
	return nil
}

var errPastMonth = apperror.New(apperror.CodeValidationFailed, http.StatusBadRequest, "The date must not be before this month")

// isPastMonth reports whether a yyyy-mm-dd date is before the current month, which sorts like its yyyy-mm prefix
func isPastMonth(date string) bool {
	return date < time.Now().Format("2006-01")
}

// settleAmount makes the currency and the amount in Swiss francs fit the type's unit
func (s *Service) settleAmount(ctx context.Context, in *ExpenseInput) error {
	t, err := s.types.Get(ctx, in.TypeID)
	if err != nil {
		return err
	}

	// Kilometres are no money, so they have neither
	if t.Unit == expensetypes.UnitKilometre {
		in.Currency, in.AmountCHF = nil, nil
		return nil
	}

	if in.Currency == nil {
		return apperror.Validation(apperror.FieldError{Field: "currency", Message: "is required"})
	}
	_, err = currency.ParseISO(*in.Currency)
	if err != nil {
		return apperror.Validation(apperror.FieldError{Field: "currency", Message: "is no ISO 4217 code"})
	}
	if *in.Currency == currencyCHF {
		in.AmountCHF = &in.Amount
	} else if in.AmountCHF == nil {
		return apperror.Validation(apperror.FieldError{Field: "amountChf", Message: "is required for other currencies"})
	}
	return nil
}

// saveError tells a reference that doesn't fit from a real failure
func saveError(err error) error {
	switch {
	case err == nil:
		return nil
	case database.IsForeignKeyViolation(err):
		return apperror.New(apperror.CodeValidationFailed, http.StatusBadRequest, "The customer or receipt doesn't exist")
	case database.IsUniqueViolation(err):
		return apperror.Conflict("The receipt already belongs to another expense")
	default:
		return fmt.Errorf("failed to save expense: %w", err)
	}
}
