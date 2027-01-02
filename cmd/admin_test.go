package cmd

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"maxint.co/mediasummon/services"
)

func TestAdminSameOriginPost(t *testing.T) {
	for _, scheme := range []string{"http", "https"} {
		t.Run(scheme, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("/check", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
			cfg := &services.ServiceConfig{IsHTTPS: scheme == "https", CSRFSecret: make([]byte, 32)}
			handler, err := attachAdminHTTPHandlers(mux, "../admin", nil, cfg)
			if err != nil {
				t.Fatal(err)
			}
			origin := scheme + "://localhost:5000"
			page := httptest.NewRecorder()
			handler.ServeHTTP(page, httptest.NewRequest("GET", origin+"/login/", nil))
			token := page.Header().Get("X-CSRF-Token")
			if page.Code != http.StatusOK || token == "" {
				t.Fatalf("login status %d, token present %t", page.Code, token != "")
			}
			// Preserve same-scheme access without trusting the other scheme
			// on the same host, even with a valid token and cookie.
			if scheme == "https" {
				req := httptest.NewRequest("POST", origin+"/check", nil)
				req.Header.Set("Origin", "http://localhost:5000")
				req.Header.Set("X-CSRF-Token", token)
				for _, c := range page.Result().Cookies() {
					req.AddCookie(c)
				}
				res := httptest.NewRecorder()
				handler.ServeHTTP(res, req)
				if res.Code != http.StatusForbidden {
					t.Errorf("insecure origin returned %d, want forbidden", res.Code)
				}
			}
			for _, withToken := range []bool{true, false} {
				req := httptest.NewRequest("POST", origin+"/check", nil)
				req.Header.Set("Origin", origin)
				for _, c := range page.Result().Cookies() {
					req.AddCookie(c)
				}
				want := http.StatusForbidden
				if withToken {
					req.Header.Set("X-CSRF-Token", token)
					want = http.StatusNoContent
				}
				res := httptest.NewRecorder()
				handler.ServeHTTP(res, req)
				if res.Code != want {
					t.Errorf("token present %t: got %d, want %d", withToken, res.Code, want)
				}
			}
		})
	}
}
