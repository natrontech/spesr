// Package rates gets the daily exchange rates the Swiss customs office publishes
package rates

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/natrontech/spesr/backend/internal/apperror"
	"github.com/natrontech/spesr/backend/internal/auth"
	"github.com/natrontech/spesr/backend/internal/httpserver"
)

type Rate struct {
	Currency string  `json:"currency" doc:"ISO 4217 code"`
	Units    int64   `json:"units" doc:"How many units of the currency the rate is for, like 100 for JPY"`
	CHF      float64 `json:"chf" doc:"What that many units cost in Swiss francs"`
}

// Rates are the rates of one day, which is an earlier one than asked for on weekends and holidays
type Rates struct {
	Date  string `json:"date" format:"date" doc:"The day the rates were published"`
	Rates []Rate `json:"rates"`
}

type Service struct {
	url    string
	client *http.Client
}

// New reads the rates from the feed at url
func New(url string) *Service {
	return &Service{url: url, client: &http.Client{Timeout: 10 * time.Second}}
}

func (s *Service) RegisterRoutes(api huma.API, authn *auth.Service) {
	httpserver.Register(api, huma.Operation{OperationID: "get-rates", Method: http.MethodGet, Path: "/api/rates/{date}"}, authn.SignedIn(), s.get)
}

func (s *Service) get(ctx context.Context, in *struct {
	Date string `path:"date" format:"date"`
}) (*struct{ Body Rates }, error) {
	rates, err := s.fetch(ctx, in.Date)
	if err != nil {
		return nil, apperror.Unavailable(err, "The exchange rates are unavailable")
	}
	return &struct{ Body Rates }{rates}, nil
}

// maxFeedSize is far more than the few kilobytes a day of rates has
const maxFeedSize = 1 << 20

// feed is the part of the customs office's XML Spesr reads
type feed struct {
	Date  string `xml:"datum"`
	Rates []struct {
		// Currency is the unit count and the code, like "100 JPY"
		Currency string  `xml:"waehrung"`
		CHF      float64 `xml:"kurs"`
	} `xml:"devise"`
}

func (s *Service) fetch(ctx context.Context, date string) (Rates, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url+"?d="+strings.ReplaceAll(date, "-", ""), nil)
	if err != nil {
		return Rates{}, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return Rates{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return Rates{}, fmt.Errorf("the feed answered %d", resp.StatusCode)
	}

	var f feed
	err = xml.NewDecoder(io.LimitReader(resp.Body, maxFeedSize)).Decode(&f)
	if err != nil {
		return Rates{}, fmt.Errorf("failed to read the feed: %w", err)
	}
	published, err := time.Parse("02.01.2006", f.Date)
	if err != nil {
		return Rates{}, fmt.Errorf("the feed has an invalid date: %w", err)
	}

	rates := Rates{Date: published.Format(time.DateOnly), Rates: make([]Rate, len(f.Rates))}
	for i, r := range f.Rates {
		rate := Rate{CHF: r.CHF}
		_, err := fmt.Sscanf(r.Currency, "%d %3s", &rate.Units, &rate.Currency)
		if err != nil {
			return Rates{}, fmt.Errorf("the feed has an invalid currency %q: %w", r.Currency, err)
		}
		rates.Rates[i] = rate
	}
	return rates, nil
}
