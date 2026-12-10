package downloader

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// RequestOption holds per-request settings shared by every request a download makes.
type RequestOption struct {
	Cookies   string
	Headers   []string
	UserAgent string
}

// newRequest builds a GET request with cookies, custom headers and user agent applied.
func newRequest(ctx context.Context, url string, opt RequestOption) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	if opt.Cookies != "" {
		req.Header.Set("Cookie", opt.Cookies)
	}
	for _, h := range opt.Headers {
		headerParts := strings.SplitN(h, ":", 2)
		if len(headerParts) != 2 {
			return nil, fmt.Errorf("invalid header format: %q (expected \"Key: Value\")", h)
		}
		req.Header.Set(strings.TrimSpace(headerParts[0]), strings.TrimSpace(headerParts[1]))
	}
	if opt.UserAgent != "" {
		req.Header.Set("User-Agent", opt.UserAgent)
	}
	return req, nil
}

// newClient returns an HTTP client that reports redirects to a login page as an
// error instead of following them (following them yields a confusing 4xx).
func newClient(transport http.RoundTripper) *http.Client {
	return &http.Client{
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if isLoginURL(req.URL.Host, req.URL.Path) {
				return fmt.Errorf("server redirected to a login page (%s): this URL requires authentication; "+
					"pass your browser cookies with --cookie \"...\"", req.URL.Host)
			}
			if len(via) >= 10 {
				return fmt.Errorf("stopped after 10 redirects")
			}
			return nil
		},
	}
}

func isLoginURL(host, path string) bool {
	host = strings.ToLower(host)
	path = strings.ToLower(path)
	return host == "accounts.google.com" ||
		strings.Contains(path, "/login") ||
		strings.Contains(path, "/signin") ||
		strings.Contains(path, "servicelogin")
}

// statusError formats a non-success HTTP status with a hint for auth failures.
func statusError(code int) error {
	switch code {
	case http.StatusUnauthorized, http.StatusForbidden:
		return fmt.Errorf("server returned status code %d: access denied; the URL may require authentication (--cookie / --header)", code)
	default:
		return fmt.Errorf("server returned status code %d", code)
	}
}
