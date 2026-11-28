package main

import (
	"fmt"
	"log"
	"net/http"
)

func greeting(name string) string { return "Hello, " + name + " from Tidegate CI" }

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, greeting("world")) })
	log.Fatal(http.ListenAndServe(":8080", nil))
}
