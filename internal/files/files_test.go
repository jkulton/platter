package files

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	dir := t.TempDir()
	for name, body := range map[string]string{
		"visible.txt":  "hello",
		".env":         "SECRET=1",
		".git/config":  "[core]",
		"sub/page.txt": "page",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	server := httptest.NewServer(http.FileServer(HideDotfiles(http.Dir(dir))))
	t.Cleanup(server.Close)
	return server
}

func get(t *testing.T, url string) (int, string) {
	t.Helper()

	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(body)
}

func TestHideDotfiles(t *testing.T) {
	server := newTestServer(t)

	for path, want := range map[string]int{
		"/visible.txt":  http.StatusOK,
		"/sub/page.txt": http.StatusOK,
		"/.env":         http.StatusNotFound,
		"/.git/config":  http.StatusNotFound,
		"/.git/":        http.StatusNotFound,
	} {
		t.Run(path, func(t *testing.T) {
			if got, _ := get(t, server.URL+path); got != want {
				t.Errorf("GET %s = %d, want %d", path, got, want)
			}
		})
	}
}

func TestHideDotfilesListing(t *testing.T) {
	server := newTestServer(t)

	_, listing := get(t, server.URL+"/")

	if !strings.Contains(listing, "visible.txt") {
		t.Errorf("listing is missing visible.txt:\n%s", listing)
	}
	for _, hidden := range []string{".env", ".git"} {
		if strings.Contains(listing, hidden) {
			t.Errorf("listing shows %s:\n%s", hidden, listing)
		}
	}
}
