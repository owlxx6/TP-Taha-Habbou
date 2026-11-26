package apitests

import (
	"net/http"
	"testing"
)

// TestAPIEndpoints exercises the complete lifecycle of a cat against the
// running HTTP server. The subtests are intentionally sequential because each
// step uses the ID created by the previous one.
func TestAPIEndpoints(t *testing.T) {
	var catID string

	t.Run("create cat", func(t *testing.T) {
		code := 0
		requestBody := CatModel{
			Name:      "CI Cat",
			BirthDate: "2024-01-15",
			Color:     "Black",
		}

		if err := call(http.MethodPost, "/cats", requestBody, &code, &catID); err != nil {
			t.Fatal("request error:", err)
		}
		if code != http.StatusCreated {
			t.Fatalf("expected status 201, got %d", code)
		}
		if catID == "" {
			t.Fatal("expected the API to return a cat ID")
		}
	})

	t.Run("list cats", func(t *testing.T) {
		code := 0
		ids := []string{}

		if err := call(http.MethodGet, "/cats", nil, &code, &ids); err != nil {
			t.Fatal("request error:", err)
		}
		if code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", code)
		}

		found := false
		for _, id := range ids {
			if id == catID {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("expected cat %q in the list, got %v", catID, ids)
		}
	})

	t.Run("get cat", func(t *testing.T) {
		code := 0
		var cat CatModel

		if err := call(http.MethodGet, "/cats/"+catID, nil, &code, &cat); err != nil {
			t.Fatal("request error:", err)
		}
		if code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", code)
		}
		if cat.ID != catID || cat.Name != "CI Cat" || cat.Color != "Black" {
			t.Fatalf("unexpected cat returned: %#v", cat)
		}
	})

	t.Run("delete cat", func(t *testing.T) {
		code := 0

		if err := call(http.MethodDelete, "/cats/"+catID, nil, &code, nil); err != nil {
			t.Fatal("request error:", err)
		}
		if code != http.StatusNoContent {
			t.Fatalf("expected status 204, got %d", code)
		}
	})

	t.Run("deleted cat is missing", func(t *testing.T) {
		code := 0
		var message string

		if err := call(http.MethodGet, "/cats/"+catID, nil, &code, &message); err != nil {
			t.Fatal("request error:", err)
		}
		if code != http.StatusNotFound {
			t.Fatalf("expected status 404, got %d", code)
		}
		if message != "Cat not found" {
			t.Fatalf("unexpected error message: %q", message)
		}
	})
}
