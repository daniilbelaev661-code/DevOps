package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func main() {
	backendURL, err := url.Parse("http://backend:8080")
	if err != nil {
		log.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(backendURL)
	http.Handle("/api/", proxy)
	http.Handle("/", http.FileServer(http.Dir(".")))
	log.Println("Frontend 2.0 running on :3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
