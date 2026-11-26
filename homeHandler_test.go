package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestGetHomeHandler vérifie que la page d'accueil répond et affiche la version.
func TestGetHomeHandler(t *testing.T) {
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	getHomeHandler(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), version) {
		t.Errorf("expected page to contain version %q", version)
	}
	if !strings.Contains(recorder.Body.String(), "swagger/") {
		t.Error("expected page to contain the Swagger link")
	}
}

// TestLogReq vérifie que le middleware transmet bien la requête au handler
// suivant. Le contenu du log n'est pas testé ici.
func TestLogReq(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(res http.ResponseWriter, _ *http.Request) {
		called = true
		res.WriteHeader(http.StatusTeapot)
	})
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/middleware-test", nil)

	logReq(next).ServeHTTP(recorder, req)

	if !called {
		t.Fatal("expected the next handler to be called")
	}
	if recorder.Code != http.StatusTeapot {
		t.Fatalf("expected status 418, got %d", recorder.Code)
	}
}
