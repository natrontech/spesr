package customers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"golang.org/x/oauth2"

	"github.com/natrontech/spesr/backend/internal/customers/customersdb"
	"github.com/natrontech/spesr/backend/internal/database"
)

const (
	syncInterval = 24 * time.Hour
	// retryInterval comes after a failed sync, long enough that bexio doesn't ban Spesr for repeating rejected requests
	retryInterval = time.Hour
)

// KeepSynced takes over the customers from bexio, now and every 24 hours until ctx ends
func (s *Service) KeepSynced(ctx context.Context) {
	for {
		wait := syncInterval
		err := s.sync(ctx)
		if err != nil {
			slog.ErrorContext(ctx, "Failed to sync the customers from bexio", slog.Any("error", err))
			wait = retryInterval
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

// sync renews the connection to bexio and takes over the customers, and does nothing while bexio isn't connected
func (s *Service) sync(ctx context.Context) error {
	s.syncing.Lock()
	defer s.syncing.Unlock()

	connection, err := s.queries.GetBexioConnection(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	} else if err != nil {
		return fmt.Errorf("failed to load the connection: %w", err)
	}

	// Without the connection, the settings ask finance to connect bexio again
	token, err := s.oauth.TokenSource(withBexioClient(ctx), &oauth2.Token{RefreshToken: connection.RefreshToken}).Token()
	if rejected, ok := errors.AsType[*oauth2.RetrieveError](err); ok && rejected.ErrorCode == "invalid_grant" {
		return errors.Join(fmt.Errorf("bexio ended the connection: %w", err), s.queries.DeleteBexioConnection(ctx))
	} else if err != nil {
		return fmt.Errorf("failed to renew the connection: %w", err)
	}

	// bexio replaces the refresh token on every use, so the new one is saved before anything else can fail
	err = s.queries.SaveBexioConnection(ctx, customersdb.SaveBexioConnectionParams{RefreshToken: token.RefreshToken, SyncedAt: connection.SyncedAt})
	if err != nil {
		return fmt.Errorf("failed to save the connection: %w", err)
	}
	return s.takeOver(ctx, token)
}

// takeOver saves the customers from bexio, and the connection they came from
func (s *Service) takeOver(ctx context.Context, token *oauth2.Token) error {
	contacts, err := s.fetchContacts(ctx, token)
	if err != nil {
		return err
	}
	// A wrong group ID must not pass for a successful sync
	if len(contacts) == 0 {
		return fmt.Errorf("the contact group %d has no contacts", s.cfg.BexioContactGroupID)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	queries := s.queries.WithTx(tx)

	// Customers that left bexio stay like the ones people added, and go first so a contact that was created anew gets its customer back
	ids := make([]*int64, len(contacts))
	for i, c := range contacts {
		ids[i] = c.ID
	}
	err = queries.UnlinkMissingCustomers(ctx, ids)
	if err != nil {
		return fmt.Errorf("failed to unlink customers: %w", err)
	}

	// Customers people added keep their expenses when bexio has one of the same name
	for _, c := range contacts {
		err = queries.LinkCustomerByName(ctx, customersdb.LinkCustomerByNameParams{BexioID: c.ID, Name: c.name()})
		if err != nil {
			return fmt.Errorf("failed to link customer: %w", err)
		}
		err = queries.UpsertBexioCustomer(ctx, customersdb.UpsertBexioCustomerParams{ID: database.NewID(), Name: c.name(), BexioID: c.ID})
		if err != nil {
			return fmt.Errorf("failed to save customer: %w", err)
		}
	}

	err = queries.SaveBexioConnection(ctx, customersdb.SaveBexioConnectionParams{RefreshToken: token.RefreshToken, SyncedAt: database.Now()})
	if err != nil {
		return fmt.Errorf("failed to save the connection: %w", err)
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	slog.InfoContext(ctx, "Synced the customers from bexio", slog.Int("customers", len(contacts)))
	return nil
}
