package main

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo"

	"myocr/internal/app"
)

//go:embed resources/icon.png
var iconPNG []byte

//go:embed resources/icon-dev.png
var iconDevPNG []byte

func main() {
	icon := iconPNG
	if mygo.IsDev() {
		icon = iconDevPNG
	}
	if err := app.Run(icon); err != nil {
		log.Fatal(err)
	}
}
