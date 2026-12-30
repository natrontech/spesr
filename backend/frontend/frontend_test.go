package frontend

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
)

func TestServeAsset(t *testing.T) {
	root := fstest.MapFS{"app.js": {Data: []byte("plain")}, "app.js.br": {Data: []byte("small")}}
	for accept, want := range map[string]string{"": "plain", "br": "small"} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/app.js", nil)
		req.Header.Set("Accept-Encoding", accept)
		rec := httptest.NewRecorder()
		assert.True(t, serveAsset(rec, req, root, "app.js"))
		assert.Equal(t, want, rec.Body.String())
		assert.Equal(t, accept, rec.Header().Get("Content-Encoding"))
		assert.Equal(t, "text/javascript; charset=utf-8", rec.Header().Get("Content-Type"))
	}
}
