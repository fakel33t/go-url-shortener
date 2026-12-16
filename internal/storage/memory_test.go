package storage

import (
	"sync"
	"testing"
)

func TestMemory(t *testing.T) {
	m := New()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); m.Save("a", "https://example.com", "http://localhost:8080") }()
	}
	wg.Wait()
	urls := m.List("a")
	if len(urls) != 100 || len(m.List("b")) != 0 {
		t.Fatal("wrong user lists")
	}
	seen := map[string]bool{}
	for _, u := range urls {
		if seen[u.ShortURL] {
			t.Fatal("duplicate ID")
		}
		seen[u.ShortURL] = true
	}
	urls[0].OriginalURL = "changed"
	if m.List("a")[0].OriginalURL == "changed" {
		t.Fatal("storage exposed")
	}
}
