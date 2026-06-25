package main

import (
	"log"
	"net/http"
)

const PORT = ":8080"

func main() {
	mux := Router()

	server := &http.Server{
		Addr:    PORT,
		Handler: mux,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatalln("Something went  wrong while was starting the server: ", err)
	}
}
