package auth

import (
	"errors"
	"net/http/httptest"
	"testing"
)

func TestCookie(t *testing.T) {
	w := httptest.NewRecorder()
	id, err := NewUser(w)
	if err != nil {
		t.Fatal(err)
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != CookieName || !cookies[0].HttpOnly {
		t.Fatal("missing cookie")
	}
	got, err := Verify(cookies[0].Value)
	if err != nil || got != id {
		t.Fatal("valid cookie rejected")
	}
	if _, err := Verify("changed" + cookies[0].Value); !errors.Is(err, ErrSignature) {
		t.Fatal("tampering accepted")
	}
	for _, value := range []string{"", ":abc", "abc", "abc:"} {
		if _, err := Verify(value); !errors.Is(err, ErrMalformed) {
			t.Errorf("accepted %q", value)
		}
	}
	other, err := NewUser(httptest.NewRecorder())
	if err != nil || other == id {
		t.Fatal("user IDs not unique")
	}
}
