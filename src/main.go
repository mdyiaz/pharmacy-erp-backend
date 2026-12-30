package main

import (
	"log"
	"net/http"

	"pharmacy-erp-backend/src/layers"
)

func main() {
	mux := layers.NewRouter(nil)
	log.Fatal(http.ListenAndServe(":8080", mux))
}
