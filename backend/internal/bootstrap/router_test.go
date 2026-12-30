package bootstrap

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"

	"github.com/natrontech/spesr/backend/internal/config"
	"github.com/natrontech/spesr/backend/internal/customers"
	"github.com/natrontech/spesr/backend/internal/database"
	"github.com/natrontech/spesr/backend/internal/receipts"
	"github.com/natrontech/spesr/backend/internal/testutil"
)

const (
	testTenant = "11111111-2222-3333-4444-555555555555"
	testClient = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
)

// server is the whole API on a fresh database, with a local stand-in for the Entra tenant
type server struct {
	t       *testing.T
	db      *sql.DB
	api     huma.API
	handler http.Handler
	signer  jose.Signer
	issuer  string
}

func newServer(t *testing.T) *server {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: key, KeyID: "test"}}, nil)
	require.NoError(t, err)
	s := &server{t: t, signer: signer}

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"issuer": s.issuer, "jwks_uri": s.issuer + "/keys", "id_token_signing_alg_values_supported": []string{"RS256"}})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: key.Public(), KeyID: "test", Algorithm: "RS256", Use: "sig"}}})
	})
	issuer := httptest.NewServer(mux)
	t.Cleanup(issuer.Close)
	s.issuer = issuer.URL

	dir := t.TempDir()
	db, err := database.Open(t.Context(), filepath.Join(dir, "spesr.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	s.db = db
	cfg := &config.Config{EntraTenantID: testTenant, EntraClientID: testClient, EntraAuthority: s.issuer}
	s.api, s.handler = newRouter(cfg, db, receipts.New(db, dir), customers.New(cfg, db))
	return s
}

// token signs a valid access token of the named user with some claims changed, where nil removes one
func (s *server) token(user string, overrides map[string]any) string {
	claims := map[string]any{
		"iss": s.issuer, "aud": testClient, "exp": time.Now().Add(time.Hour).Unix(), "ver": "2.0", "tid": testTenant,
		"oid": user, "scp": "access_as_user", "name": user, "preferred_username": user + "@example.com",
	}
	for k, v := range overrides {
		claims[k] = v
		if v == nil {
			delete(claims, k)
		}
	}
	raw, err := jwt.Signed(s.signer).Claims(claims).Serialize()
	require.NoError(s.t, err)
	return raw
}

func (s *server) employee(name string) string { return s.token(name, nil) }

func (s *server) finance() string {
	return s.token("fin", map[string]any{"roles": []string{"Spesr.Finance"}})
}

// call sends body, as it is or as JSON, and decodes the answer into out unless it is nil
func (s *server) call(token, method, path string, body, out any) int {
	data, raw := body.([]byte)
	if !raw && body != nil {
		var err error
		data, err = json.Marshal(body)
		require.NoError(s.t, err)
	}
	req := httptest.NewRequestWithContext(s.t.Context(), method, path, bytes.NewReader(data))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, req)
	switch out := out.(type) {
	case nil:
	case *[]byte:
		*out = rec.Body.Bytes()
	default:
		require.Less(s.t, rec.Code, 300, "%s %s: %s", method, path, rec.Body)
		require.NoError(s.t, json.Unmarshal(rec.Body.Bytes(), out))
	}
	return rec.Code
}

// create posts body and returns the new record's ID
func (s *server) create(token, path string, body any) string {
	var out struct{ ID string }
	s.call(token, http.MethodPost, path, body, &out)
	return out.ID
}

type object = map[string]any

// seed adds a customer, a type of each unit and an expense of anna with a receipt
// Expenses in these tests are far in the future, since past months take no new ones
func (s *server) seed() (customer, meals, km, receipt, expense string) {
	anna := s.employee("anna")
	customer = s.create(anna, "/api/customers", object{"name": "Acme"})
	meals = s.create(s.finance(), "/api/expense-types", object{"name": "Meals", "unit": "CHF"})
	km = s.create(s.finance(), "/api/expense-types", object{"name": "Car", "unit": "km"})
	receipt = s.create(anna, "/api/receipts?filename=lunch.jpg", testutil.JPEG(s.t))
	expense = s.create(anna, "/api/expenses", object{
		"customerId": customer, "typeId": meals, "date": "2099-07-01", "description": "Lunch", "amount": 4590, "currency": "EUR", "amountChf": 4281, "companyCard": true, "receiptId": receipt,
	})
	return customer, meals, km, receipt, expense
}

func TestRejectedTokens(t *testing.T) {
	s := newServer(t)
	tests := map[string]string{
		"none":           "",
		"garbage":        "abc",
		"other audience": s.token("anna", object{"aud": "00000003-0000-0000-c000-000000000000"}),
		"other tenant":   s.token("anna", object{"tid": "99999999-2222-3333-4444-555555555555"}),
		"other issuer":   s.token("anna", object{"iss": "https://evil.test"}),
		"expired":        s.token("anna", object{"exp": time.Now().Add(-time.Hour).Unix()}),
		"v1":             s.token("anna", object{"ver": "1.0"}),
		"ID token":       s.token("anna", object{"scp": nil}),
		"other scope":    s.token("anna", object{"scp": "User.Read"}),
		"app token":      s.token("anna", object{"scp": nil, "roles": []string{"Spesr.Finance"}}),
	}
	for name, token := range tests {
		assert.Equal(t, http.StatusUnauthorized, s.call(token, http.MethodGet, "/api/users/me", nil, nil), name)
	}
	assert.Equal(t, http.StatusOK, s.call(s.employee("anna"), http.MethodGet, "/api/users/me", nil, nil))
}

// Every route is listed, so a new one needs a deliberate decision about who may call it
func TestWhoMayCallWhat(t *testing.T) {
	s := newServer(t)
	public := []string{"get-config"}
	signedIn := []string{
		"get-current-user", "list-customers", "create-customer", "update-customer", "list-expense-types", "create-receipt", "get-receipt-file", "extract-receipt",
		"list-expenses", "create-expense", "update-expense", "delete-expense", "get-rates", "export-expenses",
	}
	finance := []string{"list-users", "create-expense-type", "update-expense-type", "delete-expense-type", "delete-customer", "get-bexio", "start-bexio-sign-in", "connect-bexio"}

	seen := []string{}
	for path, item := range s.api.OpenAPI().Paths {
		for _, op := range []*huma.Operation{item.Get, item.Post, item.Put, item.Patch, item.Delete} {
			if op == nil || op.OperationID == "get-config" {
				continue
			}
			seen = append(seen, op.OperationID)
			path := strings.NewReplacer("{id}", "x", "{date}", "x").Replace(path)
			assert.Equal(t, http.StatusUnauthorized, s.call("", op.Method, path, nil, nil), "%s without a token", op.OperationID)

			// The middlewares run before the input is checked, so only a missing role answers 403
			forbidden := s.call(s.employee("anna"), op.Method, path, nil, nil) == http.StatusForbidden
			assert.Contains(t, map[bool][]string{true: finance, false: signedIn}[forbidden], op.OperationID)
			assert.NotEqual(t, http.StatusForbidden, s.call(s.finance(), op.Method, path, nil, nil), "%s as finance", op.OperationID)
		}
	}
	assert.ElementsMatch(t, append(signedIn, finance...), seen)
	assert.Equal(t, http.StatusOK, s.call("", http.MethodGet, "/api/config", nil, nil), public)
}

func TestOwnAndForeignExpenses(t *testing.T) {
	s := newServer(t)
	customer, meals, _, receipt, expense := s.seed()
	anna, ben, finance := s.employee("anna"), s.employee("ben"), s.finance()
	input := object{"customerId": customer, "typeId": meals, "date": "2099-07-02", "description": "", "amount": 100, "currency": "CHF", "companyCard": false}

	// Only the owner and finance see an expense and its receipt
	for token, want := range map[string]int{anna: 1, finance: 1, ben: 0} {
		var list []struct{ ID string }
		s.call(token, http.MethodGet, "/api/expenses", nil, &list)
		assert.Len(t, list, want)
		status := s.call(token, http.MethodGet, "/api/receipts/"+receipt+"/file", nil, nil)
		assert.Equal(t, map[int]int{1: http.StatusOK, 0: http.StatusNotFound}[want], status)
	}

	// The user filter must not open up other people's expenses
	var me struct{ ID string }
	s.call(anna, http.MethodGet, "/api/users/me", nil, &me)
	var list []struct{ ID string }
	s.call(ben, http.MethodGet, "/api/expenses?userId="+me.ID, nil, &list)
	assert.Empty(t, list)

	// Not even finance changes other people's expenses
	for _, token := range []string{ben, finance} {
		assert.Equal(t, http.StatusNotFound, s.call(token, http.MethodPut, "/api/expenses/"+expense, input, nil))
		assert.Equal(t, http.StatusNotFound, s.call(token, http.MethodDelete, "/api/expenses/"+expense, nil, nil))
	}

	// Nobody can attach someone else's receipt, or one that already has an expense
	input["receiptId"] = s.create(anna, "/api/receipts?filename=spare.jpg", testutil.JPEG(t))
	assert.Equal(t, http.StatusBadRequest, s.call(ben, http.MethodPost, "/api/expenses", input, nil))
	input["receiptId"] = receipt
	assert.Equal(t, http.StatusConflict, s.call(anna, http.MethodPost, "/api/expenses", input, nil))

	assert.Equal(t, http.StatusNoContent, s.call(anna, http.MethodPut, "/api/expenses/"+expense, input, nil))
	assert.Equal(t, http.StatusNoContent, s.call(anna, http.MethodDelete, "/api/expenses/"+expense, nil, nil))
}

func TestPastMonthsTakeNoExpenses(t *testing.T) {
	s := newServer(t)
	customer, meals, _, _, expense := s.seed()
	anna := s.employee("anna")
	now := time.Now()
	firstDay := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	lastMonth := firstDay.AddDate(0, 0, -1).Format(time.DateOnly)
	save := func(method, path, date string) int {
		return s.call(anna, method, path, object{"customerId": customer, "typeId": meals, "date": date, "description": "", "amount": 100, "currency": "CHF", "companyCard": false}, nil)
	}

	assert.Equal(t, http.StatusBadRequest, save(http.MethodPost, "/api/expenses", lastMonth))
	assert.Equal(t, http.StatusOK, save(http.MethodPost, "/api/expenses", firstDay.Format(time.DateOnly)))

	// Moving an expense must not get around it, while one that is already there can still be corrected
	assert.Equal(t, http.StatusBadRequest, save(http.MethodPut, "/api/expenses/"+expense, lastMonth))
	_, err := s.db.ExecContext(t.Context(), "UPDATE expenses SET date = ? WHERE id = ?", lastMonth, expense)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, save(http.MethodPut, "/api/expenses/"+expense, lastMonth))
}

func TestExpenseAmounts(t *testing.T) {
	s := newServer(t)
	customer, meals, km, _, _ := s.seed()
	anna := s.employee("anna")
	tests := map[string]struct {
		typeID  string
		amounts object
		status  int
		want    string
	}{
		"francs need no conversion":   {meals, object{"amount": 1000, "currency": "CHF", "amountChf": 5}, http.StatusOK, `{"amount":1000,"currency":"CHF","amountChf":1000}`},
		"other currencies keep both":  {meals, object{"amount": 1000, "currency": "EUR", "amountChf": 933}, http.StatusOK, `{"amount":1000,"currency":"EUR","amountChf":933}`},
		"kilometres are no money":     {km, object{"amount": 1250, "currency": "CHF", "amountChf": 5}, http.StatusOK, `{"amount":1250,"currency":null,"amountChf":null}`},
		"francs missing":              {meals, object{"amount": 1000, "currency": "EUR"}, http.StatusBadRequest, ""},
		"currency missing":            {meals, object{"amount": 1000}, http.StatusBadRequest, ""},
		"unknown currency":            {meals, object{"amount": 1000, "currency": "ABC", "amountChf": 5}, http.StatusBadRequest, ""},
		"nothing spent":               {meals, object{"amount": 0, "currency": "CHF"}, http.StatusBadRequest, ""},
		"type that doesn't exist":     {"nope", object{"amount": 1000, "currency": "CHF"}, http.StatusNotFound, ""},
		"customer that doesn't exist": {meals, object{"amount": 1000, "currency": "CHF", "customerId": "nope"}, http.StatusBadRequest, ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			body := object{"customerId": customer, "typeId": tt.typeID, "date": "2099-01-31", "description": "", "companyCard": false}
			for k, v := range tt.amounts {
				body[k] = v
			}
			require.Equal(t, tt.status, s.call(anna, http.MethodPost, "/api/expenses", body, nil))
			if tt.want == "" {
				return
			}
			var list []struct {
				ID        string  `json:"id"`
				Amount    int64   `json:"amount"`
				Currency  *string `json:"currency"`
				AmountCHF *int64  `json:"amountChf"`
			}
			s.call(anna, http.MethodGet, "/api/expenses?from=2099-01-31&to=2099-01-31", nil, &list)
			require.Len(t, list, 1)
			got, _ := json.Marshal(object{"amount": list[0].Amount, "currency": list[0].Currency, "amountChf": list[0].AmountCHF})
			assert.JSONEq(t, tt.want, string(got))
			s.call(anna, http.MethodDelete, "/api/expenses/"+list[0].ID, nil, nil)
		})
	}
}

func TestKeysInAnotherCaseAreRejected(t *testing.T) {
	s := newServer(t)
	customer, meals, _, _, _ := s.seed()
	body := object{"customerId": customer, "typeId": meals, "date": "2099-07-01", "DATE": "zzz", "description": "", "amount": 100, "currency": "CHF", "companyCard": false}
	assert.Equal(t, http.StatusBadRequest, s.call(s.employee("anna"), http.MethodPost, "/api/expenses", body, nil))
}

func TestDailyBudget(t *testing.T) {
	s := newServer(t)
	add := func(user string) int {
		return s.call(s.employee(user), http.MethodPost, "/api/customers", object{"name": "Acme"}, nil)
	}
	for range 100 {
		require.Equal(t, http.StatusOK, add("anna"))
	}
	assert.Equal(t, http.StatusTooManyRequests, add("anna"))
	assert.Equal(t, http.StatusOK, add("ben"))
	assert.Equal(t, http.StatusOK, s.call(s.employee("anna"), http.MethodGet, "/api/customers", nil, nil))
}

// stalledBody tells when the server starts to read it and ends once release is closed
type stalledBody struct{ started, release chan struct{} }

func (b stalledBody) Read([]byte) (int, error) {
	b.started <- struct{}{}
	<-b.release
	return 0, io.EOF
}

func TestParallelRequestsOfOneUser(t *testing.T) {
	s := newServer(t)
	anna, ben := s.employee("anna"), s.employee("ben")
	uploads := make([]stalledBody, 4)
	for i := range uploads {
		uploads[i] = stalledBody{started: make(chan struct{}, 1), release: make(chan struct{})}
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/receipts?filename=x.jpg", uploads[i])
		req.Header.Set("Authorization", "Bearer "+anna)
		go s.handler.ServeHTTP(httptest.NewRecorder(), req)
		<-uploads[i].started
	}

	// The next request waits for one of the uploads, while other people are served
	status := make(chan int, 1)
	go func() { status <- s.call(anna, http.MethodGet, "/api/users/me", nil, nil) }()
	assert.Equal(t, http.StatusOK, s.call(ben, http.MethodGet, "/api/users/me", nil, nil))
	select {
	case <-status:
		t.Fatal("a fifth request ran at once")
	case <-time.After(100 * time.Millisecond):
	}
	close(uploads[0].release)
	assert.Equal(t, http.StatusOK, <-status)
	for _, upload := range uploads[1:] {
		close(upload.release)
	}
}

func TestUnitIsFixedOnceUsed(t *testing.T) {
	s := newServer(t)
	_, meals, km, _, _ := s.seed()
	put := func(id, unit string) int {
		return s.call(s.finance(), http.MethodPut, "/api/expense-types/"+id, object{"name": "Renamed", "unit": unit}, nil)
	}
	assert.Equal(t, http.StatusConflict, put(meals, "km"))
	assert.Equal(t, http.StatusOK, put(meals, "CHF"))
	assert.Equal(t, http.StatusOK, put(km, "CHF"))
	assert.Equal(t, http.StatusNotFound, put("nope", "CHF"))
}

func TestDeletingMovesExpenses(t *testing.T) {
	s := newServer(t)
	customer, meals, km, _, _ := s.seed()
	finance := s.finance()
	otherCustomer := s.create(finance, "/api/customers", object{"name": "Other"})
	travel := s.create(finance, "/api/expense-types", object{"name": "Travel", "unit": "CHF"})
	remove := func(path, moveTo string) int {
		return s.call(finance, http.MethodDelete, path+"?moveTo="+moveTo, nil, nil)
	}

	// Even people without expenses of their own learn which ones are used
	used := func(path string) map[string]bool {
		var list []struct {
			ID   string
			Used bool
		}
		s.call(finance, http.MethodGet, path, nil, &list)
		used := map[string]bool{}
		for _, item := range list {
			used[item.ID] = item.Used
		}
		return used
	}
	assert.Equal(t, map[string]bool{customer: true, otherCustomer: false}, used("/api/customers"))
	assert.Equal(t, map[string]bool{meals: true, km: false, travel: false}, used("/api/expense-types"))

	// Expenses need somewhere to go, which also has to fit their amounts
	for _, moveTo := range []string{"", "nope", customer} {
		assert.Equal(t, http.StatusConflict, remove("/api/customers/"+customer, moveTo), moveTo)
	}
	for _, moveTo := range []string{"", "nope", meals, km} {
		assert.Equal(t, http.StatusConflict, remove("/api/expense-types/"+meals, moveTo), moveTo)
	}

	assert.Equal(t, http.StatusNoContent, remove("/api/customers/"+customer, otherCustomer))
	assert.Equal(t, http.StatusNoContent, remove("/api/expense-types/"+meals, travel))
	var list []struct{ Customer, Type struct{ ID string } }
	s.call(finance, http.MethodGet, "/api/expenses", nil, &list)
	require.Len(t, list, 1)
	assert.Equal(t, otherCustomer, list[0].Customer.ID)
	assert.Equal(t, travel, list[0].Type.ID)

	// Nothing has to move from a type without expenses
	assert.Equal(t, http.StatusNoContent, remove("/api/expense-types/"+km, ""))
	assert.Equal(t, http.StatusNotFound, remove("/api/expense-types/"+km, ""))
	assert.Equal(t, http.StatusNotFound, remove("/api/customers/"+customer, ""))
}

func TestReceiptFiles(t *testing.T) {
	s := newServer(t)
	anna := s.employee("anna")
	for _, data := range [][]byte{[]byte("<html><script>alert(1)</script></html>"), []byte("\x89PNG\r\n\x1a\n"), {}} {
		status := s.call(anna, http.MethodPost, "/api/receipts?filename=x.jpg", data, nil)
		assert.GreaterOrEqual(t, status, 400)
		assert.Less(t, status, 500)
	}

	pdf := testutil.PDF(t, 1)
	id := s.create(anna, "/api/receipts?filename=x.pdf", pdf)
	var got []byte
	s.call(anna, http.MethodGet, "/api/receipts/"+id+"/file", nil, &got)
	assert.Equal(t, pdf, got)
}

func TestExport(t *testing.T) {
	s := newServer(t)
	customer, meals, km, _, expense := s.seed()
	ben := s.employee("ben")
	drive := s.create(ben, "/api/expenses", object{"customerId": customer, "typeId": km, "date": "2099-07-15", "description": "Drive", "amount": 1250, "companyCard": false})
	pdf := testutil.PDF(t, 1)
	hotel := s.create(ben, "/api/expenses", object{
		"customerId": customer, "typeId": meals, "date": "2099-07-31", "description": "Hotel", "amount": 20000, "currency": "CHF", "companyCard": false,
		"receiptId": s.create(ben, "/api/receipts?filename=hotel.pdf", pdf),
	})
	s.create(ben, "/api/expenses", object{"customerId": customer, "typeId": km, "date": "2099-08-01", "description": "Next month", "amount": 100, "companyCard": false})

	export := func(token string) map[string][]byte {
		var data []byte
		require.Equal(t, http.StatusOK, s.call(token, http.MethodGet, "/api/export?from=2099-07-01&to=2099-07-31", nil, &data))
		archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		require.NoError(t, err)
		files := map[string][]byte{}
		for _, f := range archive.File {
			r, err := f.Open()
			require.NoError(t, err)
			files[f.Name], err = io.ReadAll(r)
			require.NoError(t, err)
		}
		return files
	}
	rows := func(files map[string][]byte) [][]string {
		book, err := excelize.OpenReader(bytes.NewReader(files["processed_expenses_2099-07.xlsx"]))
		require.NoError(t, err)
		rows, err := book.GetRows("Sheet1")
		require.NoError(t, err)
		return rows
	}

	// Finance gets everyone's expenses of the period, with the photo turned into a PDF and the PDF as it was
	files := export(s.finance())
	photo, document := "0000_1.7.2099_"+expense+".pdf", "0002_31.7.2099_"+hotel+".pdf"
	require.Len(t, files, 3)
	conf, err := api.LoadConfiguration(api.ConfigurationOptions{Mode: api.ConfigurationModeStateless})
	require.NoError(t, err)
	assert.NoError(t, api.Validate(t.Context(), bytes.NewReader(files["receipts/"+photo]), conf, nil))
	assert.Equal(t, pdf, files["receipts/"+document])
	assert.Equal(t, [][]string{
		{"PDF Index", "ID", "Date", "Customer", "User", "Picture", "Type", "Description", "Amount", "Company Card", "Receipt Status", "File Type", "Original Amount", "Currency", "Amount CHF"},
		{"0", expense, "1.7.2099", "Acme", "anna", photo, "Meals", "Lunch", "42.81 CHF", "Yes", "Available", "image", "45.90", "EUR", "42.81"},
		{"1", drive, "15.7.2099", "Acme", "ben", "", "Car", "Drive", "12.50 km", "No", "Missing"},
		{"2", hotel, "31.7.2099", "Acme", "ben", document, "Meals", "Hotel", "200.00 CHF", "No", "Available", "pdf", "200.00", "CHF", "200.00"},
	}, rows(files))

	// Employees only get their own
	assert.Len(t, rows(export(ben)), 3)
}
