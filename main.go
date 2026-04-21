package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"rpsweb/handlers"
)

func main() {
	// Obtener el directorio de trabajo absoluto para que los paths
	// funcionen sin importar desde donde air ejecuta el binario
	wd, err := os.Getwd()
	if err != nil {
		log.Fatal("No se pudo obtener el directorio de trabajo:", err)
	}

	router := http.NewServeMux()

	staticDir := filepath.Join(wd, "static")
	fs := http.FileServer(http.Dir(staticDir))
	router.Handle("/static/", http.StripPrefix("/static/", fs))

	router.HandleFunc("/", handlers.Index)
	router.HandleFunc("/new", handlers.NewGame)
	router.HandleFunc("/game", handlers.Game)
	router.HandleFunc("/play", handlers.Play)
	router.HandleFunc("/about", handlers.About)

	port := ":8080"
	log.Println("Servidor escuchando en http://localhost" + port)
	log.Fatal(http.ListenAndServe(port, router))
}
