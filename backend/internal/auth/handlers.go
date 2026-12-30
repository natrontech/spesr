package auth

import (
	"context"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/natrontech/spesr/backend/internal/httpserver"
)

// ClientConfig is what the frontend has to know before anyone is signed in
type ClientConfig struct {
	Authority     string `json:"authority" doc:"The issuer to sign in with"`
	ClientID      string `json:"clientId"`
	Scope         string `json:"scope" doc:"The scopes to request, which get a token for this API"`
	GraphURL      string `json:"graphUrl" doc:"The origin of Microsoft Graph, which has the profile pictures"`
	ReadsReceipts bool   `json:"readsReceipts" doc:"Whether an AI provider is configured that reads receipts"`
}

type User struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	ObjectID string `json:"objectId" doc:"The ID in Entra, which Microsoft Graph has the profile picture under"`
}

type CurrentUser struct {
	User
	Finance bool `json:"finance" doc:"Whether the user sees everyone's expenses, manages the expense types, deletes customers and connects bexio"`
}

// RegisterRoutes mounts the sign-in configuration and the user endpoints
func (s *Service) RegisterRoutes(api huma.API) {
	httpserver.Register(api, huma.Operation{OperationID: "get-config", Method: http.MethodGet, Path: "/api/config"}, nil, s.getConfig)
	httpserver.Register(api, huma.Operation{OperationID: "get-current-user", Method: http.MethodGet, Path: "/api/users/me"}, s.SignedIn(), s.getCurrentUser)
	httpserver.Register(api, huma.Operation{OperationID: "list-users", Method: http.MethodGet, Path: "/api/users"}, s.Finance(), s.listUsers)
}

func (s *Service) getConfig(context.Context, *struct{}) (*struct{ Body ClientConfig }, error) {
	return &struct{ Body ClientConfig }{ClientConfig{
		Authority: s.cfg.EntraAuthority,
		ClientID:  s.cfg.EntraClientID,
		// offline_access brings the refresh token, without which the browser would have to renew in an iframe that third-party cookie rules block
		Scope:         "openid profile email offline_access api://" + s.cfg.EntraClientID + "/" + scopeUser,
		GraphURL:      s.cfg.GraphURL,
		ReadsReceipts: s.cfg.AIProvider != "",
	}}, nil
}

func (s *Service) getCurrentUser(ctx context.Context, _ *struct{}) (*struct{ Body CurrentUser }, error) {
	p := From(ctx)
	return &struct{ Body CurrentUser }{CurrentUser{User: User{ID: p.UserID, Name: p.Name, Email: p.Email, ObjectID: p.ObjectID}, Finance: p.Finance}}, nil
}

func (s *Service) listUsers(ctx context.Context, _ *struct{}) (*struct{ Body []User }, error) {
	rows, err := s.queries.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	users := make([]User, len(rows))
	for i, u := range rows {
		users[i] = User{ID: u.ID, Name: u.Name, Email: u.Email, ObjectID: u.EntraObjectID}
	}
	return &struct{ Body []User }{users}, nil
}
