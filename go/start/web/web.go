package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
)

var count int
var mu sync.Mutex

func main() {
	http.HandleFunc("/", handleFunc1)
	http.HandleFunc("/count", handleFunc2)
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}

func handleFunc1(r http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(r, "%s", req.URL.Path)
}

func handleFunc2(r http.ResponseWriter, req *http.Request) {
	mu.Lock()
	count++
	fmt.Fprintf(r, "%d", count)
	mu.Unlock()
}
