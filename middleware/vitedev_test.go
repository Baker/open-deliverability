package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/web"
)

func TestViteDevLeavesThePageAloneWithoutAHotFile(t *testing.T) {
	t.Chdir(t.TempDir())
	called := false
	res := (ViteDev{}).Handle(request("/dashboard"), func(*web.Request) *web.Response {
		called = true
		return &web.Response{Body: []byte("page")}
	})
	if !called || string(res.Body) != "page" {
		t.Fatalf("response = %q called %v", res.Body, called)
	}
}

func TestViteDevIgnoresABlankHotFile(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("public", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("public", "hot"), []byte(" \n"), 0o644); err != nil {
		t.Fatal(err)
	}
	called := false
	(ViteDev{}).Handle(request("/"), func(*web.Request) *web.Response {
		called = true
		return nil
	})
	if !called {
		t.Fatal("blank hot file should fall through")
	}
}

func TestViteDevProxiesAssetsAndStripsTheDevURL(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "4")
		w.Header().Set("X-Vite", "1")
		_, _ = w.Write([]byte("code"))
	}))
	t.Cleanup(upstream.Close)

	t.Chdir(t.TempDir())
	if err := os.Mkdir("public", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("public", "hot"), []byte(upstream.URL+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{"/@vite/client", "/resources/js/app.tsx", "/node_modules/vite/dist/client.js"} {
		res := (ViteDev{}).Handle(request(path), func(*web.Request) *web.Response {
			t.Fatal("asset request reached the app")
			return nil
		})
		if res.Status != http.StatusOK || string(res.Body) != "code" || res.Header.Get("X-Vite") != "1" || res.Header.Get("Content-Length") != "" {
			t.Fatalf("%s response = %d %q %v", path, res.Status, res.Body, res.Header)
		}
	}

	page := (ViteDev{}).Handle(request("/dashboard"), func(*web.Request) *web.Response {
		return &web.Response{Body: []byte("<script src=\"" + upstream.URL + "/@vite/client\"></script>")}
	})
	if string(page.Body) != "<script src=\"/@vite/client\"></script>" {
		t.Fatalf("page = %s", page.Body)
	}

	empty := (ViteDev{}).Handle(request("/dashboard"), func(*web.Request) *web.Response {
		return &web.Response{}
	})
	if len(empty.Body) != 0 {
		t.Fatal("empty body")
	}
}

func TestViteDevReportsAProxyFailure(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("public", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("public", "hot"), []byte("http://127.0.0.1:1"), 0o644); err != nil {
		t.Fatal(err)
	}
	res := (ViteDev{}).Handle(request("/@vite/client"), func(*web.Request) *web.Response {
		t.Fatal("failed proxy reached the app")
		return nil
	})
	if res.Status != http.StatusBadGateway {
		t.Fatalf("status = %d", res.Status)
	}

	if err := os.WriteFile(filepath.Join("public", "hot"), []byte("http://["), 0o644); err != nil {
		t.Fatal(err)
	}
	res = (ViteDev{}).Handle(request("/resources/js/app.tsx"), nil)
	if res.Status != http.StatusBadGateway {
		t.Fatalf("bad url status = %d", res.Status)
	}
}

func request(path string) *web.Request {
	return &web.Request{Request: httptest.NewRequest(http.MethodGet, path, nil)}
}
