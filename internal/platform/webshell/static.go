package webshell

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const (
	assetsPrefix        = "/assets/"
	faviconPath         = "/favicon.ico"
	robotsPath          = "/robots.txt"
	cacheImmutable      = "public, max-age=31536000, immutable"
	cachePublicFile     = "public, max-age=0"
	cacheMustRevalidate = "public, max-age=0, must-revalidate"

	// robotsTxt keeps crawlers out of the sections only signed-in users
	// reach, plus the API.
	robotsTxt = "User-Agent: *\nAllow: /\nDisallow: /api/\nDisallow: /dashboard\nDisallow: /admin\n\n"
)

func serveRobots(w http.ResponseWriter) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Cache-Control", cacheMustRevalidate)
	_, _ = w.Write([]byte(robotsTxt))
}

func serveFavicon(w http.ResponseWriter) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "image/x-icon")
	w.Header().Set("Cache-Control", cacheMustRevalidate)
	_, _ = w.Write(favicon) // nosemgrep: go.lang.security.audit.xss.no-direct-write-to-responsewriter.no-direct-write-to-responsewriter -- embedded static favicon bytes
}

// serveStatic serves a file of the SPA build to a read request. It reports
// false when the path names no file, so the request continues as a page or an
// API call.
func (s *Shell) serveStatic(w http.ResponseWriter, r *http.Request) bool {
	if (r.Method != http.MethodGet && r.Method != http.MethodHead) || IsAPIPath(r.URL.Path) {
		return false
	}
	isAsset := strings.HasPrefix(r.URL.Path, assetsPrefix)
	file, ok := s.staticFile(r.URL.Path)
	if !ok {
		if isAsset {
			// A hashed file that is gone (an old shell after a deployment)
			// must not get the HTML shell.
			http.Error(w, "Not Found", http.StatusNotFound)
			return true
		}
		return false
	}

	if isAsset {
		w.Header().Set("Cache-Control", cacheImmutable)
	} else {
		w.Header().Set("Cache-Control", cachePublicFile)
	}
	http.ServeFile(w, r, file)
	return true
}

func (s *Shell) staticFile(urlPath string) (string, bool) {
	cleaned := path.Clean("/" + urlPath)
	if cleaned == "/" || cleaned == "/"+indexFile || strings.Contains(cleaned, "/.") {
		return "", false
	}
	file := filepath.Join(s.webDir, filepath.FromSlash(cleaned))
	info, err := os.Stat(file) //nolint:gosec // G703: the path is cleaned and stays inside the web directory
	if err != nil || !info.Mode().IsRegular() {
		return "", false
	}
	return file, true
}
