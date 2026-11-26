package main

import (
	"net/http"
	"strings"
	"testing"
)

// useCatsDatabase remplace temporairement la base globale.
// Le Cleanup restaure son contenu après chaque test pour éviter les dépendances
// entre les tests.
func useCatsDatabase(t *testing.T, cats map[string]Cat) {
	t.Helper()

	previousDatabase := catsDatabase
	catsDatabase = cats
	t.Cleanup(func() {
		catsDatabase = previousDatabase
	})
}

// TestListMapKeys vérifie que la fonction retourne tous les identifiants.
// L'ordre n'est pas testé, car une map Go n'a pas d'ordre garanti.
func TestListMapKeys(t *testing.T) {
	cats := map[string]Cat{
		"id1": {Name: "Toto"},
		"id2": {Name: "Milo"},
	}

	got := listMapKeys(cats)

	if len(got) != 2 {
		t.Fatalf("expected 2 IDs, got %d", len(got))
	}

	found := make(map[string]bool)
	for _, id := range got {
		found[id] = true
	}

	if !found["id1"] {
		t.Error("expected id1 in the result")
	}

	if !found["id2"] {
		t.Error("expected id2 in the result")
	}
}

// TestListMapKeysWithEmptyMap couvre le cas limite d'une base vide.
func TestListMapKeysWithEmptyMap(t *testing.T) {
	got := listMapKeys(map[string]Cat{})

	if len(got) != 0 {
		t.Fatalf("expected no IDs, got %d", len(got))
	}
}

// TestListCats vérifie le statut HTTP et les IDs retournés par le service.
func TestListCats(t *testing.T) {
	useCatsDatabase(t, map[string]Cat{
		"id1": {Name: "Toto"},
		"id2": {Name: "Milo"},
	})

	code, body := listCats(nil)

	if code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", code)
	}

	ids, ok := body.([]string)
	if !ok {
		t.Fatalf("expected []string, got %T", body)
	}
	if len(ids) != 2 {
		t.Fatalf("expected 2 IDs, got %d", len(ids))
	}
}

// TestCreateCat vérifie le happy path : le JSON est décodé, un UUID est créé
// et le nouveau chat est enregistré dans la base en mémoire.
func TestCreateCat(t *testing.T) {
	useCatsDatabase(t, map[string]Cat{})
	req, err := http.NewRequest(
		http.MethodPost,
		"/api/cats",
		strings.NewReader(`{"name":"Milo","birthDate":"2022-05-10","color":"Black"}`),
	)
	if err != nil {
		t.Fatal(err)
	}

	code, body := createCat(req)

	if code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", code)
	}

	catID, ok := body.(string)
	if !ok || catID == "" {
		t.Fatalf("expected a generated cat ID, got %#v", body)
	}

	createdCat, found := catsDatabase[catID]
	if !found {
		t.Fatalf("expected cat %q in the database", catID)
	}
	if createdCat.Name != "Milo" || createdCat.Color != "Black" {
		t.Fatalf("unexpected stored cat: %#v", createdCat)
	}
	if createdCat.ID != catID {
		t.Errorf("expected stored ID %q, got %q", catID, createdCat.ID)
	}
}

// TestCreateCatWithInvalidJSON vérifie que la fonction refuse un JSON invalide
// sans modifier la base.
func TestCreateCatWithInvalidJSON(t *testing.T) {
	useCatsDatabase(t, map[string]Cat{})
	req, err := http.NewRequest(
		http.MethodPost,
		"/api/cats",
		strings.NewReader(`{"name":`),
	)
	if err != nil {
		t.Fatal(err)
	}

	code, body := createCat(req)

	if code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", code)
	}
	if body != "Invalid JSON input" {
		t.Errorf("unexpected response body: %#v", body)
	}
	if len(catsDatabase) != 0 {
		t.Errorf("expected an empty database, got %d cats", len(catsDatabase))
	}
}
