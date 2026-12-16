package app

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"shortener/internal/auth"
	"shortener/internal/storage"
)

type App struct {
	store   *storage.Memory
	baseURL string
}

func New(baseURL string) http.Handler {
	a := &App{store: storage.New(), baseURL: strings.TrimRight(baseURL, "/")}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/shorten", a.shorten)
	mux.HandleFunc("GET /api/user/urls", a.userURLs)
	mux.HandleFunc("GET /{id}", a.redirect)
	return mux
}

func user(w http.ResponseWriter, r *http.Request, strict bool) (string, error) {
	c, err := r.Cookie(auth.CookieName)
	if err == nil {
		id, verifyErr := auth.Verify(c.Value)
		if verifyErr == nil {
			return id, nil
		}
		if strict && errors.Is(verifyErr, auth.ErrMalformed) {
			return "", verifyErr
		}
	} else if !errors.Is(err, http.ErrNoCookie) {
		return "", err
	}
	return auth.NewUser(w)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// После отправки заголовков изменить HTTP-статус уже нельзя.
	if err := json.NewEncoder(w).Encode(value); err != nil {
		return
	}
}

func (a *App) shorten(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req struct {
		URL string `json:"url"`
	}
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	parsed, err := url.Parse(req.URL)
	if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		http.Error(w, "invalid URL", http.StatusBadRequest)
		return
	}
	id, err := user(w, r, false)
	if err != nil {
		http.Error(w, "cannot create user", http.StatusInternalServerError)
		return
	}
	short := a.store.Save(id, req.URL, a.baseURL)
	writeJSON(w, http.StatusCreated, struct {
		Result string `json:"result"`
	}{short})
}

func (a *App) redirect(w http.ResponseWriter, r *http.Request) {
	original, ok := a.store.Get(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, original, http.StatusTemporaryRedirect)
}

func (a *App) userURLs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	id, err := user(w, r, true)
	if errors.Is(err, auth.ErrMalformed) {
		http.Error(w, "invalid user cookie", http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, "cannot create user", http.StatusInternalServerError)
		return
	}
	urls := a.store.List(id)
	if len(urls) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, urls)
}
