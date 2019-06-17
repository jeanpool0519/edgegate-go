package main

import (
	"log"
	"net/http"

	"github.com/jeanpool0519/edgegate-go/internal/server"
)

func main() {
	mux := server.NewMux()
	log.Println("edgegate listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
