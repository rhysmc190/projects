package main

import (
	"fmt"
	"log"
	"net/http"
	"html/template"
)

func main() {
	// Parse templates
	tmpl := template.Must(template.New("").ParseGlob("templates/*.html"))

	router := http.NewServeMux()

	// Handle Static Files
	static := http.FileServer(http.Dir("./static"))
	router.Handle("GET /static/", http.StripPrefix("/static", static))


	router.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		log.Println("doing the thing")
		tmpl.ExecuteTemplate(w, "home.html", nil)
	})

	server := http.Server{
		Addr: ":8080",
		Handler: router,
	}

	fmt.Println("Server listening on port :8080")
	server.ListenAndServe()
}