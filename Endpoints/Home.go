package piscine

import (
	"net/http"
	"text/template"
)

var templates = template.Must(template.ParseFiles(
	"templates/index.html",
	"templates/result.html",
))

func Home(w http.ResponseWriter, r *http.Request) {
	err := templates.ExecuteTemplate(w, "index.html", nil)
	if err != nil {
		http.Error(w, "Error", 500)
		return
	}
}
