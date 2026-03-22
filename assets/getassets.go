package assets

import (
	"image/png"
	_ "image/png"
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

// ParticleImage est une variable globale pour stocker l'image d'une particule
// BackGroundImage est l'image utilisée pour le fond de l'interface
var BackGroundImage *ebiten.Image

// DangerImage est l'image utilisée pour l'overlay de danger (game over)
var DangerImage *ebiten.Image

var CatalogueImages []*ebiten.Image

func loadImage(path string) *ebiten.Image {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		panic(err)
	}

	return ebiten.NewImageFromImage(img)
}

func LoadInvestmentsImages() {
	CatalogueImages = []*ebiten.Image{
		loadImage("assets/icones_investissements/outil_lvl1.png"),
		loadImage("assets/icones_investissements/r&d_lvl1.png"),
		loadImage("assets/icones_investissements/transport_lvl1.png"),
		loadImage("assets/icones_investissements/entrepôt_lvl1.png"),
		loadImage("assets/icones_investissements/conseiller_lvl1.png"),
		loadImage("assets/icones_investissements/outil_lvl2.png"),
		loadImage("assets/icones_investissements/r&d_lvl2.png"),
		loadImage("assets/icones_investissements/transport_lvl2.png"),
		loadImage("assets/icones_investissements/entrepôt_lvl2.png"),
		loadImage("assets/icones_investissements/conseiller_lvl2.png"),
		loadImage("assets/icones_investissements/outil_lvl3.png"),
		loadImage("assets/icones_investissements/r&d_lvl3.png"),
		loadImage("assets/icones_investissements/transport_lvl3.png"),
		loadImage("assets/icones_investissements/r&d_lvl4.png"),
		loadImage("assets/icones_investissements/r&d_lvl5.png"),
		loadImage("assets/icones_investissements/r&d_lvl6.png"),
		loadImage("assets/icones_investissements/r&d_lvl7.png"),
		loadImage("assets/icones_investissements/r&d_lvl8.png"),
		loadImage("assets/icones_investissements/r&d_lvl9.png"),
	}

}

// Get charge en mémoire l'image de la particule. (particle.png)
// Vous pouvez changer cette image si vous le souhaitez, et même en proposer
// plusieurs, qu'on peut choisir via le fichier de configuration. Cependant
// ceci n'est pas du tout central dans le projet et ne devrait être fait que
// si vous avez déjà bien avancé sur tout le reste.
func Get() {
	var err error
	BackGroundImage, _, err = ebitenutil.NewImageFromFile("assets/Carré_gris.png")
	if err != nil {
		log.Fatal("Problem while loading particle image: ", err)
	}
	DangerImage, _, err = ebitenutil.NewImageFromFile("assets/danger_gradient_smoothed.png")
	if err != nil {
		log.Fatal("Problem while loading danger image: ", err)
	}
}
