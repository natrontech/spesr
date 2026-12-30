package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	const tenant = "11111111-2222-3333-4444-555555555555"
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{name: "minimal"},
		{name: "tenant domain", env: map[string]string{"ENTRA_TENANT_ID": "contoso.com"}, wantErr: "GUID"},
		{name: "unknown provider", env: map[string]string{"AI_PROVIDER": "gemini"}, wantErr: "unknown AI_PROVIDER"},
		{name: "provider without key", env: map[string]string{"AI_PROVIDER": "anthropic"}, wantErr: "AI_API_KEY"},
		{name: "OpenAI without model", env: map[string]string{"AI_PROVIDER": "openai", "AI_API_KEY": "k", "AI_BASE_URL": "https://ai.test/v1"}, wantErr: "AI_MODEL"},
		{name: "bexio without group", env: map[string]string{"BEXIO_CLIENT_ID": "c", "BEXIO_CLIENT_SECRET": "s"}, wantErr: "BEXIO_CONTACT_GROUP_ID"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ENTRA_TENANT_ID", tenant)
			t.Setenv("ENTRA_CLIENT_ID", "client")
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			cfg, err := Load()
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, "https://login.microsoftonline.com/"+tenant+"/v2.0", cfg.EntraAuthority)
		})
	}
}
