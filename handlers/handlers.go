package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"rpsweb/rps"
	"strconv"
)

var (
	templateDir  string
	templateBase string
)

func init() {
	wd, err := os.Getwd()
	if err != nil {
		log.Fatal("No se pudo obtener el directorio de trabajo:", err)
	}
	templateDir = filepath.Join(wd, "templates") + string(filepath.Separator)
	templateBase = filepath.Join(wd, "templates", "base.html")
}

type GamePlayer struct {
	Name string
}

var player GamePlayer

func Index(w http.ResponseWriter, r *http.Request) {
	restartValue()
	renderTemplate(w, "index.html", nil)
}

func NewGame(w http.ResponseWriter, r *http.Request) {
	restartValue()
	renderTemplate(w, "new-game.html", nil)
}

func Game(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodPost {
		err := r.ParseForm()
		if err != nil {
			log.Println(err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		player.Name = r.Form.Get("name")
	}

	if player.Name == "" {
		http.Redirect(w, r, "/new", http.StatusSeeOther)
		return
	}

	renderTemplate(w, "game.html", player)
}

func Play(w http.ResponseWriter, r *http.Request) {

	playerChoice := r.URL.Query().Get("choice")
	playerChoiceInt, _ := strconv.Atoi(playerChoice)
	result := rps.PlayRound(playerChoiceInt)

	fmt.Println(result)
	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Println(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(out)
}

func About(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "about.html", nil)
}

func renderTemplate(w http.ResponseWriter, page string, data any) {
	tpl := template.Must(template.ParseFiles(templateBase, templateDir+page))

	err := tpl.ExecuteTemplate(w, "base", data)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func restartValue() {
	player.Name = ""
	rps.ComputerScore = 0
	rps.PlayerSore = 0
}
