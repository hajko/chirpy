package main

import(
    "net/http"
)

func main() {
    mux := http.NewServeMux()
    my_server := &http.Server{Addr: ":8080", Handler: mux}
    my_server.ListenAndServe()
}

