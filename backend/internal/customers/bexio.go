package customers

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/oauth2"

	"github.com/natrontech/spesr/backend/internal/apperror"
	"github.com/natrontech/spesr/backend/internal/config"
)

var bexioClient = &http.Client{Timeout: time.Minute}

// withBexioClient makes the OAuth library use bexioClient, since its own client has no timeout
func withBexioClient(ctx context.Context) context.Context {
	return context.WithValue(ctx, oauth2.HTTPClient, bexioClient)
}

func newOAuth(cfg *config.Config) oauth2.Config {
	return oauth2.Config{
		ClientID:     cfg.BexioClientID,
		ClientSecret: cfg.BexioClientSecret,
		Endpoint: oauth2.Endpoint{
			AuthURL:   cfg.BexioAuthority + "/protocol/openid-connect/auth",
			TokenURL:  cfg.BexioAuthority + "/protocol/openid-connect/token",
			AuthStyle: oauth2.AuthStyleInHeader,
		},
		// offline_access keeps the connection alive after the person signs out of bexio
		Scopes: []string{"openid", "offline_access", "contact_show"},
	}
}

type BexioStatus struct {
	Enabled  bool       `json:"enabled" doc:"Whether Spesr is set up to sync customers from bexio"`
	SyncedAt *time.Time `json:"syncedAt,omitempty" doc:"When the customers were last synced, which is missing while bexio isn't connected"`
}

func (s *Service) getBexio(ctx context.Context, _ *struct{}) (*struct{ Body BexioStatus }, error) {
	status := BexioStatus{Enabled: s.cfg.BexioClientID != ""}
	connection, err := s.queries.GetBexioConnection(ctx)
	if err == nil {
		status.SyncedAt = new(time.UnixMilli(connection.SyncedAt))
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("failed to load the bexio connection: %w", err)
	}
	return &struct{ Body BexioStatus }{status}, nil
}

type BexioSignIn struct {
	URL      string `json:"url" doc:"Where to sign in to bexio"`
	State    string `json:"state" doc:"What bexio has to send back with the code"`
	Verifier string `json:"verifier" doc:"The PKCE verifier to finish the sign-in with"`
}

// startBexioSignIn leaves the state and the verifier with the browser, so a code from a sign-in somebody else started is worthless there
func (s *Service) startBexioSignIn(_ context.Context, in *struct {
	Body struct {
		RedirectURI string `json:"redirectUri"`
	}
}) (*struct{ Body BexioSignIn }, error) {
	state, verifier := rand.Text(), oauth2.GenerateVerifier()
	url := s.oauth.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("redirect_uri", in.Body.RedirectURI))
	return &struct{ Body BexioSignIn }{BexioSignIn{URL: url, State: state, Verifier: verifier}}, nil
}

// connectBexio finishes the sign-in and only keeps the connection when it can sync the customers
func (s *Service) connectBexio(ctx context.Context, in *struct {
	Body struct {
		Code        string `json:"code"`
		Verifier    string `json:"verifier"`
		RedirectURI string `json:"redirectUri"`
	}
}) (*struct{}, error) {
	// A sync that runs at the same time would save its old connection over the new one
	s.syncing.Lock()
	defer s.syncing.Unlock()

	token, err := s.oauth.Exchange(withBexioClient(ctx), in.Body.Code, oauth2.VerifierOption(in.Body.Verifier), oauth2.SetAuthURLParam("redirect_uri", in.Body.RedirectURI))
	if err != nil {
		return nil, apperror.Unavailable(err, "bexio didn't accept the sign-in")
	}
	err = s.takeOver(ctx, token)
	if err != nil {
		return nil, apperror.Unavailable(err, "The customers couldn't be synced, so check that your bexio account can see contacts and that the contact group has some")
	}
	return nil, nil
}

// contactsPerPage is the most bexio returns at once
const contactsPerPage = 2000

// contactTypePerson is a person in bexio, while every other contact is a company
const contactTypePerson = 2

type contact struct {
	ID     *int64 `json:"id"`
	TypeID int    `json:"contact_type_id"`
	// Name1 is the name of a company or the last name of a person
	Name1 string `json:"name_1"`
	// Name2 is the addition to a company's name or the first name of a person
	Name2 string `json:"name_2"`
	// GroupIDs are separated by commas
	GroupIDs string `json:"contact_group_ids"`
}

func (c contact) name() string {
	if c.TypeID == contactTypePerson {
		return strings.TrimSpace(c.Name2 + " " + c.Name1)
	}
	return strings.TrimSpace(c.Name1 + " " + c.Name2)
}

// fetchContacts returns the contacts of the configured group, without the archived ones
func (s *Service) fetchContacts(ctx context.Context, token *oauth2.Token) ([]contact, error) {
	groupID := strconv.Itoa(s.cfg.BexioContactGroupID)
	contacts := []contact{}
	for offset := 0; ; offset += contactsPerPage {
		page, err := s.fetchPage(ctx, token, offset)
		if err != nil {
			return nil, err
		}
		for _, c := range page {
			if slices.Contains(strings.Split(c.GroupIDs, ","), groupID) {
				contacts = append(contacts, c)
			}
		}
		if len(page) < contactsPerPage {
			return contacts, nil
		}
	}
}

func (s *Service) fetchPage(ctx context.Context, token *oauth2.Token, offset int) ([]contact, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/2.0/contact?limit=%d&offset=%d", s.cfg.BexioURL, contactsPerPage, offset), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	token.SetAuthHeader(req)
	resp, err := bexioClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bexio answered %d", resp.StatusCode)
	}

	var page []contact
	err = json.NewDecoder(resp.Body).Decode(&page)
	if err != nil {
		return nil, fmt.Errorf("failed to read the contacts: %w", err)
	}
	return page, nil
}
