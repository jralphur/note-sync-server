package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", syncServer)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
