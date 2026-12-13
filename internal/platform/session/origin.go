package session

import (
	"errors"
	"net/url"
	"strings"
)

const (
	schemeHTTP  = "http"
	schemeHTTPS = "https"
)

var errPublicURL = errors.New("session: the public URL (AUTH_URL) must be an absolute http or https URL without credentials")

// originOf is "scheme://host[:port]" of the public URL as browsers compute
// it: lower case, without the default port.
func originOf(publicURL string) (string, error) {
	if strings.ContainsAny(publicURL, "\\ \t\r\n") {
		return "", errPublicURL
	}
	parsed, err := url.Parse(publicURL)
	if err != nil || parsed.User != nil || parsed.Hostname() == "" {
		return "", errPublicURL
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != schemeHTTP && scheme != schemeHTTPS {
		return "", errPublicURL
	}
	host, port := strings.ToLower(parsed.Hostname()), parsed.Port()
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if port == "" || (scheme == schemeHTTP && port == "80") || (scheme == schemeHTTPS && port == "443") {
		return scheme + "://" + host, nil
	}
	return scheme + "://" + host + ":" + port, nil
}
