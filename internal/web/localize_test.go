package web

import (
	"compress/gzip"
	"encoding/csv"
	"io"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/bryanlundberg/wcadata/internal/locale"
	"github.com/bryanlundberg/wcadata/internal/snapshot"
)

func TestLocalizedPages(t *testing.T) {
	h, err := NewWithOperator(testSnapshot(), "v1", "https://example.com", Operator{
		Name: "Example Operator", Country: "Mexico", PrivacyEmail: "privacy@example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	for _, path := range []string{"/privacy-policy", "/es/privacy-policy"} {
		w := get(path)
		body := w.Body.String()
		if w.Code != 200 || !strings.Contains(body, `<link rel="canonical" href="https://example.com`+path+`">`) {
			t.Errorf("%s: expected HTTP 200 and a self-canonical", path)
		}
		for _, want := range []string{
			`hreflang="en" href="https://example.com/privacy-policy"`,
			`hreflang="es" href="https://example.com/es/privacy-policy"`,
			`hreflang="x-default" href="https://example.com/privacy-policy"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: missing %s", path, want)
			}
		}
	}
	w := get("/es/privacy-policy")
	if w.Header().Get("Content-Language") != "es" {
		t.Error("localized page should declare its language in the response")
	}
	englishETag := get("/privacy-policy").Header().Get("ETag")
	req := httptest.NewRequest("GET", "/es/privacy-policy", nil)
	req.Header.Set("Accept-Language", "en")
	req.Header.Set("If-None-Match", englishETag)
	cached := httptest.NewRecorder()
	h.ServeHTTP(cached, req)
	if cached.Code != 200 || cached.Header().Get("ETag") == englishETag {
		t.Error("the Spanish page should not reuse English cache validators or negotiate by request language")
	}
	req.Header.Set("If-None-Match", w.Header().Get("ETag"))
	cached = httptest.NewRecorder()
	h.ServeHTTP(cached, req)
	if cached.Code != 304 {
		t.Errorf("Spanish cache revalidation got HTTP %d, want 304", cached.Code)
	}
	for _, want := range []string{
		`lang="es"`, "<h1>Aviso de privacidad</h1>", "4 de marzo de 2022",
		"Example Operator opera WCA Analysis desde México.", `href="/es/data-sources"`,
	} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("Spanish privacy page does not include %q", want)
		}
	}
	for _, path := range []string{"/es/untranslated", "/xx/privacy-policy"} {
		if w := get(path); w.Code != 404 {
			t.Errorf("%s: unsupported URLs should not serve duplicate English content", path)
		}
	}
	sitemap := get("/sitemap.xml").Body.String()
	if !strings.Contains(sitemap, "<loc>https://example.com/es/privacy-policy</loc>") ||
		strings.Contains(sitemap, "<loc>https://example.com/xx/privacy-policy</loc>") {
		t.Error("sitemap should include only available translations")
	}
}

func TestLocalizedSharedCopy(t *testing.T) {
	locales, err := locale.Load()
	if err != nil {
		t.Fatal(err)
	}
	call := regexp.MustCompile(`\btr "([^"]+)"`)
	for _, l := range locales[1:] {
		files := []string{"page.html", "header.html", "legal.html", "home.html", "chart-tools.html", "section.html", "search.html"}
		if l.Translated[aboutPath] {
			files = append(files, "about.html")
		}
		if l.Translated[levelPath] {
			files = append(files, "profile.html")
		}
		if l.Translated["/countries/*"] {
			files = append(files, "countries.html")
		}
		for _, file := range files {
			body, err := templates.ReadFile("templates/" + file)
			if err != nil {
				t.Fatal(err)
			}
			for _, match := range call.FindAllSubmatch(body, -1) {
				if l.Messages[string(match[1])] == "" {
					t.Errorf("%s in %s: missing %q", l.Tag, file, match[1])
				}
			}
		}
	}
}

func TestBrazilianPortuguese(t *testing.T) {
	h, err := New(rangeSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path, text string
	}{
		{"/pt-br/trends", "Quantas pessoas competem por ano?"},
		{"/pt-br/privacy-policy", "Correções e solicitações de privacidade"},
		{"/pt-br/terms-of-use", "eles não são rankings oficiais"},
		{"/pt-br/data-sources", "README do arquivo de resultados"},
		{"/pt-br/about", "Frequência de recordes e tempo entre marcas"},
		{"/pt-br/events/333", "Distribuição de tempos"},
		{"/pt-br/years/2026", "O cubo mágico em 2026"},
		{"/chart-data/pt-br/trends/held.csv", "Ano,Competições\n"},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != 200 || w.Header().Get("Content-Language") != "pt-BR" || !strings.Contains(w.Body.String(), tc.text) {
			t.Errorf("%s: expected HTTP 200 in Portuguese with %q", tc.path, tc.text)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/pt-br/untranslated", nil))
	if w.Code != 404 {
		t.Error("unknown Portuguese routes must not serve English content")
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/trends", nil))
	if !strings.Contains(w.Body.String(), `hreflang="pt-BR" href="https://example.com/pt-br/trends"`) {
		t.Error("English Trends should advertise the Brazilian Portuguese alternate")
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/pt-br?year=2025", nil))
	if w.Code != 301 || w.Header().Get("Location") != "/pt-br/?year=2025" {
		t.Error("Portuguese root without trailing slash must redirect to its canonical URL")
	}
}

func TestBrazilianPortugueseProfile(t *testing.T) {
	h, err := New(profileSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/pt-br/level/person/2020TEST01", nil))
	if w.Code != 200 || w.Header().Get("Content-Language") != "pt-BR" || w.Header().Get("X-Robots-Tag") != "noindex" {
		t.Fatalf("expected a Portuguese profile that is not indexed, got HTTP %d", w.Code)
	}
	for _, text := range []string{"9 de março de 2022", "9 mar 22", "Quem participou das mesmas competições?"} {
		if !strings.Contains(w.Body.String(), text) {
			t.Errorf("missing %q", text)
		}
	}
	if strings.Contains(w.Body.String(), "%!") {
		t.Error("malformed translated placeholder")
	}
}

// TestCatalogCoverage checks every translation against the Spanish catalog,
// the most complete one, and checks that each message keeps its verbs.
func TestCatalogCoverage(t *testing.T) {
	locales, err := locale.Load()
	if err != nil {
		t.Fatal(err)
	}
	var es locale.Locale
	for _, l := range locales {
		if l.Tag == "es" {
			es = l
		}
	}
	verb := regexp.MustCompile(`%(\[\d+\])?[-+#0]*\d*(\[\d+\])?(\.\d+)?[a-zA-Z]`)
	verbs := func(s string) string {
		found := verb.FindAllString(strings.ReplaceAll(s, "%%", ""), -1)
		letters := make([]string, len(found))
		for i, v := range found {
			letters[i] = v[len(v)-1:]
		}
		slices.Sort(letters)
		return strings.Join(letters, "")
	}
	for _, l := range locales[1:] {
		for key := range es.Messages {
			if l.Messages[key] == "" {
				t.Errorf("%s catalog missing %q", l.Tag, key)
			}
		}
		for key, text := range l.Messages {
			if want := verbs(key); want != "" && verbs(text) != want {
				t.Errorf("%s: %q changes the verbs of %q", l.Tag, text, key)
			}
		}
		for key := range es.Regions {
			if l.Regions[key] == "" {
				t.Errorf("%s catalog missing region %s", l.Tag, key)
			}
		}
		for page := range es.Translated {
			if !l.Translated[page] {
				t.Errorf("%s catalog missing route %s", l.Tag, page)
			}
		}
	}
}

func TestLocalizedPageEncoding(t *testing.T) {
	h, err := New(testSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, encoding, etag string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, "/es/privacy-policy", nil)
		r.Header.Set("Accept-Encoding", encoding)
		r.Header.Set("If-None-Match", etag)
		h.ServeHTTP(w, r)
		return w
	}
	plain := request("GET", "gzip;q=0, *;q=1", "")
	gzipResponse := request("GET", "br, gzip", "")
	if plain.Header().Get("Content-Encoding") != "" || gzipResponse.Header().Get("Content-Encoding") != "gzip" ||
		gzipResponse.Header().Get("Vary") != "Accept-Encoding" || gzipResponse.Header().Get("ETag") == plain.Header().Get("ETag") {
		t.Fatal("localized HTML must vary by encoding with distinct ETags")
	}
	reader, err := gzip.NewReader(gzipResponse.Body)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	body, err := io.ReadAll(reader)
	if err != nil || string(body) != plain.Body.String() || !strings.Contains(string(body), "Aviso de privacidad") {
		t.Fatalf("gzip and identity must contain the same translated page: %v", err)
	}
	tag := gzipResponse.Header().Get("ETag")
	if w := request("GET", "gzip", tag); w.Code != 304 || w.Body.Len() != 0 {
		t.Error("matching gzip ETag should revalidate without a body")
	}
	if w := request("GET", "", tag); w.Code != 200 {
		t.Error("gzip ETag must not revalidate the plain representation")
	}
	if w := request("HEAD", "gzip", ""); w.Code != 200 || w.Body.Len() != 0 ||
		w.Header().Get("Content-Length") != gzipResponse.Header().Get("Content-Length") {
		t.Error("HEAD should have the negotiated headers without decompressing or returning the page")
	}
}

func BenchmarkLocalizedStaticPage(b *testing.B) {
	h, err := New(rangeSnapshot(), "v1", "https://example.com")
	if err != nil {
		b.Fatal(err)
	}
	for _, coding := range []string{"gzip", "identity"} {
		b.Run(coding, func(b *testing.B) {
			r := httptest.NewRequest("GET", "/es/", nil)
			r.Header.Set("Accept-Encoding", coding)
			b.ReportAllocs()
			for b.Loop() {
				h.ServeHTTP(httptest.NewRecorder(), r)
			}
		})
	}
}

func TestLocalizedComparison(t *testing.T) {
	h, err := New(rangeSnapshot(), "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path string
		want []string
	}{
		{"/es/level/333", []string{"¿Dónde se sitúa tu marca en Cube?", "Tu tiempo frente a los demás",
			"Menos de 10", "39,8\u202f%", "Descargar datos (CSV)", `href="/chart-data/es/level/333/compare.csv"`}},
		{"/chart-data/es/level/333/compare.csv", []string{"Tiempo en segundos,Proporción,Competidores", "Menos de 10,39.8%,80"}},
		{"/chart-data/level/333/compare.csv", []string{"Time in seconds,Share,People", "Under 10,39.8%,80"}},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != 200 {
			t.Fatalf("%s: HTTP %d", tc.path, w.Code)
		}
		for _, want := range tc.want {
			if !strings.Contains(w.Body.String(), want) {
				t.Errorf("%s: missing %q", tc.path, want)
			}
		}
	}
}

func TestLocalizedTrends(t *testing.T) {
	data := rangeSnapshot()
	data.GenderByYear = []snapshot.GenderYear{{Women: 15, Known: 100}, {Women: 24, Known: 200}, {Women: 4, Known: 90}}
	h, err := New(data, "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatalf("%s: HTTP %d", path, w.Code)
		}
		return w
	}
	w := get("/es/trends")
	if w.Header().Get("Content-Language") != "es" {
		t.Error("missing Spanish content language")
	}
	for _, want := range []string{
		`rel="canonical" href="https://example.com/es/trends"`,
		`hreflang="en" href="https://example.com/trends"`,
		"¿Cuántas personas compiten cada año?", "Los datos de 2026 llegan hasta la fecha de la exportación.",
		"24 de 200 competidores con género registrado", "12,0\u202f% de mujeres", "Datos insuficientes",
		`href="/chart-data/es/trends/gender.csv"`,
	} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("Spanish trends is missing %q", want)
		}
	}
	for _, id := range []string{"competitors", "held", "size", "reach", "gender"} {
		en := get("/chart-data/trends/" + id + ".csv")
		es := get("/chart-data/es/trends/" + id + ".csv")
		base, err := csv.NewReader(en.Body).ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		local, err := csv.NewReader(es.Body).ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		if local[0][0] != "Año" || !slices.EqualFunc(base[1:], local[1:], slices.Equal) {
			t.Errorf("%s: Spanish CSV changed the data or did not translate its heading", id)
		}
	}
}

func TestLocalizedEventOverview(t *testing.T) {
	data := rangeSnapshot()
	data.ResultValidAttempts = make([]uint8, len(data.ResultPerson))
	data.ResultValidAttempts[0] = 1
	data.Events[0].Name = "3x3x3 Cube"
	h, err := New(data, "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/es/events", nil))
	for _, want := range []string{
		"<h1>Speedcubing por evento</h1>", "¿Cuáles son los eventos más populares?",
		`href="/es/events/333"`, "¿Qué países acumulan más intentos válidos?",
	} {
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Errorf("Spanish overview missing %q (HTTP %d)", want, w.Code)
		}
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/chart-data/es/events/popular.csv", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Evento,Competidores\nCubo 3×3,201\n") {
		t.Errorf("unexpected Spanish popularity export (HTTP %d): %q", w.Code, w.Body.String())
	}
}

func TestLocalizedCountries(t *testing.T) {
	data := rangeSnapshot()
	data.Countries[0].Name, data.Countries[1].Name = "Spain", "Mexico"
	data.CompetitionCountry = []uint16{0, 1, 1}
	data.Events[0].Name = "3x3x3 Cube"
	h, err := New(data, "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path string
		want []string
	}{
		{"/es/countries", []string{"<h1>Speedcubing por país</h1>", `<a href="/es/countries/mexico">México</a>`}},
		{"/es/countries/mexico", []string{"México</h1>", `hreflang="en" href="https://example.com/countries/mexico"`,
			"según el país anfitrión", `href="/chart-data/es/countries/mexico/held.csv"`}},
		{"/es/countries/fastest/333/average", []string{"Países con mejores marcas en 3×3: promedio",
			`href="/es/countries/fastest/333/single"`, "Marca del puesto", `href="/chart-data/es/countries/fastest/333/average/fastest.csv"`}},
		{"/chart-data/es/countries/mexico/held.csv", []string{"Año,Competiciones\n2025,1\n2026,1\n"}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
			if w.Code != 200 || w.Header().Get("Content-Language") != "es" {
				t.Fatalf("HTTP %d, Content-Language %q", w.Code, w.Header().Get("Content-Language"))
			}
			for _, want := range tc.want {
				if !strings.Contains(w.Body.String(), want) {
					t.Errorf("missing %q", want)
				}
			}
			if strings.Contains(w.Body.String(), "%!") {
				t.Error("malformed translated placeholder")
			}
		})
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/es/countries/not-a-country", nil))
	if w.Code != 404 {
		t.Error("the country tree must not publish unknown paths")
	}
}

func TestLocalizedHome(t *testing.T) {
	data := rangeSnapshot()
	data.Events[0].Name = "3x3x3 Cube"
	h, err := New(data, "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path string
		want []string
	}{
		{"/es/", []string{"<title>Estadísticas y gráficas de speedcubing | WCA Analysis</title>",
			"Analizamos el speedcubing a partir de", `href="/es/years/2026"`, "¿Qué tan raro es bajar de 10 segundos de promedio?"}},
		{"/es/years/2026", []string{"<title>El speedcubing en 2026 | WCA Analysis</title>", "En 2026, la WCA registró",
			`hreflang="en" href="https://example.com/years/2026"`, `href="/chart-data/es/years/2026/competitions.csv"`,
			"Por mes en 2026.", "Los datos de 2026 llegan hasta la fecha de la exportación."}},
		{"/chart-data/es/years/2026/competitions.csv", []string{"Mes,Competiciones\nenero,", "\nfebrero,"}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
			if w.Code != 200 || w.Header().Get("Content-Language") != "es" {
				t.Fatalf("HTTP %d, Content-Language %q", w.Code, w.Header().Get("Content-Language"))
			}
			for _, want := range tc.want {
				if !strings.Contains(w.Body.String(), want) {
					t.Errorf("missing %q", want)
				}
			}
			if strings.Contains(w.Body.String(), "%!") {
				t.Error("malformed translated placeholder")
			}
		})
	}
}

func TestLocalizedProfile(t *testing.T) {
	data := profileSnapshot()
	data.Countries[0].ISO2 = "DE"
	data.Events[1].Name = "2x2x2 Cube"
	h, err := New(data, "v1", "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path, location string
		code           int
		want           []string
	}{
		{"/es/level", "", 200, []string{`<h1 id="profile-title">Perfil de competición`, `action="/es/level/search"`, `hreflang="es" href="https://example.com/es/level"`}},
		{"/es/level/222", "", 200, []string{"¿Dónde se sitúa tu marca en 2×2?", "Como máximo", `href="/chart-data/es/level/222/compare.csv"`}},
		{"/es/level/search?page=2020test01", "/es/level/person/2020TEST01", 303, nil},
		{"/es/level/search?page=nope", "", 400, []string{"Introduce un ID de la WCA"}},
		{"/es/level/person/2020TEST99", "", 404, []string{"Ese ID de la WCA no aparece"}},
		{"/es/level/person/2020TEST01/444", "", 404, []string{"Este perfil no tiene ningún resultado válido"}},
		{"/es/level/person/2020TEST01", "", 200, []string{
			`href="https://example.com/es/level/person/2020TEST01"`,
			`href="/es/level/person/2020TEST01/222#event-view"`, "Alemania", "10,00 s",
			"De 32 competidores, 2 igualaron o mejoraron esta marca.",
			"El punto marca el mejor promedio de P0: 10,00 segundos",
			"9 de marzo de 2022", "9 mar 22", "6,2\u202f%",
			`href="/chart-data/es/level/person/2020TEST01/progress-333.csv"`,
		}},
		{"/es/level/person/2020TEST01/shared?page=2", "", 200, []string{
			"Personas 31 a 32 de 32", "marzo de 2022", `rel="prev" href="/es/level/person/2020TEST01/shared"`,
		}},
		{"/es/level/person/2020test01/shared?page=2", "/es/level/person/2020TEST01/shared?page=2", 301, nil},
		{"/chart-data/es/level/person/2020TEST01/position-333.csv", "", 200, []string{"10.00 segundos,6.2%,2,32,Mejor marca del perfil"}},
		{"/chart-data/es/level/person/2020TEST01/progress-333.csv", "", 200, []string{"Inicio de la competición,Mejor marca hasta esa fecha", "2022-03-09,10.00 segundos"}},
		{"/chart-data/es/level/person/2020TEST01/recent-333.csv", "", 200, []string{"Porcentaje más lento que su mejor tiempo", "2022-03-09,10.00 segundos,10.00 segundos,0.0%"}},
		{"/es/level/unknown", "", 404, []string{"No encontramos la página"}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
			body := w.Body.String()
			if w.Code != tc.code || w.Header().Get("Location") != tc.location {
				t.Fatalf("got HTTP %d, location %q", w.Code, w.Header().Get("Location"))
			}
			if strings.Contains(tc.path, "/person/") && w.Code == 200 &&
				(w.Header().Get("X-Robots-Tag") != "noindex" || strings.Contains(body, `<link rel="alternate" hreflang=`)) {
				t.Error("individual profiles and CSVs should not be advertised to search engines")
			}
			if w.Code != 301 && w.Code != 303 && w.Header().Get("Content-Language") != "es" {
				t.Error("missing Spanish response header")
			}
			for _, want := range tc.want {
				if !strings.Contains(body, want) {
					t.Errorf("missing %q", want)
				}
			}
			if strings.Contains(body, "%!") {
				t.Error("malformed translated placeholder")
			}
		})
	}
}

func BenchmarkLocalizedProfile(b *testing.B) {
	h, err := New(profileSnapshot(), "v1", "https://example.com")
	if err != nil {
		b.Fatal(err)
	}
	for _, path := range []string{"/level/person/2020TEST01", "/es/level/person/2020TEST01"} {
		b.Run(path, func(b *testing.B) {
			r := httptest.NewRequest("GET", path, nil)
			for b.Loop() {
				h.ServeHTTP(httptest.NewRecorder(), r)
			}
		})
	}
}

func TestLocalizedPercent(t *testing.T) {
	var turkish, french locale.Locale
	turkish.Number.Decimal, turkish.Number.PercentFirst = ",", true
	french.Number.Decimal, french.Number.PercentSpace = ",", "\u202f"
	for _, c := range []struct {
		l          locale.Locale
		text, want string
	}{
		{turkish, "12.5%", "%12,5"},
		{turkish, "+1.2% to 30%", "+%1,2 to %30"},
		{french, "12.5%", "12,5\u202f%"},
		{locale.Locale{}, "12.5%", "12.5%"},
	} {
		if got := c.l.PercentText(c.text); got != c.want {
			t.Errorf("PercentText(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}
