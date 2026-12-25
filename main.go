package main

import (
	"net/http"
)

func main() {
	const port = "8080"
	const rootPath = "."

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(rootPath)))

	server := &http.Server{
		Addr:    port,
		Handler: mux,
	}
	server.ListenAndServe()
}
