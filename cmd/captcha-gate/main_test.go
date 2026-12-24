package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSignupCaptchaDecision(t *testing.T) {
	cases := []struct {
		name   string
		status int
		ok     bool
		want   int
	}{{"accepted", 200, true, 200}, {"low score", 422, false, 422}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				json.NewEncoder(w).Encode(envelope{OK: tc.ok, Error: &struct {
					Code    string `json:"code"`
					Message string `json:"message"`
				}{Code: "CAPTCHA_SCORE_TOO_LOW", Message: "captcha rejected"}})
			}))
			defer upstream.Close()
			client := &infraiClient{key: "test", httpClient: &http.Client{Transport: rewriteTransport{base: upstream.URL}}}
			req := httptest.NewRequest("POST", "/signup", strings.NewReader(`{"email":"p@example.com","captcha_token":"x"}`))
			rec := httptest.NewRecorder()
			handler(client).ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

type rewriteTransport struct{ base string }

func (t rewriteTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	clone := r.Clone(r.Context())
	clone.URL.Scheme = "http"
	clone.URL.Host = strings.TrimPrefix(t.base, "http://")
	return http.DefaultTransport.RoundTrip(clone)
}
