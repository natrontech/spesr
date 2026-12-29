package rates

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFetch(t *testing.T) {
	var body string
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		if body == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	s := New(srv.URL)

	body = `<?xml version="1.0" encoding="UTF-8"?>
<wechselkurse xmlns="https://www.backend-rates.bazg.admin.ch/xmldaily">
  <datum>24.12.2026</datum>
  <devise code="eur"><land_en>Euro Member</land_en><waehrung>1 EUR</waehrung><kurs>0.93276</kurs></devise>
  <devise code="jpy"><land_en>Japan</land_en><waehrung>100 JPY</waehrung><kurs>0.55012</kurs></devise>
  <devise code="vnd"><land_en>Vietnam</land_en><waehrung>10000 VND</waehrung><kurs>0.3312</kurs></devise>
</wechselkurse>`
	rates, err := s.fetch(t.Context(), "2026-12-26")
	require.NoError(t, err)
	assert.Equal(t, "d=20261226", query)
	assert.Equal(t, Rates{Date: "2026-12-24", Rates: []Rate{
		{Currency: "EUR", Units: 1, CHF: 0.93276}, {Currency: "JPY", Units: 100, CHF: 0.55012}, {Currency: "VND", Units: 10000, CHF: 0.3312},
	}}, rates)

	// A day without rates and an answer in another format must not pass as rates
	body = ""
	_, err = s.fetch(t.Context(), "1900-01-01")
	assert.Error(t, err)
	body = `<html><body>Maintenance</body></html>`
	_, err = s.fetch(t.Context(), "2026-12-26")
	assert.Error(t, err)
}
