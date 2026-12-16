package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/modelcontextprotocol/registry/internal/api"
	v0 "github.com/modelcontextprotocol/registry/internal/api/handlers/v0"
	"github.com/modelcontextprotocol/registry/internal/config"
	"github.com/modelcontextprotocol/registry/internal/telemetry"
)

// Guards the server card icon feature (#1586): server.json icons are required
// to be HTTPS, so the UI response policy must allow HTTPS image sources.
func TestUIResponsePolicyAllowsHTTPSIcons(t *testing.T) {
	cfg := &config.Config{JWTPrivateKey: strings.Repeat("ab", 32)}
	shutdown, metrics, err := telemetry.InitMetrics("test")
	require.NoError(t, err)
	defer func() { _ = shutdown(t.Context()) }()

	srv := api.NewServer(cfg, nil, metrics, &v0.VersionBody{}, unusedNamespaceBlockStore{}, nil)

	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), "isSafeIconSrc", "served page should include the icon renderer")

	csp := w.Header().Get("Content-Security-Policy")
	var imgSrc []string
	for _, directive := range strings.Split(csp, ";") {
		fields := strings.Fields(directive)
		if len(fields) > 0 && fields[0] == "img-src" {
			imgSrc = fields[1:]
		}
	}
	require.NotEmpty(t, imgSrc, "UI response must set an img-src directive")
	require.Contains(t, imgSrc, "https:", "img-src must allow HTTPS icon sources")
}
