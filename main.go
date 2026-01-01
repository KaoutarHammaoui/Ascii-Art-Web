package main

import (
	"net/http"

	"piscine/Endpoints"
)

func main() {
	http.HandleFunc("/", piscine.Home)
	http.Handle("/boots/", http.StripPrefix("/boots/", http.FileServer(http.Dir("./boots/bootstrap-5.3.8-dist"))))
	http.ListenAndServe(":8080", nil)

	http.HandleFunc("/ascii-art",piscine.Result)
}
