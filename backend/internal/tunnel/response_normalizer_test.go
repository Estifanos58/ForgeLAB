package tunnel

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRewriteLocationHeader(t *testing.T) {
	publicHost := "share-abc123.preview.forgelab.dev"
	upstreamBase := "http://api:8080"

	testCases := []struct {
		name        string
		loc         string
		pathPrefix  string
		stripPrefix bool
		expected    string
	}{
		{
			name:        "internal localhost rewritten to public host",
			loc:         "http://127.0.0.1:8080/dashboard",
			pathPrefix:  "/",
			stripPrefix: false,
			expected:    "https://share-abc123.preview.forgelab.dev/dashboard",
		},
		{
			name:        "internal docker dns rewritten to public host",
			loc:         "http://api:8080/auth/callback?code=xyz",
			pathPrefix:  "/",
			stripPrefix: false,
			expected:    "https://share-abc123.preview.forgelab.dev/auth/callback?code=xyz",
		},
		{
			name:        "external redirect preserved untouched",
			loc:         "https://accounts.google.com/o/oauth2/v2/auth",
			pathPrefix:  "/",
			stripPrefix: false,
			expected:    "https://accounts.google.com/o/oauth2/v2/auth",
		},
		{
			name:        "relative redirect under stripped prefix re-prefixed",
			loc:         "/dashboard",
			pathPrefix:  "/api",
			stripPrefix: true,
			expected:    "/api/dashboard",
		},
		{
			name:        "internal absolute redirect under stripped prefix re-prefixed and rewritten",
			loc:         "http://127.0.0.1:8080/login",
			pathPrefix:  "/api",
			stripPrefix: true,
			expected:    "https://share-abc123.preview.forgelab.dev/api/login",
		},
		{
			name:        "empty location handled safely",
			loc:         "",
			pathPrefix:  "/",
			stripPrefix: false,
			expected:    "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := RewriteLocationHeader(tc.loc, publicHost, upstreamBase, tc.pathPrefix, tc.stripPrefix)
			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestSanitizeSetCookieHeaders(t *testing.T) {
	publicHost := "share-abc123.preview.forgelab.dev"

	h := http.Header{}
	h.Add("Set-Cookie", "session=token123; Domain=localhost; Path=/; HttpOnly")
	h.Add("Set-Cookie", "theme=dark; Domain=127.0.0.1; Path=/")
	h.Add("Set-Cookie", "visitor=anon; Path=/; Secure")

	SanitizeSetCookieHeaders(h, publicHost)

	cookies := h.Values("Set-Cookie")
	assert.Len(t, cookies, 3)

	assert.NotContains(t, cookies[0], "Domain=localhost")
	assert.Contains(t, cookies[0], "session=token123")
	assert.Contains(t, cookies[0], "HttpOnly")

	assert.NotContains(t, cookies[1], "Domain=127.0.0.1")
	assert.Contains(t, cookies[1], "theme=dark")

	assert.Contains(t, cookies[2], "visitor=anon")
}
