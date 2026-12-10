package middleware

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"strings"

	"go.laravel.com/web"
)

// ViteDev serves the Vite development server from the same host as the page.
// The hot file points the browser at localhost, so opening the app by another
// address loads the HTML and then the browser blocks every script.
type ViteDev struct{}

func (ViteDev) Handle(r *web.Request, next web.Next) *web.Response {
	devURL, ok := devServerURL()
	if !ok {
		return next(r)
	}
	if viteAsset(r.URL.Path) {
		return proxyVite(r, devURL)
	}

	res := next(r)
	if res != nil && len(res.Body) > 0 {
		res.Body = bytes.ReplaceAll(res.Body, []byte(devURL), nil)
	}
	return res
}

func devServerURL() (string, bool) {
	raw, err := os.ReadFile("public/hot")
	if err != nil {
		return "", false
	}
	url := strings.TrimRight(strings.TrimSpace(string(raw)), "/")
	if url == "" {
		return "", false
	}
	return url, true
}

func viteAsset(path string) bool {
	return strings.HasPrefix(path, "/@") ||
		strings.HasPrefix(path, "/resources/") ||
		strings.HasPrefix(path, "/node_modules/")
}

func proxyVite(r *web.Request, devURL string) *web.Response {
	upstream, err := http.NewRequestWithContext(r.Context(), r.Method, devURL+r.URL.RequestURI(), r.Body)
	if err != nil {
		return web.Abort(http.StatusBadGateway)
	}
	upstream.Header = r.Header.Clone()
	upstream.Host = ""

	resp, err := http.DefaultClient.Do(upstream)
	if err != nil {
		return web.Abort(http.StatusBadGateway)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return web.Abort(http.StatusBadGateway)
	}

	header := resp.Header.Clone()
	for _, hop := range []string{"Connection", "Keep-Alive", "Proxy-Authenticate", "Proxy-Authorization", "Te", "Trailers", "Transfer-Encoding", "Upgrade", "Content-Length"} {
		header.Del(hop)
	}
	return &web.Response{Status: resp.StatusCode, Header: header, Body: body}
}
