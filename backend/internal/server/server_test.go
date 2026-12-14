package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeRejectsUnknownOrTrailingData(t *testing.T) {
	for _, body := range []string{`{"email":"a@example.com","role":"admin"}`, `{} {}`} {
		t.Run(body, func(t *testing.T) {
			var v credentials
			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
			if decode(r, &v) == nil {
				t.Fatal("unexpectedly accepted invalid input")
			}
		})
	}
}
func TestUserNeverSerializesPasswordHash(t *testing.T) {
	b, err := json.Marshal(public(M{"password_hash": "secret-hash"}))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "secret-hash") || strings.Contains(string(b), "password_hash") {
		t.Fatal("password hash leaked")
	}
}
func TestMutationsRequireCustomHeader(t *testing.T) {
	s := &Server{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("got %d", w.Code)
	}
}
func TestValidEmail(t *testing.T) {
	for _, tc := range []struct {
		email string
		want  bool
	}{{"person@example.com", true}, {"Example <person@example.com>", false}, {"bad", false}} {
		if got := validEmail(tc.email); got != tc.want {
			t.Errorf("validEmail(%q) = %v", tc.email, got)
		}
	}
}
