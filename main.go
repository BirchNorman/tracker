package main

import (
	"log"
	"os"
	"text/template"

	"github.com/BirchNorman/tracker/data"
)

func main() {
	data.ExportJSON(data.Motions, "motions.json")
	t, err := template.ParseFiles("templates/index.html")
	if err != nil {
		log.Fatalf("Parse Files error: %s", err)
	}
	file, err := os.Create("dist/index.html")
	if err != nil {
		log.Fatalf("Create error: %s", err)
	}
	err = t.Execute(file, data.Motions)
	if err != nil {
		log.Fatalf("Execute error: %s", err)
	}
}
