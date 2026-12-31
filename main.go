package main

import (
	"github.com/BirchNorman/tracker/data"
)

func main() {
	data.ExportJSON(data.Motions, "motions.json")
}
