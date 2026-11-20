package tunnel

import (
	"net/http"
	"net/url"
	"path"
	"strings"
)

// RewriteLocationHeader normalizes upstream HTTP redirect Location headers:
//  1. If the upstream returned an absolute URL containing an internal hostname (localhost, 127.0.0.1,
//     container DNS name, or the resolved upstream host), rewrites scheme to https and host to publicHost.
//  2. If stripPrefix was enabled and the redirect is a relative path that was stripped, re-prefixes it
//     so the visitor's next request routes back to the matching service.
func RewriteLocationHeader(loc string, publicHost, upstreamBase, pathPrefix string, stripPrefix bool) string {
	if loc == "" || publicHost == "" {
		return loc
	}

	u, err := url.Parse(loc)
	if err != nil {
		return loc
	}

	upstreamParsed, _ := url.Parse(upstreamBase)
	upstreamHost := ""
	if upstreamParsed != nil {
		upstreamHost = upstreamParsed.Host
	}

	// 1. Absolute redirect URL
	if u.Host != "" {
		h := strings.ToLower(u.Hostname())
		isInternal := h == "localhost" || h == "127.0.0.1" || h == "0.0.0.0" || h == "::1" ||
			h == "host.docker.internal" || strings.HasSuffix(h, ".internal") || strings.HasSuffix(h, ".local") ||
			(upstreamHost != "" && (strings.EqualFold(u.Host, upstreamHost) || strings.EqualFold(h, upstreamParsed.Hostname())))

		if isInternal {
			u.Scheme = "https"
			u.Host = publicHost
			if stripPrefix && pathPrefix != "" && pathPrefix != "/" && !strings.HasPrefix(u.Path, pathPrefix) {
				u.Path = path.Clean(pathPrefix + "/" + strings.TrimPrefix(u.Path, "/"))
			}
			return u.String()
		}
		return loc
	}

	// 2. Relative redirect URL under stripped prefix
	if stripPrefix && pathPrefix != "" && pathPrefix != "/" && strings.HasPrefix(u.Path, "/") && !strings.HasPrefix(u.Path, pathPrefix) {
		u.Path = path.Clean(pathPrefix + "/" + strings.TrimPrefix(u.Path, "/"))
		return u.String()
	}

	return loc
}

// SanitizeSetCookieHeaders normalizes Set-Cookie headers returned by upstream services:
// If Domain attribute is set to localhost, 127.0.0.1, or an internal container domain, strips or rewrites
// the Domain attribute so the visitor's browser accepts and retains the cookie for publicHost.
func SanitizeSetCookieHeaders(headers http.Header, publicHost string) {
	cookies := headers.Values("Set-Cookie")
	if len(cookies) == 0 {
		return
	}

	headers.Del("Set-Cookie")
	for _, cookie := range cookies {
		parts := strings.Split(cookie, ";")
		var newParts []string
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			lower := strings.ToLower(trimmed)
			if strings.HasPrefix(lower, "domain=") {
				domainVal := strings.TrimPrefix(trimmed, trimmed[:7])
				domainVal = strings.TrimPrefix(domainVal, ".")
				dLower := strings.ToLower(domainVal)
				if dLower == "localhost" || dLower == "127.0.0.1" || strings.HasSuffix(dLower, ".internal") || strings.HasSuffix(dLower, ".local") {
					// Drop internal domain so the cookie binds to the visitor's public origin
					continue
				}
			}
			newParts = append(newParts, part)
		}
		headers.Add("Set-Cookie", strings.Join(newParts, "; "))
	}
}
