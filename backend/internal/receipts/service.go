// Package receipts stores the photos and PDFs of receipts, whose files lie in the data directory
package receipts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/natrontech/spesr/backend/internal/apperror"
	"github.com/natrontech/spesr/backend/internal/auth"
	"github.com/natrontech/spesr/backend/internal/database"
	"github.com/natrontech/spesr/backend/internal/receipts/receiptsdb"
)

// The file types of receipts, since the browser turns every photo into a JPEG before it uploads it
const (
	TypeJPEG = "image/jpeg"
	TypePDF  = "application/pdf"
)

// unattachedTTL is how long a receipt without an expense is kept, so a form left open for a while can still be saved
const unattachedTTL = 24 * time.Hour

// minFreeSpace is what uploads leave free on the volume, since the database needs room there as well
const minFreeSpace = 256 << 20

type Receipt struct {
	ID          string `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType" enum:"image/jpeg,application/pdf"`
}

type Service struct {
	queries *receiptsdb.Queries
	dir     string
}

// New keeps the receipt files in dir
func New(db *sql.DB, dir string) *Service {
	return &Service{queries: receiptsdb.New(db), dir: dir}
}

// path is where a receipt's file lies, whose ID always comes from the database
func (s *Service) path(id string) string {
	return filepath.Join(s.dir, id)
}

// create stores a file for the signed-in user
func (s *Service) create(ctx context.Context, filename string, data []byte) (Receipt, error) {
	// The type comes from the content, because the browser serves the file back as that type
	contentType := http.DetectContentType(data)
	if contentType != TypeJPEG && contentType != TypePDF {
		return Receipt{}, apperror.New(apperror.CodeUnsupportedFile, http.StatusUnsupportedMediaType, "A receipt has to be a JPEG or a PDF")
	}

	// A full volume would stop every change in Spesr, so uploads end before that
	var volume syscall.Statfs_t
	err := syscall.Statfs(s.dir, &volume)
	if err != nil {
		return Receipt{}, fmt.Errorf("failed to check the free space: %w", err)
	}
	if volume.Bavail*uint64(volume.Bsize) < minFreeSpace {
		return Receipt{}, apperror.Unavailable(errors.New("the volume of the data directory is almost full"), "There is no space left for receipts")
	}

	// The file goes first, so a receipt in the database always has one
	id := database.NewID()
	err = os.WriteFile(s.path(id), data, 0o600)
	if err != nil {
		_ = os.Remove(s.path(id))
		return Receipt{}, fmt.Errorf("failed to write receipt file: %w", err)
	}
	r, err := s.queries.CreateReceipt(ctx, receiptsdb.CreateReceiptParams{
		ID: id, UserID: auth.From(ctx).UserID, Filename: filename, ContentType: contentType, Size: int64(len(data)), CreatedAt: database.Now(),
	})
	if err != nil {
		_ = os.Remove(s.path(id))
		return Receipt{}, fmt.Errorf("failed to save receipt: %w", err)
	}
	return Receipt{ID: r.ID, Filename: r.Filename, ContentType: r.ContentType}, nil
}

// Open returns a receipt with its file, which only its user and finance may see
func (s *Service) Open(ctx context.Context, id string) (Receipt, *os.File, error) {
	r, err := s.queries.GetReceipt(ctx, id)
	caller := auth.From(ctx)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && r.UserID != caller.UserID && !caller.Finance) {
		return Receipt{}, nil, apperror.NotFound("Receipt")
	} else if err != nil {
		return Receipt{}, nil, fmt.Errorf("failed to load receipt: %w", err)
	}
	file, err := os.Open(s.path(r.ID))
	if err != nil {
		return Receipt{}, nil, fmt.Errorf("failed to open receipt file: %w", err)
	}
	return Receipt{ID: r.ID, Filename: r.Filename, ContentType: r.ContentType}, file, nil
}

// Prune deletes the receipts no expense has, every hour until ctx ends
// This is the only place that deletes receipts, so those of deleted expenses go here as well
func (s *Service) Prune(ctx context.Context) {
	for {
		s.pruneOnce(ctx)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
		}
	}
}

func (s *Service) pruneOnce(ctx context.Context) {
	ids, err := s.queries.DeleteUnattachedReceipts(ctx, time.Now().Add(-unattachedTTL).UnixMilli())
	if err != nil {
		slog.ErrorContext(ctx, "Failed to delete unattached receipts", slog.Any("error", err))
		return
	}
	for _, id := range ids {
		err := os.Remove(s.path(id))
		if err != nil {
			slog.ErrorContext(ctx, "Failed to delete receipt file", slog.String("receipt", id), slog.Any("error", err))
		}
	}
}
