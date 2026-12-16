package storage

import (
	"strconv"
	"sync"
)

type UserURL struct {
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

type Memory struct {
	mu    sync.RWMutex
	next  uint64
	urls  map[string]string
	users map[string][]UserURL
}

func New() *Memory { return &Memory{urls: make(map[string]string), users: make(map[string][]UserURL)} }

func (m *Memory) Save(userID, original, baseURL string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.next++
	id := strconv.FormatUint(m.next, 36)
	short := baseURL + "/" + id
	m.urls[id] = original
	m.users[userID] = append(m.users[userID], UserURL{ShortURL: short, OriginalURL: original})
	return short
}

func (m *Memory) Get(id string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	original, ok := m.urls[id]
	return original, ok
}

func (m *Memory) List(userID string) []UserURL {
	m.mu.RLock()
	defer m.mu.RUnlock()
	// Возвращаем копию, чтобы вызывающий код не менял хранилище.
	return append([]UserURL(nil), m.users[userID]...)
}
