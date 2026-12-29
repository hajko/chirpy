package main

import(
    "net/http"
)

func main() {
    mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(".")))
    my_server := &http.Server{Addr: ":8080", Handler: mux}
    my_server.ListenAndServe()
}

