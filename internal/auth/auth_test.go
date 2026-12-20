package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSameStrings(t *testing.T) {
	t.Run("when given different strings, returns `false`", func(t *testing.T) {
		want := false

		s1 := " Test"
		s2 := "Test"

		if got := SameStrings(s1, s2); got != want {
			t.Errorf("SameStrings() = %t, want %t", got, want)
		}
	})

	t.Run("when given the same strings, returns `true`", func(t *testing.T) {
		want := true

		s1 := "Test"
		s2 := "Test"

		if got := SameStrings(s1, s2); got != want {
			t.Errorf("SameStrings() = %t, want %t", got, want)
		}
	})
}

func TestAuthMiddleware(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name       string
		auth       string
		setAuth    bool
		user       string
		pass       string
		wantCode   int
		wantPrompt bool
	}{
		{name: "auth disabled", auth: "", wantCode: http.StatusOK},
		{name: "no credentials", auth: "user:pass", wantCode: http.StatusUnauthorized, wantPrompt: true},
		{name: "wrong password", auth: "user:pass", setAuth: true, user: "user", pass: "nope", wantCode: http.StatusUnauthorized, wantPrompt: true},
		{name: "correct credentials", auth: "user:pass", setAuth: true, user: "user", pass: "pass", wantCode: http.StatusOK},
		{name: "password containing a colon", auth: "user:pa:ss", setAuth: true, user: "user", pass: "pa:ss", wantCode: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.setAuth {
				req.SetBasicAuth(tt.user, tt.pass)
			}
			rec := httptest.NewRecorder()

			AuthMiddleware(ok, tt.auth).ServeHTTP(rec, req)

			if rec.Code != tt.wantCode {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantCode)
			}
			if got := rec.Header().Get("WWW-Authenticate") != ""; got != tt.wantPrompt {
				t.Errorf("WWW-Authenticate set = %t, want %t", got, tt.wantPrompt)
			}
		})
	}
}
