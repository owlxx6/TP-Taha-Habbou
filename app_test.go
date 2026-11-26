package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestMakeHandlerFunc vérifie la conversion du résultat du service en réponse
// HTTP JSON, avec son statut et son content-type.
func TestMakeHandlerFunc(t *testing.T) {
	handler := makeHandlerFunc(func(_ *http.Request) (int, any) {
		return http.StatusAccepted, map[string]string{"result": "ok"}
	})
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)

	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusAccepted {
		t.Fatalf("expected status 202, got %d", recorder.Code)
	}
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Errorf("unexpected content type: %q", recorder.Header().Get("Content-Type"))
	}

	var body map[string]string
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["result"] != "ok" {
		t.Errorf("unexpected JSON body: %#v", body)
	}
}

// TestMakeHandlerFuncRecoversFromPanic couvre le mécanisme de sécurité : une
// panique du service devient une réponse HTTP 500 au lieu d'arrêter le serveur.
func TestMakeHandlerFuncRecoversFromPanic(t *testing.T) {
	handler := makeHandlerFunc(func(_ *http.Request) (int, any) {
		panic("test panic")
	})
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)

	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", recorder.Code)
	}

	var body string
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body != http.StatusText(http.StatusInternalServerError) {
		t.Errorf("unexpected response body: %q", body)
	}
}

// TestNewAppRoutes vérifie le routage réel sans démarrer un serveur réseau.
// httptest envoie la requête directement au handler construit par newApp.
func TestNewAppRoutes(t *testing.T) {
	useCatsDatabase(t, map[string]Cat{
		"id1": {ID: "id1", Name: "Toto"},
	})
	app := newApp()

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{name: "list cats", method: http.MethodGet, path: "/api/cats", wantStatus: http.StatusOK},
		{name: "get cat", method: http.MethodGet, path: "/api/cats/id1", wantStatus: http.StatusOK},
		{name: "delete cat", method: http.MethodDelete, path: "/api/cats/id1", wantStatus: http.StatusNoContent},
		{name: "unknown route", method: http.MethodGet, path: "/unknown", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, nil)

			app.ServeHTTP(recorder, req)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, recorder.Code)
			}
		})
	}
}
