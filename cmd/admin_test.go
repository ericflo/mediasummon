package cmd

import (
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestAdminBrowserBoundary(t *testing.T) {
	for _, tc := range []struct {
		name, origin, target, addr, method, site string
		debug, wantCORS                          bool
		want                                     int
	}{
		{"unrelated read", "https://other.test", "https://admin.test", "192.0.2.1:42", "GET", "cross-site", false, false, 204},
		{"dev off", "http://localhost:3000", "http://localhost:5000", "127.0.0.1:42", "POST", "same-site", false, false, 403},
		{"local dev", "http://localhost:3000", "http://localhost:5000", "127.0.0.1:42", "POST", "same-site", true, true, 204},
		{"IPv6 dev preflight", "http://localhost:3000", "http://localhost:5000", "[::1]:42", "OPTIONS", "same-site", true, true, 200},
		{"debug remote server", "http://localhost:3000", "https://admin.test", "127.0.0.1:42", "POST", "cross-site", true, false, 403},
		{"debug remote client", "http://localhost:3000", "http://localhost:5000", "192.0.2.1:42", "POST", "same-site", true, false, 403},
		{"unrelated debug origin", "http://other.test", "http://localhost:5000", "127.0.0.1:42", "POST", "cross-site", true, false, 403},
		{"opaque debug origin", "null", "http://localhost:5000", "127.0.0.1:42", "POST", "cross-site", true, false, 403},
		{"HTTPS dev disabled", "http://localhost:3000", "https://localhost:5000", "127.0.0.1:42", "POST", "cross-site", true, false, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("/check", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
			cfg := &services.ServiceConfig{IsHTTPS: strings.HasPrefix(tc.target, "https:"), IsDebug: tc.debug, CSRFSecret: make([]byte, 32)}
			h, err := attachAdminHTTPHandlers(mux, "../admin", nil, cfg)
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(tc.method, tc.target+"/check", nil)
			req.Header.Set("Origin", tc.origin)
			req.Header.Set("Sec-Fetch-Site", tc.site)
			req.RemoteAddr = tc.addr
			if tc.method == "OPTIONS" {
				req.Header.Set("Access-Control-Request-Method", "POST")
				req.Header.Set("Access-Control-Request-Headers", "authorization,x-csrf-token")
			}
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Errorf("status %d, want %d", res.Code, tc.want)
			}
			origin, cred := res.Header().Get("Access-Control-Allow-Origin"), res.Header().Get("Access-Control-Allow-Credentials")
			if tc.wantCORS && (origin != tc.origin || cred != "true") || !tc.wantCORS && (origin != "" || cred != "") {
				t.Errorf("unexpected CORS headers %q / %q", origin, cred)
			}
		})
	}
}

func TestAdminBehindTLSProxy(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/check", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	h, err := attachAdminHTTPHandlers(mux, "../admin", nil, &services.ServiceConfig{IsHTTPS: true, CSRFSecret: make([]byte, 32)})
	if err != nil {
		t.Fatal(err)
	}
	page := httptest.NewRecorder()
	h.ServeHTTP(page, httptest.NewRequest("GET", "http://admin.test/login/", nil))
	for _, site := range []string{"same-origin", "cross-site"} {
		req := httptest.NewRequest("POST", "http://admin.test/check", nil)
		req.Header.Set("Origin", "https://admin.test")
		req.Header.Set("Sec-Fetch-Site", site)
		req.Header.Set("X-CSRF-Token", page.Header().Get("X-CSRF-Token"))
		for _, c := range page.Result().Cookies() {
			req.AddCookie(c)
		}
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		want := http.StatusNoContent
		if site == "cross-site" {
			want = http.StatusForbidden
		}
		if res.Code != want {
			t.Errorf("%s returned %d, want %d", site, res.Code, want)
		}
	}
}
