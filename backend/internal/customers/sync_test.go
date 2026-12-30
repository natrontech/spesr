package customers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/natrontech/spesr/backend/internal/config"
	"github.com/natrontech/spesr/backend/internal/customers/customersdb"
	"github.com/natrontech/spesr/backend/internal/database"
)

type object = map[string]any

func TestSync(t *testing.T) {
	db, err := database.Open(t.Context(), filepath.Join(t.TempDir(), "spesr.db"))
	require.NoError(t, err)
	defer db.Close()

	// The stand-in for bexio takes each refresh token only once, like the real one
	var contacts []object
	refreshToken := "first"
	mux := http.NewServeMux()
	mux.HandleFunc("/protocol/openid-connect/token", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.FormValue("refresh_token") != refreshToken {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(object{"error": "invalid_grant"})
			return
		}
		refreshToken += "+"
		_ = json.NewEncoder(w).Encode(object{"access_token": "access", "token_type": "Bearer", "refresh_token": refreshToken})
	})
	mux.HandleFunc("/2.0/contact", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer access", r.Header.Get("Authorization"))
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		_ = json.NewEncoder(w).Encode(contacts[min(offset, len(contacts)):min(offset+limit, len(contacts))])
	})
	bexio := httptest.NewServer(mux)
	defer bexio.Close()
	s := New(&config.Config{BexioClientID: "client", BexioContactGroupID: 2, BexioURL: bexio.URL, BexioAuthority: bexio.URL}, db)

	// Nothing happens before somebody connects bexio
	require.NoError(t, s.sync(t.Context()))
	require.NoError(t, s.queries.SaveBexioConnection(t.Context(), customersdb.SaveBexioConnectionParams{RefreshToken: refreshToken}))

	// list returns the customers by name
	list := func() map[string]Customer {
		rows, err := s.queries.ListCustomers(t.Context(), "")
		require.NoError(t, err)
		customers := map[string]Customer{}
		for _, r := range rows {
			customers[r.Customer.Name] = s.customer(r.Customer)
		}
		return customers
	}

	// Only the customer whose name is in bexio is taken over, and the other one stays as it is
	for id, name := range map[string]string{"acme": "ACME ag", "own": "Own"} {
		_, err := s.queries.CreateCustomer(t.Context(), customersdb.CreateCustomerParams{ID: id, Name: name})
		require.NoError(t, err)
	}
	contacts = []object{
		{"id": 1, "contact_type_id": 1, "name_1": "Acme AG", "name_2": nil, "contact_group_ids": "1,2"},
		{"id": 2, "contact_type_id": 1, "name_1": "Supplier", "name_2": nil, "contact_group_ids": "12"},
		{"id": 3, "contact_type_id": 1, "name_1": "Without group", "name_2": nil, "contact_group_ids": nil},
	}
	for id := 4; len(contacts) < contactsPerPage; id++ {
		contacts = append(contacts, object{"id": id, "contact_type_id": 1, "name_1": "Other", "name_2": "", "contact_group_ids": "3"})
	}
	contacts = append(contacts, object{"id": 9000, "contact_type_id": 2, "name_1": "Muster", "name_2": "Anna", "contact_group_ids": "2"})
	require.NoError(t, s.sync(t.Context()))
	customers := list()
	assert.Len(t, customers, 3)
	assert.Equal(t, Customer{ID: "acme", Name: "Acme AG", FromBexio: true}, customers["Acme AG"])
	assert.True(t, customers["Anna Muster"].FromBexio)
	assert.Equal(t, Customer{ID: "own", Name: "Own"}, customers["Own"])

	// A renamed contact keeps its customer, and one that is gone from bexio leaves its customer behind
	contacts = []object{{"id": 1, "contact_type_id": 1, "name_1": "Acme", "name_2": "Holding", "contact_group_ids": "2"}}
	require.NoError(t, s.sync(t.Context()))
	customers = list()
	assert.Len(t, customers, 3)
	assert.Equal(t, Customer{ID: "acme", Name: "Acme Holding", FromBexio: true}, customers["Acme Holding"])
	assert.False(t, customers["Anna Muster"].FromBexio)

	// An empty group changes nothing
	contacts = []object{}
	require.Error(t, s.sync(t.Context()))
	assert.True(t, list()["Acme Holding"].FromBexio)

	// A failed sync keeps the connection, and one that bexio ended is forgotten, so finance can connect it again
	_, err = s.queries.GetBexioConnection(t.Context())
	require.NoError(t, err)
	refreshToken = "revoked"
	require.Error(t, s.sync(t.Context()))
	_, err = s.queries.GetBexioConnection(t.Context())
	assert.ErrorIs(t, err, sql.ErrNoRows)
}
