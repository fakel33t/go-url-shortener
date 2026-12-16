package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"shortener/internal/auth"
	"shortener/internal/storage"
	"strings"
	"testing"
)

func request(h http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func status(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("status %d, want %d: %s", w.Code, want, w.Body.String())
	}
}
func TestFlow(t *testing.T) {
	h := New("http://localhost:8080")
	const original = "https://example.com/some/long/path"
	w := request(h, "POST", "/api/shorten", `{"url":"`+original+`"}`, nil)
	status(t, w, 201)
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatal("missing cookie")
	}
	c := cookies[0]
	if _, err := auth.Verify(c.Value); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Result string `json:"result"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || !strings.HasPrefix(result.Result, "http://localhost:8080/") {
		t.Fatal("bad result")
	}
	w = request(h, "GET", strings.TrimPrefix(result.Result, "http://localhost:8080"), "", nil)
	status(t, w, 307)
	if w.Header().Get("Location") != original {
		t.Fatal("wrong redirect")
	}
	status(t, request(h, "GET", "/unknown", "", nil), 404)
	w = request(h, "POST", "/api/shorten", `{"url":"https://example.org"}`, c)
	status(t, w, 201)
	if len(w.Result().Cookies()) != 0 {
		t.Fatal("valid cookie replaced")
	}
	w = request(h, "GET", "/api/user/urls", "", c)
	status(t, w, 200)
	var urls []storage.UserURL
	if err := json.Unmarshal(w.Body.Bytes(), &urls); err != nil || len(urls) != 2 || urls[0].OriginalURL != original || urls[0].ShortURL != result.Result {
		t.Fatal("wrong URL list")
	}
	w = request(h, "GET", "/api/user/urls", "", nil)
	status(t, w, 204)
	other := w.Result().Cookies()
	if len(other) != 1 {
		t.Fatal("missing new cookie")
	}
	status(t, request(h, "GET", "/api/user/urls", "", other[0]), 204)
	w = request(h, "POST", "/api/shorten", `{"url":"https://other.example"}`, other[0])
	status(t, w, 201)
	w = request(h, "GET", "/api/user/urls", "", other[0])
	status(t, w, 200)
	urls = nil
	if err := json.Unmarshal(w.Body.Bytes(), &urls); err != nil || len(urls) != 1 || urls[0].OriginalURL != "https://other.example" {
		t.Fatal("user isolation failed")
	}
}
func TestInvalidCookies(t *testing.T) {
	h := New("http://localhost:8080")
	for _, value := range []string{"", ":abc", "invalid", "abc:"} {
		c := &http.Cookie{Name: auth.CookieName, Value: value}
		status(t, request(h, "GET", "/api/user/urls", "", c), 401)
		w := request(h, "POST", "/api/shorten", `{"url":"https://example.com"}`, c)
		status(t, w, 201)
		if len(w.Result().Cookies()) != 1 {
			t.Fatal("cookie not replaced")
		}
	}
	c := &http.Cookie{Name: auth.CookieName, Value: "tampered" + auth.Sign("user")}
	w := request(h, "GET", "/api/user/urls", "", c)
	status(t, w, 204)
	if len(w.Result().Cookies()) != 1 || w.Body.Len() != 0 {
		t.Fatal("bad empty response")
	}
}
func TestBadRequests(t *testing.T) {
	h := New("http://localhost:8080")
	for _, body := range []string{`{`, `{}`, `{"url":"ftp://example.com"}`, `{"url":"https://"}`, `{"url":"https://example.com"} {}`} {
		status(t, request(h, "POST", "/api/shorten", body, nil), 400)
	}
	status(t, request(h, "PUT", "/api/shorten", "", nil), 405)
}
