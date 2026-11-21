package main

import "net/http"

func main() {

	mux := http.NewServeMux()
	server := http.Server{
		Handler: mux,
		Addr:    ":6004",
	}

	server.ListenAndServe()
}
