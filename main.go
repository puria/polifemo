package main

import (
	"fmt"
	"log"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "World"
	}
	fmt.Fprintf(w, "<h1>Hello, %s! 👁️</h1>", name) // one eye emoji for Polifemo ;)
}

func main() {
	http.HandleFunc("/", handler)

	addr := ":8080"
	log.Printf("Polifemo is watching on %s...", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
