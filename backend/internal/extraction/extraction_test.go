package extraction

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"testing"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/natrontech/spesr/backend/internal/config"
	"github.com/natrontech/spesr/backend/internal/expensetypes"
	"github.com/natrontech/spesr/backend/internal/receipts"
	"github.com/natrontech/spesr/backend/internal/testutil"
)

var types = []expensetypes.ListedExpenseType{
	{ExpenseType: expensetypes.ExpenseType{ID: "meals", Name: "Meals", Unit: "CHF"}},
	{ExpenseType: expensetypes.ExpenseType{ID: "km", Name: "Kilometre", Unit: "km"}},
}

const goodAnswer = `{"is_receipt":true,"date":"2026-07-01","amount":45.9,"currency":"EUR","expense_type":"Meals","description":"Lunch"}`

func TestSuggestionDropsWhatMakesNoSense(t *testing.T) {
	tomorrow := time.Now().AddDate(0, 0, 3).Format(time.DateOnly)
	tests := map[string]struct {
		answer string
		want   Suggestion
	}{
		"complete":      {goodAnswer, Suggestion{Date: new("2026-07-01"), Amount: new(int64(4590)), Currency: new("EUR"), TypeID: new("meals"), Description: new("Lunch")}},
		"nothing read":  {`{"date":null,"amount":null,"currency":null,"expense_type":null,"description":null}`, Suggestion{}},
		"future date":   {`{"date":"` + tomorrow + `"}`, Suggestion{}},
		"invalid date":  {`{"date":"31.02.2026"}`, Suggestion{}},
		"no currency":   {`{"currency":"Fr."}`, Suggestion{}},
		"unknown type":  {`{"expense_type":"Weapons"}`, Suggestion{}},
		"kilometres":    {`{"expense_type":"Kilometre"}`, Suggestion{}},
		"credit note":   {`{"amount":-12.5}`, Suggestion{}},
		"rounds":        {`{"amount":19.99}`, Suggestion{Amount: new(int64(1999))}},
		"blank details": {`{"description":" "}`, Suggestion{}},
		"null as text":  {`{"description":"null"}`, Suggestion{}},
		"no receipt":    {`{"is_receipt":false,"date":"2020-01-29","amount":42.5,"currency":"CHF","expense_type":"Meals","description":"Lunch"}`, Suggestion{}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			a := answer{IsReceipt: true}
			require.NoError(t, json.Unmarshal([]byte(tt.answer), &a))
			assert.Equal(t, tt.want, a.suggestion(map[string]string{"Meals": "meals"}))
		})
	}
}

func TestProviders(t *testing.T) {
	var status int
	var body, request string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		request = string(data)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	claudeBody := func(stop, text string) string {
		data, _ := json.Marshal(map[string]any{"type": "message", "role": "assistant", "stop_reason": stop, "content": []any{map[string]any{"type": "text", "text": text}}})
		return string(data)
	}
	openAIBody := func(finish, text string) string {
		data, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"finish_reason": finish, "message": map[string]any{"content": text}}}})
		return string(data)
	}
	providers := []struct {
		provider, finished, cutOff string
		body                       func(stop, text string) string
	}{
		{config.AIProviderAnthropic, "end_turn", "max_tokens", claudeBody},
		{config.AIProviderOpenAI, "stop", "length", openAIBody},
	}
	for _, p := range providers {
		t.Run(p.provider, func(t *testing.T) {
			s := New(&config.Config{AIProvider: p.provider, AIBaseURL: srv.URL, AIModel: "m", AIAPIKey: "k"}, nil, nil)
			suggest := func(stop, text string) (Suggestion, error) {
				status, body = http.StatusOK, p.body(stop, text)
				return s.suggest(t.Context(), receipts.TypeJPEG, testutil.JPEG(t), types)
			}

			got, err := suggest(p.finished, goodAnswer)
			require.NoError(t, err)
			assert.Equal(t, new("meals"), got.TypeID)
			assert.Contains(t, request, "Meals")
			assert.Contains(t, request, `"properties":{"is_receipt"`, "the model has to decide this before it reads any values")
			assert.NotContains(t, request, "Kilometre", "a receipt is never about kilometres")

			_, err = suggest(p.cutOff, `{"date":"2026-07-01","am`)
			assert.Error(t, err)
			_, err = suggest(p.finished, "I can't read this")
			assert.Error(t, err)
			_, err = suggest(p.finished, `{"amount":"a lot"}`)
			assert.Error(t, err)

			status, body = http.StatusBadRequest, `{"error":"no"}`
			_, err = s.suggest(t.Context(), receipts.TypeJPEG, testutil.JPEG(t), types)
			assert.Error(t, err)
		})
	}
}

func TestClaudeGetsOnlyTheFirstPages(t *testing.T) {
	if _, err := exec.LookPath("pdftocairo"); err != nil {
		t.Skip("pdftocairo isn't installed")
	}
	var request struct {
		Messages []struct {
			Content []struct {
				Source struct {
					Data []byte `json:"data"`
				} `json:"source"`
			} `json:"content"`
		} `json:"messages"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	claude := newAnthropic(&config.Config{AIBaseURL: srv.URL, AIModel: "m", AIAPIKey: "k"})
	_, _, err := claude.extract(t.Context(), "", receipts.TypePDF, testutil.PDF(t, 4), schema(nil))
	require.Error(t, err)
	require.Len(t, request.Messages, 1)
	conf, err := api.LoadConfiguration(api.ConfigurationOptions{Mode: api.ConfigurationModeStateless})
	require.NoError(t, err)
	pages, err := api.PageCount(t.Context(), bytes.NewReader(request.Messages[0].Content[0].Source.Data), conf)
	require.NoError(t, err)
	assert.Equal(t, 3, pages)
}

func TestPDFPages(t *testing.T) {
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		t.Skip("pdftoppm isn't installed")
	}
	pages, err := pdfPages(t.Context(), testutil.PDF(t, 4))
	require.NoError(t, err)
	require.Len(t, pages, 3)
	assert.Equal(t, receipts.TypeJPEG, http.DetectContentType(pages[0]))
}
