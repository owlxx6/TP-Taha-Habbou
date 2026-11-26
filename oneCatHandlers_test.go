package main

import (
	"net/http"
	"testing"
)

// requestWithCatID construit une requête unitaire et renseigne le paramètre
// de chemin comme le ferait le routeur HTTP.
func requestWithCatID(method, catID string) *http.Request {
	req, _ := http.NewRequest(method, "/api/cats/"+catID, nil)
	req.SetPathValue("catId", catID)
	return req
}

// TestGetCat vérifie qu'un chat existant est retourné avec le statut 200.
func TestGetCat(t *testing.T) {
	expectedCat := Cat{ID: "id1", Name: "Toto", Color: "Grey"}
	useCatsDatabase(t, map[string]Cat{"id1": expectedCat})

	code, body := getCat(requestWithCatID(http.MethodGet, "id1"))

	if code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", code)
	}
	cat, ok := body.(Cat)
	if !ok {
		t.Fatalf("expected Cat, got %T", body)
	}
	if cat != expectedCat {
		t.Errorf("expected %#v, got %#v", expectedCat, cat)
	}
}

// TestGetCatNotFound couvre la recherche d'un identifiant inconnu.
func TestGetCatNotFound(t *testing.T) {
	useCatsDatabase(t, map[string]Cat{})

	code, body := getCat(requestWithCatID(http.MethodGet, "missing"))

	if code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", code)
	}
	if body != "Cat not found" {
		t.Errorf("unexpected response body: %#v", body)
	}
}

// TestDeleteCat vérifie la suppression réelle du chat dans la map.
func TestDeleteCat(t *testing.T) {
	useCatsDatabase(t, map[string]Cat{"id1": {ID: "id1", Name: "Toto"}})

	code, body := deleteCat(requestWithCatID(http.MethodDelete, "id1"))

	if code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d", code)
	}
	if body != nil {
		t.Errorf("expected a nil response body, got %#v", body)
	}
	if _, found := catsDatabase["id1"]; found {
		t.Error("expected id1 to be removed from the database")
	}
}

// TestDeleteCatNotFound vérifie qu'une suppression inconnue retourne 404.
func TestDeleteCatNotFound(t *testing.T) {
	useCatsDatabase(t, map[string]Cat{})

	code, body := deleteCat(requestWithCatID(http.MethodDelete, "missing"))

	if code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", code)
	}
	if body != "Cat not found" {
		t.Errorf("unexpected response body: %#v", body)
	}
}
