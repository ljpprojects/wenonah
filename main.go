package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/{path...}", func(w http.ResponseWriter, r *http.Request) {
		p := r.PathValue("path")
		fmt.Println("path:", p)

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(p))
	})

	log.Fatal(http.ListenAndServe(":8448", mux))
}
