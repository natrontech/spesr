// Package export builds the ZIP the accounting works with: a workbook of all expenses and a PDF of every receipt
package export

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/xuri/excelize/v2"

	"github.com/natrontech/spesr/backend/internal/auth"
	"github.com/natrontech/spesr/backend/internal/expenses"
	"github.com/natrontech/spesr/backend/internal/expensetypes"
	"github.com/natrontech/spesr/backend/internal/httpserver"
	"github.com/natrontech/spesr/backend/internal/receipts"
)

type Service struct {
	expenses *expenses.Service
	receipts *receipts.Service
}

func New(expenses *expenses.Service, receipts *receipts.Service) *Service {
	return &Service{expenses: expenses, receipts: receipts}
}

func (s *Service) RegisterRoutes(api huma.API, authn *auth.Service) {
	httpserver.Register(api, huma.Operation{OperationID: "export-expenses", Method: http.MethodGet, Path: "/api/export"}, authn.SignedIn(), s.handleExport)
}

func (s *Service) handleExport(ctx context.Context, in *struct {
	UserID string `query:"userId" doc:"Only expenses of this user, which has no effect without the finance role"`
	From   string `query:"from" format:"date" required:"true" doc:"First day"`
	To     string `query:"to" format:"date" required:"true" doc:"Last day"`
}) (*huma.StreamResponse, error) {
	list, err := s.expenses.List(ctx, expenses.Filter{UserID: in.UserID, From: in.From, To: in.To})
	if err != nil {
		return nil, err
	}

	// The ZIP is streamed, so an export of many receipts never has to fit into memory
	name := "processed_expenses_" + in.From[:len("2006-01")]
	return &huma.StreamResponse{Body: func(hctx huma.Context) {
		hctx.SetHeader("Content-Type", "application/zip")
		hctx.SetHeader("Content-Disposition", `attachment; filename="`+name+`.zip"`)
		_, w := humago.Unwrap(hctx)
		err := s.write(ctx, deadlineWriter{w}, name, list)
		if err != nil {
			// The status is long sent, so only a broken connection tells the browser that the file is incomplete
			slog.ErrorContext(ctx, "Export failed", slog.Any("error", err))
			panic(http.ErrAbortHandler)
		}
	}}, nil
}

// maxStall is how long a client may take no data before its export ends
const maxStall = time.Minute

// deadlineWriter moves the write deadline along, so a long export can finish while a client that stops reading is dropped
type deadlineWriter struct{ http.ResponseWriter }

func (w deadlineWriter) Write(data []byte) (int, error) {
	// Only the recorders in tests have no deadline to set
	_ = http.NewResponseController(w.ResponseWriter).SetWriteDeadline(time.Now().Add(maxStall))
	return w.ResponseWriter.Write(data)
}

// The receipt states in the workbook
const (
	receiptAvailable = "Available"
	receiptMissing   = "Missing"
	receiptFailed    = "Failed"
)

// row is an expense with what became of its receipt
type row struct {
	expenses.Expense
	receiptFile   string
	receiptStatus string
}

func (s *Service) write(ctx context.Context, w io.Writer, name string, list []expenses.Expense) error {
	archive := zip.NewWriter(w)

	rows := make([]row, len(list))
	for i, e := range list {
		rows[i] = row{Expense: e, receiptStatus: receiptMissing}
		if e.Receipt == nil {
			continue
		}
		pdf, err := s.receiptPDF(ctx, e.Receipt.ID)
		if err != nil {
			// One unreadable receipt must not cost the whole export, and the workbook says that it is missing
			slog.ErrorContext(ctx, "Failed to export a receipt", slog.String("receipt", e.Receipt.ID), slog.Any("error", err))
			rows[i].receiptStatus = receiptFailed
			continue
		}
		rows[i].receiptStatus = receiptAvailable
		rows[i].receiptFile = fmt.Sprintf("%04d_%s_%s.pdf", i, swissDate(e.Date), e.ID)
		err = addReceipt(archive, rows[i].receiptFile, pdf)
		if err != nil {
			return err
		}
	}

	// The workbook comes last, since only now every receipt's status is known
	f, err := archive.Create(name + ".xlsx")
	if err != nil {
		return err
	}
	err = writeWorkbook(f, rows)
	if err != nil {
		return err
	}
	return archive.Close()
}

// addReceipt copies a receipt into the archive and closes it
func addReceipt(archive *zip.Writer, name string, pdf io.ReadCloser) error {
	defer func() { _ = pdf.Close() }()
	// The pictures in receipts are already compressed, so doing it again would only cost time
	f, err := archive.CreateHeader(&zip.FileHeader{Name: "receipts/" + name, Method: zip.Store})
	if err != nil {
		return err
	}
	// Hiding the other methods makes Copy write in small pieces, while a photo's buffer would write itself at once and miss the deadline on a slow connection
	_, err = io.Copy(f, struct{ io.Reader }{pdf})
	return err
}

// receiptPDF returns a receipt as a PDF, with a photo on an A4 page
func (s *Service) receiptPDF(ctx context.Context, id string) (io.ReadCloser, error) {
	receipt, file, err := s.receipts.Open(ctx, id)
	if err != nil {
		return nil, err
	}
	if receipt.ContentType == receipts.TypePDF {
		return file, nil
	}
	defer func() { _ = file.Close() }()

	// pdfcpu would otherwise write its configuration into the home directory
	conf, err := api.LoadConfiguration(api.ConfigurationOptions{Mode: api.ConfigurationModeStateless})
	if err != nil {
		return nil, err
	}
	layout, err := api.Import("formsize:A4, pos:c, scalefactor:1 rel", 0)
	if err != nil {
		return nil, err
	}
	var pdf bytes.Buffer
	err = api.ImportImages(ctx, nil, &pdf, []io.Reader{file}, layout, conf)
	return io.NopCloser(&pdf), err
}

var columns = []struct {
	header string
	width  float64
}{
	{"PDF Index", 10}, {"ID", 25}, {"Date", 12}, {"Customer", 25}, {"User", 15}, {"Picture", 30}, {"Type", 20}, {"Description", 30},
	{"Amount", 12}, {"Company Card", 15}, {"Receipt Status", 15}, {"File Type", 10},
	{"Original Amount", 16}, {"Currency", 10}, {"Amount CHF", 14},
}

func (r row) cells(index int) []any {
	fileType := ""
	if r.Receipt != nil {
		fileType = "image"
		if r.Receipt.ContentType == receipts.TypePDF {
			fileType = "pdf"
		}
	}
	companyCard := "No"
	if r.CompanyCard {
		companyCard = "Yes"
	}

	// Kilometres have neither a currency nor an amount in Swiss francs
	amount := fmt.Sprintf("%.2f %s", hundredths(r.Amount), expensetypes.UnitKilometre)
	original, currency, amountCHF := any(nil), any(nil), any(nil)
	if r.AmountCHF != nil {
		amount = fmt.Sprintf("%.2f CHF", hundredths(*r.AmountCHF))
		original, currency, amountCHF = hundredths(r.Amount), *r.Currency, hundredths(*r.AmountCHF)
	}
	return []any{
		index, r.ID, swissDate(r.Date), r.Customer.Name, r.User.Name, r.receiptFile, r.Type.Name, r.Description,
		amount, companyCard, r.receiptStatus, fileType,
		original, currency, amountCHF,
	}
}

func writeWorkbook(w io.Writer, rows []row) error {
	const sheet = "Sheet1"
	book := excelize.NewFile()
	defer func() { _ = book.Close() }()

	money := "0.00"
	style := func(s excelize.Style) int {
		// NewStyle only fails for invalid styles, and these are constants
		id, _ := book.NewStyle(&s)
		return id
	}
	fill := func(color string) excelize.Fill {
		return excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{color}}
	}
	header := style(excelize.Style{Font: &excelize.Font{Bold: true, Color: "FFFFFF"}, Fill: fill("2C3E50"), Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"}})
	striped := style(excelize.Style{Fill: fill("F5F5F5")})
	amounts := style(excelize.Style{CustomNumFmt: &money})
	stripedAmounts := style(excelize.Style{Fill: fill("F5F5F5"), CustomNumFmt: &money})
	statuses := map[string]int{
		receiptAvailable: style(excelize.Style{Fill: fill("C6EFCE")}),
		receiptMissing:   style(excelize.Style{Fill: fill("FFC7CE")}),
		receiptFailed:    style(excelize.Style{Fill: fill("FFEB9C")}),
	}

	sw, err := book.NewStreamWriter(sheet)
	if err != nil {
		return err
	}
	headers := make([]any, len(columns))
	for i, c := range columns {
		err := sw.SetColWidth(i+1, i+1, c.width)
		if err != nil {
			return err
		}
		headers[i] = excelize.Cell{StyleID: header, Value: c.header}
	}
	err = sw.SetRow("A1", headers)
	if err != nil {
		return err
	}

	for i, r := range rows {
		cells := r.cells(i)
		for col, value := range cells {
			// Every other row is shaded, amounts get two decimals and the receipt's status its colour
			cell := excelize.Cell{Value: value}
			_, isAmount := value.(float64)
			switch {
			case columns[col].header == "Receipt Status":
				cell.StyleID = statuses[r.receiptStatus]
			case isAmount && i%2 == 1:
				cell.StyleID = stripedAmounts
			case isAmount:
				cell.StyleID = amounts
			case i%2 == 1:
				cell.StyleID = striped
			}
			cells[col] = cell
		}
		err := sw.SetRow(fmt.Sprintf("A%d", i+2), cells)
		if err != nil {
			return err
		}
	}
	err = sw.Flush()
	if err != nil {
		return err
	}
	return book.Write(w)
}

func hundredths(n int64) float64 {
	return float64(n) / 100
}

// swissDate writes a stored day like 2026-07-01 as 1.7.2026
func swissDate(date string) string {
	// Only valid days are ever stored
	t, _ := time.Parse(time.DateOnly, date)
	return t.Format("2.1.2006")
}
