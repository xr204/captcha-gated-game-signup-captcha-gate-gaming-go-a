package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type signup struct {
	Email          string `json:"email"`
	Password       string `json:"password"`
	Name           string `json:"name"`
	WidgetRecordID string `json:"widget_record_id"`
	CaptchaToken   string `json:"captcha_token"`
	Asset          string `json:"asset"`
	Event          string `json:"event"`
}
type envelope struct {
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}
type infraiClient struct {
	key        string
	httpClient *http.Client
}

// infrai.captcha.verify is the server-side decision before the account write.
func (c *infraiClient) call(path string, body map[string]any, idempotency string) (envelope, int, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return envelope{}, 0, err
	}
	for attempt := 0; attempt < 3; attempt++ {
		req, err := http.NewRequest("POST", "https://api.infrai.cc"+path, bytes.NewReader(b))
		if err != nil {
			return envelope{}, 0, err
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", idempotency)
		res, err := c.httpClient.Do(req)
		if err != nil {
			return envelope{}, 0, err
		}
		raw, readErr := io.ReadAll(res.Body)
		res.Body.Close()
		if readErr != nil {
			return envelope{}, res.StatusCode, readErr
		}
		var env envelope
		if err := json.Unmarshal(raw, &env); err != nil {
			return env, res.StatusCode, fmt.Errorf("decode response: %w", err)
		}
		if res.StatusCode == http.StatusTooManyRequests && attempt < 2 {
			time.Sleep(time.Duration(1<<attempt) * 100 * time.Millisecond)
			continue
		}
		if res.StatusCode >= 500 {
			return env, res.StatusCode, fmt.Errorf("upstream status %d", res.StatusCode)
		}
		return env, res.StatusCode, nil
	}
	return envelope{}, http.StatusTooManyRequests, fmt.Errorf("retry budget exhausted")
}

func handler(c *infraiClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var in signup
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		captcha, status, err := c.call("/v1/captcha/verify", map[string]any{"widget_record_id": in.WidgetRecordID, "token": in.CaptchaToken, "vendor": "hcaptcha", "ip": r.RemoteAddr, "action": "signup", "score_threshold": 0.7}, "captcha-"+in.Email)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		if !captcha.OK {
			writeEnvelopeError(w, status, captcha)
			return
		}
		created, status, err := c.call("/v1/auth/user/create", map[string]any{"email": in.Email, "password": in.Password, "name": in.Name, "metadata": map[string]any{"asset": in.Asset, "event": in.Event, "moderation_queue": "signup"}, "vendor": "hcaptcha", "mode": "default_vendor", "idempotency_key": "signup-" + in.Email}, "signup-"+in.Email)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		if !created.OK {
			writeEnvelopeError(w, status, created)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": map[string]string{"status": "accepted", "moderation_queue": "signup"}})
	}
}
func writeEnvelopeError(w http.ResponseWriter, status int, e envelope) {
	if status < 400 {
		status = http.StatusBadRequest
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(e)
}
func main() {
	key := strings.TrimSpace(os.Getenv("INFRAI_API_KEY"))
	if key == "" {
		log.Fatal("INFRAI_API_KEY is required")
	}
	c := &infraiClient{key: key, httpClient: &http.Client{Timeout: 10 * time.Second}}
	log.Fatal(http.ListenAndServe(":8080", handler(c)))
}
