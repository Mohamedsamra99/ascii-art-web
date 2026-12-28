package main

import (
	"ascii-art-web/engine"
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strings"
)

type PageData struct {
	Text   string
	Banner string
	Output string
	Error  string
}

func main() {
	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", newMux()))
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", homeHandler)
	mux.HandleFunc("POST /ascii-art", generateHandler)

	mux.Handle("GET /static/", http.StripPrefix("/static/",
		http.FileServer(http.Dir("Ui/html/templates/static"))))

	return mux
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Banner: "standard",
	}

	renderPage(w, data, http.StatusOK)
}

func generateHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 65536)

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form submission", http.StatusBadRequest)
		return
	}

	data := PageData{
		Text:   r.PostForm.Get("text"),
		Banner: r.PostForm.Get("banner"),
	}

	if data.Text == "" {
		data.Error = "Please enter some text."
		renderPage(w, data, http.StatusBadRequest)
		return
	}

	// Convert browser line breaks to the engine's literal newline format.
	input := strings.ReplaceAll(data.Text, "\r\n", "\n")
	input = strings.ReplaceAll(input, "\r", "\n")
	input = strings.ReplaceAll(input, "\n", "\\n")

	art, err := engine.Generate(input, data.Banner)

	if err != nil {
		data.Error = err.Error()
		renderPage(w, data, http.StatusBadRequest)
		return
	}

	data.Output = art

	renderPage(w, data, http.StatusOK)
}

func renderPage(w http.ResponseWriter, data PageData, status int) {
	tmpl, err := template.ParseFiles("Ui/html/templates/index.html")

	if err != nil {
		log.Println(err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	var output bytes.Buffer

	if err := tmpl.Execute(&output, data); err != nil {
		log.Println(err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	w.Write(output.Bytes())
}
