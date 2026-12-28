package main

import (
	"ascii-art-web/engine"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func testRequest(mux http.Handler, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}

func testSubmit(mux http.Handler, text, banner string) *httptest.ResponseRecorder {
	return testRequest(mux, http.MethodPost, "/ascii-art", url.Values{"text": {text}, "banner": {banner}}.Encode())
}

func testOutput(t *testing.T, body string) string {
	t.Helper()
	_, after, ok := strings.Cut(body, `<pre id="output">`)
	if !ok {
		t.Fatal("missing output area")
	}
	out, _, ok := strings.Cut(after, "</pre>")
	if !ok {
		t.Fatal("missing output closing tag")
	}
	return html.UnescapeString(strings.TrimPrefix(out, "\n"))
}

func TestRoutes(t *testing.T) {
	t.Chdir("..")
	mux := newMux()
	for _, tc := range []struct {
		name, method, path string
		status             int
	}{
		{"homepage", "GET", "/", 200},
		{"head", "HEAD", "/", 200},
		{"missing", "GET", "/missing", 404},
		{"wrong_home_method", "POST", "/", 405},
		{"wrong_generate_method", "GET", "/ascii-art", 405},
		{"static_css", "GET", "/static/style.css", 200},
		{"missing_static", "GET", "/static/missing.css", 404},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := testRequest(mux, tc.method, tc.path, "")
			if w.Code != tc.status {
				t.Fatalf("status %d, want %d", w.Code, tc.status)
			}
			if tc.status == 405 && w.Header().Get("Allow") == "" {
				t.Fatal("missing Allow header")
			}
			if tc.name == "static_css" && !strings.Contains(w.Header().Get("Content-Type"), "text/css") {
				t.Fatalf("wrong CSS Content-Type %q", w.Header().Get("Content-Type"))
			}
		})
	}
}

func TestLandingPageRenders(t *testing.T) {
	t.Chdir("..")
	w := testRequest(newMux(), "GET", "/", "")
	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("unexpected Content-Type %q", w.Header().Get("Content-Type"))
	}
	for _, want := range []string{
		"<title>ASCII Art Web</title>",
		`method="POST"`,
		`action="/ascii-art"`,
		`name="text"`,
		`name="banner"`,
		`type="submit"`,
		`value="standard" selected`,
		`id="output"`,
	} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("homepage missing %q", want)
		}
	}
}

func TestGenerateAllBanners(t *testing.T) {
	t.Chdir("..")
	mux := newMux()
	for _, banner := range []string{"standard", "shadow", "thinkertoy"} {
		t.Run(banner, func(t *testing.T) {
			text := " Hello <&> "
			expected, err := engine.Generate(text, banner)
			if err != nil {
				t.Fatal(err)
			}
			w := testSubmit(mux, text, banner)
			if w.Code != 200 {
				t.Fatalf("status %d, want 200", w.Code)
			}
			if got := testOutput(t, w.Body.String()); got != expected {
				t.Errorf("output mismatch: got %d bytes, expected %d bytes", len(got), len(expected))
			}
			if !strings.Contains(html.UnescapeString(w.Body.String()), text) {
				t.Error("original input not preserved")
			}
			if !strings.Contains(w.Body.String(), `value="`+banner+`" selected`) {
				t.Error("banner selection not preserved")
			}
			if !strings.Contains(w.Body.String(), "&lt;&amp;&gt;") {
				t.Error("special input not escaped in HTML")
			}
		})
	}
}

func TestFormErrors(t *testing.T) {
	t.Chdir("..")
	mux := newMux()
	for _, tc := range []struct{ name, text, banner, expected string }{
		{"empty", "", "standard", "Please enter some text."},
		{"unsupported_banner", "Hello", "unknown", "unknown banner"},
		{"unsupported_character", "é", "shadow", "invalid character"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := testSubmit(mux, tc.text, tc.banner)
			if w.Code != 400 {
				t.Fatalf("status %d, want 400", w.Code)
			}
			if !strings.Contains(html.UnescapeString(w.Body.String()), tc.expected) {
				t.Errorf("missing error %q", tc.expected)
			}
			if tc.text != "" && !strings.Contains(html.UnescapeString(w.Body.String()), tc.text) {
				t.Error("input not preserved")
			}
			if tc.banner == "shadow" && !strings.Contains(w.Body.String(), `value="shadow" selected`) {
				t.Error("valid banner not preserved")
			}
			if w := testSubmit(mux, "OK", "standard"); w.Code != 200 {
				t.Fatalf("server did not recover: status %d", w.Code)
			}
		})
	}
	t.Run("malformed_form", func(t *testing.T) {
		if w := testRequest(mux, "POST", "/ascii-art", "text=%zz"); w.Code != 400 {
			t.Fatalf("status %d, want 400", w.Code)
		}
	})
	t.Run("oversized_form", func(t *testing.T) {
		if w := testRequest(mux, "POST", "/ascii-art", "text="+strings.Repeat("x", 65537)); w.Code != 400 {
			t.Fatalf("status %d, want 400", w.Code)
		}
	})
}

func TestMissingTemplate(t *testing.T) {
	t.Chdir(t.TempDir())
	w := testRequest(newMux(), "GET", "/", "")
	if w.Code != 500 {
		t.Fatalf("status %d, want 500", w.Code)
	}
}

func TestLiteralNewline(t *testing.T) {
	t.Chdir("..")
	text := "First\\nSecond"
	expected, err := engine.Generate(text, "standard")
	if err != nil {
		t.Fatal(err)
	}
	w := testSubmit(newMux(), text, "standard")
	if w.Code != 200 {
		t.Fatalf("status %d, want 200", w.Code)
	}
	if got := testOutput(t, w.Body.String()); got != expected {
		t.Fatal("output mismatch")
	}
}

func TestMultilineInput(t *testing.T) {
	t.Chdir("..")
	mux := newMux()

	cases := []struct {
		name, text, encoded string
	}{
		{"LF", "First\nSecond", "First\\nSecond"},
		{"CRLF", "First\r\nSecond", "First\\nSecond"},
		{"CR", "First\rSecond", "First\\nSecond"},
		{"mixed", "First\r\nSecond\nThird\rFourth", "First\\nSecond\\nThird\\nFourth"},
		{"blank_line", "First\n\nSecond", "First\\n\\nSecond"},
		{"leading_trailing", "\nFirst\n", "\\nFirst\\n"},
		{"newlines_only", "\r\n\n", "\\n\\n"},
	}

	for _, banner := range []string{"standard", "shadow", "thinkertoy"} {
		for _, tc := range cases {
			t.Run(banner+"/"+tc.name, func(t *testing.T) {
				expected, err := engine.Generate(tc.encoded, banner)
				if err != nil {
					t.Fatal(err)
				}
				w := testSubmit(mux, tc.text, banner)
				if w.Code != http.StatusOK {
					t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
				}
				if got := testOutput(t, w.Body.String()); got != expected {
					t.Fatalf("multiline output mismatch: got %q, want %q", got, expected)
				}

				// Confirm that the original (not converted) input is rendered in the form.
				_, rest, ok := strings.Cut(w.Body.String(), "<textarea id=\"text\" name=\"text\" rows=\"3\" required>\n")
				if !ok {
					t.Fatal("missing textarea")
				}
				original, _, ok := strings.Cut(rest, "</textarea>")
				if !ok || html.UnescapeString(original) != tc.text {
					t.Fatalf("original input changed: got %q, want %q", html.UnescapeString(original), tc.text)
				}
			})
		}
	}
}

func TestLandingPageResponds(t *testing.T) {
	// go test runs from server/. The template path is relative to the repo root.
	t.Chdir("..")
	server := httptest.NewServer(newMux())
	t.Cleanup(server.Close)

	response, err := server.Client().Get(server.URL + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d", response.StatusCode, http.StatusOK)
	}
}
