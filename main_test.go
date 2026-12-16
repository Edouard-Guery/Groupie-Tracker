package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

var exemples = []Artiste{
	{ID: 1, Name: "Queen", Members: []string{"Freddie", "Brian"}, CreationDate: 1970, FirstAlbum: "14-12-1973", Lieux: []string{"osaka-japan", "lausanne-switzerland"}},
	{ID: 5, Name: "Solo", Members: []string{"Bob"}, CreationDate: 2010, FirstAlbum: "01-01-2012", Lieux: []string{"new_york-usa"}},
}

func TestFiltres(t *testing.T) {
	tests := map[string]int{
		"/":                             2,
		"/?creationMin=2000":            1,
		"/?creationMax=1960":            0,
		"/?albumMin=1970&albumMax=1980": 1,
		"/?membres=1":                   1,
		"/?membres=1&membres=2":         2,
		"/?lieu=Osaka,+Japan":           1,
		"/?lieu=new+york+usa":           1,
		"/?lieu=usa":                    1,
		"/?creationMin=abc":             2,
		"/?recherche=QUEEN":             1,
		"/?recherche=freddie":           1,
		"/?recherche=New+York,+USA":     1,
		"/?recherche=14-12-1973":        1,
		"/?recherche=2010":              1,
		"/?recherche=inconnu":           0,
	}
	for adresse, attendu := range tests {
		obtenu := len(filtrer(exemples, httptest.NewRequest("GET", adresse, nil)))
		if obtenu != attendu {
			t.Errorf("%s : %d au lieu de %d", adresse, obtenu, attendu)
		}
	}
}

func TestPages(t *testing.T) {
	stock = exemples
	verifierCode(t, accueil, "/", 200)
	verifierCode(t, accueil, "/inconnu", 404)
	verifierCode(t, pageArtiste, "/artiste?id=1", 200)
	verifierCode(t, pageArtiste, "/artiste?id=99", 404)
	verifierCode(t, pageArtiste, "/artiste?id=abc", 404)

	stock = nil
	verifierCode(t, accueil, "/", 503)
}

func verifierCode(t *testing.T, page http.HandlerFunc, adresse string, attendu int) {
	w := httptest.NewRecorder()
	page(w, httptest.NewRequest("GET", adresse, nil))
	if w.Code != attendu {
		t.Errorf("%s : %d au lieu de %d", adresse, w.Code, attendu)
	}
}

func TestRelierParID(t *testing.T) {
	serveur := fauxServeur(map[string]string{
		"/artists":   `[{"id":1},{"id":2}]`,
		"/locations": `{"index":[{"id":2,"locations":["lyon-france"]},{"id":1,"locations":["paris-france"]}]}`,
		"/dates":     `{"index":[{"id":2,"dates":["02-02-2020"]},{"id":1,"dates":["01-01-2020"]}]}`,
		"/relation":  `{"index":[{"id":2,"datesLocations":{"lyon-france":[]}},{"id":1,"datesLocations":{"paris-france":[]}}]}`,
	})
	defer serveur.Close()
	adresseAPI = serveur.URL + "/"

	artistes, err := chargerAPI()
	if err != nil {
		t.Fatal(err)
	}
	_, existe := artistes[0].Concerts["paris-france"]
	if artistes[0].Lieux[0] != "paris-france" || artistes[0].Dates[0] != "01-01-2020" || !existe {
		t.Error("les données sont mal reliées")
	}
}

func TestPosition(t *testing.T) {
	serveur := fauxServeur(map[string]string{"/": `[{"lat":"48.85","lon":"2.35"}]`, "/vide": `[]`})
	defer serveur.Close()

	adresseCarte = serveur.URL + "/?q="
	if chercherPosition("paris").Lat != "48.85" {
		t.Error("mauvaise position")
	}
	adresseCarte = serveur.URL + "/vide?q="
	if chercherPosition("inconnu").Lat != "" {
		t.Error("la position devait être vide")
	}
}

func fauxServeur(reponses map[string]string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(reponses[r.URL.Path]))
	}))
}

func TestAPIEnPanne(t *testing.T) {
	serveur := httptest.NewServer(http.NotFoundHandler())
	defer serveur.Close()
	adresseAPI = serveur.URL + "/"

	_, err := chargerAPI()
	if err == nil {
		t.Error("une erreur était attendue")
	}
}

func TestSuggestions(t *testing.T) {
	attendues := []string{"Queen – artiste/groupe", "Freddie – membre", "Brian – membre", "Solo – artiste/groupe", "Bob – membre"}
	if obtenues := suggestions(exemples); !slices.Equal(obtenues, attendues) {
		t.Errorf("%v au lieu de %v", obtenues, attendues)
	}
	doublon := []Artiste{{Name: "A", Members: []string{"Phil"}}, {Name: "B", Members: []string{"Phil"}}}
	if len(suggestions(doublon)) != 3 {
		t.Error("un membre de deux groupes doit apparaître une seule fois")
	}
}

func TestSuggestionOuvreArtiste(t *testing.T) {
	stock = exemples
	w := httptest.NewRecorder()
	accueil(w, httptest.NewRequest("GET", "/?recherche=Freddie+%E2%80%93+membre", nil))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/artiste?id=1" {
		t.Errorf("redirection attendue vers /artiste?id=1, obtenu %d %s", w.Code, w.Header().Get("Location"))
	}
	verifierCode(t, accueil, "/?recherche=freddie", 200)
}
