package main

import (
	//"io"
	"net/http"
	"net/http/httptest"
	//"strings"
	"testing"
)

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

/*func TestLandingPageRenders(t *testing.T) {
	t.Chdir("..")
	recorder := httptest.NewRecorder()
	newMux().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	response := recorder.Result()
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d", response.StatusCode, http.StatusOK)
	}
	if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/html;") && got != "text/html" {
		t.Errorf("Content-Type = %q, want text/html", got)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	for _, want := range []string{
		"<title>Home - ASCII Art</title>",
		"Welcome to the ASCII Art Home Page",
	} {
		if !strings.Contains(string(body), want) {
			t.Errorf("landing page is missing %q", want)
		}
	}
}*/
