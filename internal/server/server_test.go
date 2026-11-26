package server_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"concerts/internal/database"
	"concerts/internal/server"

	"github.com/gofiber/fiber/v2"
)

func newApp(t *testing.T) *fiber.App {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return server.New(db)
}

func do(t *testing.T, app *fiber.App, method, path, body string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestSeed(t *testing.T) {
	app := newApp(t)
	status, body := do(t, app, "GET", "/concerts", "")
	var list []map[string]string
	if status != http.StatusOK || json.Unmarshal([]byte(body), &list) != nil || len(list) != 15 {
		t.Fatalf("seed attendu : 15 concerts, obtenu %d (%d) %s", len(list), status, body)
	}
}

func TestFilterByCity(t *testing.T) {
	app := newApp(t)
	_, body := do(t, app, "GET", "/concerts?city=PARIS", "")
	var list []map[string]string
	if err := json.Unmarshal([]byte(body), &list); err != nil || len(list) == 0 {
		t.Fatalf("filtre ville : %v %s", err, body)
	}
	for _, c := range list {
		if c["city"] != "Paris" {
			t.Fatalf("ville inattendue : %v", c)
		}
	}
}

func TestCreateAndDeleteConcert(t *testing.T) {
	app := newApp(t)

	status, _ := do(t, app, "POST", "/concerts", `{"date":"2027-06-01","artist_id":"1","venue_id":"3"}`)
	if status != http.StatusCreated {
		t.Fatalf("création : %d", status)
	}
	if status, _ = do(t, app, "POST", "/concerts", `{"date":"nimporte","artist_id":"1","venue_id":"3"}`); status != http.StatusBadRequest {
		t.Fatalf("date invalide : %d", status)
	}
	if status, _ = do(t, app, "POST", "/concerts", `{"date":"2027-06-01","artist_id":"999","venue_id":"3"}`); status != http.StatusBadRequest {
		t.Fatalf("artiste inconnu : %d", status)
	}
	if status, _ = do(t, app, "DELETE", "/concerts/16", ""); status != http.StatusNoContent {
		t.Fatalf("suppression : %d", status)
	}
	if status, _ = do(t, app, "DELETE", "/concerts/16", ""); status != http.StatusNotFound {
		t.Fatalf("suppression répétée : %d", status)
	}
}

func TestCannotDeleteArtistWithConcerts(t *testing.T) {
	app := newApp(t)
	if status, _ := do(t, app, "DELETE", "/artists/1", ""); status != http.StatusConflict {
		t.Fatalf("attendu 409, obtenu %d", status)
	}
	if status, _ := do(t, app, "DELETE", "/venues/1", ""); status != http.StatusConflict {
		t.Fatalf("attendu 409, obtenu %d", status)
	}
}

func TestCreateArtistAndVenue(t *testing.T) {
	app := newApp(t)

	status, body := do(t, app, "POST", "/artists", `{"name":"  Zaho ","genre":"Pop"}`)
	if status != http.StatusCreated || !strings.Contains(body, `"name":"Zaho"`) {
		t.Fatalf("artiste : %d %s", status, body)
	}
	if status, _ = do(t, app, "POST", "/artists", `{"name":"   "}`); status != http.StatusBadRequest {
		t.Fatalf("nom vide : %d", status)
	}
	status, body = do(t, app, "POST", "/venues", `{"name":"Zénith","city":"Nantes","country":"France"}`)
	if status != http.StatusCreated || !strings.Contains(body, `"city":"Nantes"`) {
		t.Fatalf("lieu : %d %s", status, body)
	}
	if status, _ = do(t, app, "POST", "/venues", `{"name":"x"}`); status != http.StatusBadRequest {
		t.Fatalf("lieu incomplet : %d", status)
	}
}
