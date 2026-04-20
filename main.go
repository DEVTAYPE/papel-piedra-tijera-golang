package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hola mundo")
	})

	port := ":8080"
	http.ListenAndServe(port, nil)
	fmt.Println("El servidor escuchando en http://localhost:8080")
}
