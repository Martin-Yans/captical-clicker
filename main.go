package main

import (
	"capital-clicker/assets"
	"capital-clicker/config"
	"capital-clicker/widget"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

// main est la fonction principale du projet. Elle commence par lire le fichier
// de configuration, puis elle charge en mémoire l'image d'une particule. Elle
// initialise ensuite la fenêtre d'affichage, puis elle crée un système de
// particules encapsulé dans un "game" et appelle la fonction RunGame qui se
// charge de faire les mise-à-jour (Update) et affichages (Draw) de manière
// régulière.
func main() {

	config.Get("config.json")
	assets.Get()
	widget.SetTresorerie(config.General.Tressorerie)

	//JFB récupération de la taille du sprite

	ebiten.SetWindowTitle(config.General.WindowTitle)
	ebiten.SetWindowSize(config.General.WindowSizeX, config.General.WindowSizeY)
	ebiten.SetMaxTPS(60)
	assets.LoadInvestmentsImages()
	widget.InitInvestmentsInterface()
	g := game{}

	err := ebiten.RunGame(&g)
	if err != nil {
		log.Print(err)
	}

}
