package main

import (
	"log"
	"net/http"
)

const PORT = ":8080"

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello from our server"))
	})

	server := &http.Server{
		Addr:    PORT,
		Handler: mux,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatalln("Something went  wrong while was starting the server: ", err)
	}
}
