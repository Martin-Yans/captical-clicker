package widget

import (
	"capital-clicker/assets"
	"capital-clicker/config"
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

var CurrentInvestsLevel = make(map[int]int)
var hovercount int = -1
var OutilsMultiplier float64 = 1
var TransportMultiplier float64 = 1

const (
	LOCATION_Y            = 40
	MARGE_LEFT_INVESTMENT = 50
)

/* Strcture de base d'un investissement à un niveau donné : il est vendu à un tel niveau, pour tel prix, et affiche telle description */
type InvestmentLevel struct {
	Description string
	Price       Price
	Level       int
}

/* Structure qui va rassembler tout les InvestmentLevel et les ranger par type/Name : Outils, R&D etc... */
type InvestmentCategory struct {
	Name        string
	Investments []InvestmentLevel
}

var InvestmentsConfig = []InvestmentCategory{
	{
		Name: "Outils",
		Investments: []InvestmentLevel{
			{Description: "Réduit le coût des marchandises de 10%", Price: Price{Amount: 200, Multiplier: 1}, Level: 1},
			{Description: "Réduit le coût des marchandises de 20%", Price: Price{Amount: 18000, Multiplier: 1}, Level: 2},
			{Description: "Réduit le coût des marchandises de 30%", Price: Price{Amount: 1200000, Multiplier: 1}, Level: 3},
		},
	},

	{
		Name: "R&D",
		Investments: []InvestmentLevel{
			{Description: "Débloque la marchandise : Enceinte Portable", Price: Price{Amount: 400, Multiplier: 1}, Level: 1},
			{Description: "Débloque la marchandise : Bracelet Connecté", Price: Price{Amount: 2000, Multiplier: 1}, Level: 2},
			{Description: "Débloque la marchandise : Console", Price: Price{Amount: 6400, Multiplier: 1}, Level: 3},
			{Description: "Débloque la marchandise : Smartphone", Price: Price{Amount: 25000, Multiplier: 1}, Level: 4},
			{Description: "Débloque la marchandise : Casque VR", Price: Price{Amount: 60000, Multiplier: 1}, Level: 5},
			{Description: "Débloque la marchandise : PC Portable", Price: Price{Amount: 150000, Multiplier: 1}, Level: 6},
			{Description: "Débloque la marchandise : Drone Pro", Price: Price{Amount: 450000, Multiplier: 1}, Level: 7},
			{Description: "Débloque la marchandise : Serveur Quantique", Price: Price{Amount: 1500000, Multiplier: 1}, Level: 8},
			{Description: "Débloque la marchandise : Robot IA", Price: Price{Amount: 6000000, Multiplier: 1}, Level: 9},
		},
	},
	{
		Name: "Vehicules",
		Investments: []InvestmentLevel{
			{Description: "Augmente les prix de vente de 10%", Price: Price{Amount: 1200, Multiplier: 1}, Level: 1},
			{Description: "Augmente les prix de vente de 20%", Price: Price{Amount: 55000, Multiplier: 1}, Level: 2},
			{Description: "Augmente les prix de vente de 30%", Price: Price{Amount: 3500000, Multiplier: 1}, Level: 3},
		},
	},
	{
		Name: "Entrepôt",
		Investments: []InvestmentLevel{
			{Description: "Divise les frais de stockage par 2", Price: Price{Amount: 4500, Multiplier: 1}, Level: 1},
			{Description: "Divise les frais de stockage par 4", Price: Price{Amount: 350000, Multiplier: 1}, Level: 2},
		},
	},

	{
		Name: "Conseiller",
		Investments: []InvestmentLevel{
			{Description: "Réduit les chances d'évènements négatifs de 50%", Price: Price{Amount: 12000, Multiplier: 1}, Level: 1},
			{Description: "Réduit les chances d'événements négatifs de 75%", Price: Price{Amount: 800000, Multiplier: 1}, Level: 2},
		},
	},
}

/* La variable CatalogueImages crée dans /assets est un tableau d'ebiten.Images . La var ImagesIndices ci-dessous va recuperer les indices des photos de CatalogueImages et les regroupe par famille.*/
var ImagesIndices = map[int][]int{
	0: {0, 5, 10},
	1: {1, 6, 11, 13, 14, 15, 16, 17, 18}, /*Cela veut dire que les images d'indice [1][6] etc... sont des images de la même catégorie, ici r&d */
	2: {2, 7, 12},
	3: {3, 8},
	4: {4, 9},
}

/*getGoodImageIndice() prend en argument deux entiers : le premier sert à selectionner l'élément de la map qu'on veut. Le deuxième sert à selectionner l'indice que l'on veut dans cet élément de la map*/
func getGoodImageIndice(i int, level int) *ebiten.Image {
	groupIndices, ok := ImagesIndices[i]
	if !ok {
		return nil
	}

	getIndexByLevel := level - 1

	if getIndexByLevel >= len(groupIndices) {
		getIndexByLevel = len(groupIndices) - 1
	}

	goodIndex := groupIndices[getIndexByLevel]
	if goodIndex < 0 || goodIndex >= len(assets.CatalogueImages) {
		return nil
	}
	return assets.CatalogueImages[goodIndex]

}

/* drawInvestmentsImages() prend en argument le screen du jeu, une ebiten.Image (celle que l'on veut afficher), des coords x/y pour placer l'image dans le jeu, et w/h pour les dimensions de l'image */
func drawInvestmentsImages(screen *ebiten.Image, image *ebiten.Image, x, y, w, h float64) {

	iw, ih := image.Bounds().Dx(), image.Bounds().Dy()

	scaleX := w / float64(iw)
	scaleY := h / float64(ih)
	scale := scaleX
	if scaleY < scaleX {
		scale = scaleY
	}
	params := &ebiten.DrawImageOptions{}
	params.GeoM.Scale(scale, scale)

	longueur := float64(iw) * scale
	hauteur := float64(ih) * scale
	params.GeoM.Translate(x+(w-longueur)/2, y+(h-hauteur)/2)
	screen.DrawImage(image, params)

}

/*
	drawInvestmentsInfos() s'occupe d'afficher les descriptions des améliorations à droite de la zone des carrés cliquables. Elle se sert d"une variable globale, hovercount initialisée à -1.

Donc dans l'état normal, la fonction return dès la première condition. Mais si dans la fonction updateInterface() située plus bas, la position de notre curseur est detectée sur une case, hovercount devient != 0 et la suite de la fonction est possible.
On definit ensuite la zone d'affichage du texte, on verifie si il existe une amélioration prochaine, et on print la description et le prix.const
Si le niveau maximum d'une amélioration a été acheté, on n'affiche plus le prix, seulement la description, pour rappeler au joueur ce qu'il a acheté.
*/
func drawInvestmentsInfos(screen *ebiten.Image) {

	if hovercount == -1 {
		return
	}

	actualInvestment := InvestmentsConfig[hovercount].Investments
	current := CurrentInvestsLevel[hovercount]
	max := len(actualInvestment)

	x := config.General.WindowSizeX * 11 / 16
	y := LOCATION_Y
	if current < max && GetTresorerie() >= actualInvestment[current].Price.Amount {
		next := actualInvestment[current]
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%s\nCoût d'achat : %d $", next.Description, int(next.Price.Amount)), x, y)
		return
	}
	final := actualInvestment[max-1]
	if current >= max {
		ebitenutil.DebugPrintAt(screen, final.Description, x, y)
	}
}

/*InitInvestmentsInterface() est appelée dans main() et définit qu'au début du jeu, tous les investissements sont au niveau 0, et que ceux qui sont achetables sont au niveau 0+1 : logique...*/
func InitInvestmentsInterface() {
	for indexOfInvestment := range InvestmentsConfig {
		CurrentInvestsLevel[indexOfInvestment] = 0
	}
}

/* isOnButton() detecte simplement si le curseur de la souris est placé sur les coordonnées passées en argument --> idéal pour afficher les descriptions au survol ou detecter l'achat au clic. */
func isOnButton(w, h, x, y float64) bool {
	indx, indy := ebiten.CursorPosition()
	return float64(indx) >= x && float64(indx) <= x+w && float64(indy) >= y && float64(indy) <= y+h
}

/* hasAnyAffordableInvestment() vérifie si l'utilisateur a assez d'argent pour au moins un investissement */
func hasAnyAffordableInvestment() bool {
	for indexOfInvestment := range InvestmentsConfig {
		lvl := CurrentInvestsLevel[indexOfInvestment]
		list := InvestmentsConfig[indexOfInvestment].Investments
		if lvl >= len(list) {
			continue
		}
		next := list[lvl]
		price := next.Price.Amount
		if GetTresorerie() >= price {
			return true
		}
	}
	return false
}

/* drawNoMoneyMessage() affiche un message au centre de la zone d'investissement quand l'utilisateur n'a pas assez d'argent */
func drawNoMoneyMessage(screen *ebiten.Image) {
	message := "Vous avez besoin de plus d'argent pour pouvoir débloquer un investissement"

	investmentAreaStartX := WidthLineLocation + MARGE_LEFT_INVESTMENT
	investmentAreaEndX := float64(config.General.WindowSizeX)
	investmentAreaCenterX := (investmentAreaStartX + investmentAreaEndX) / 2

	textWidth := len(message) * 6
	textX := int(investmentAreaCenterX) - textWidth/2

	textY := LOCATION_Y + int(float64(config.General.WindowSizeY)/16/2) - 20

	ebitenutil.DebugPrintAt(screen, message, textX, textY)
}

/* drawInvestmentsInterface() centralise les différentes fonctions de dessin ci-dessus pour tout afficher, et elle est appelée dans Draw(). Elle definit les coordonnées d'affichage des 5 améliorations cliquables. Elles sont affichées avec le niveau correspondant à l'état du jeu. Si une amélioration coûte trop cher, elle n'est pas affichée*/
func drawInvestmentsInterface(screen *ebiten.Image) {
	hasAffordable := false

	for indexOfInvestment := range InvestmentsConfig {
		lvl := CurrentInvestsLevel[indexOfInvestment]
		list := InvestmentsConfig[indexOfInvestment].Investments
		if lvl >= len(list) {
			x, y, w, h := getButtonDimensions(indexOfInvestment)
			img := getGoodImageIndice(indexOfInvestment, lvl)
			if img != nil {
				drawInvestmentsImages(screen, img, x, y, w, h)
			}
			hasAffordable = true
			continue
		}
		next := list[lvl]
		price := next.Price.Amount
		if GetTresorerie() < price {
			continue
		}
		hasAffordable = true
		x, y, w, h := getButtonDimensions(indexOfInvestment)
		img := getGoodImageIndice(indexOfInvestment, lvl+1)
		if img != nil {
			drawInvestmentsImages(screen, img, x, y, w, h)
		}
	}

	if !hasAffordable {
		drawNoMoneyMessage(screen)
	}

	drawInvestmentsInfos(screen)
}

/* UpdateInterface() contient la logique de la partie investissements. Elle detecte le survol des cases, passe d'un niveau à l'autre si on achète une amélioration. Fonction en cours de remplissage.*/
func UpdateInterface() {

	for indexOfInvestment := range InvestmentsConfig {
		x, y, w, h := getButtonDimensions(indexOfInvestment)
		if isOnButton(w, h, x, y) {
			hovercount = indexOfInvestment
			if isLeftClickJustPressed() {
				count := CurrentInvestsLevel[indexOfInvestment]
				top := len(InvestmentsConfig[indexOfInvestment].Investments)
				if count >= top {
					return
				}
				nextInvestment := InvestmentsConfig[indexOfInvestment].Investments[count]
				price := nextInvestment.Price.Amount

				if GetTresorerie() >= price {
					AddTresorerie(-price)
					CurrentInvestsLevel[indexOfInvestment]++
					whichInvestPlayerBought(indexOfInvestment, CurrentInvestsLevel[indexOfInvestment])

				}
			}
			return
		} else {
			hovercount = -1
		}
	}
}

func getButtonDimensions(index int) (x, y, w, h float64) {
	x = WidthLineLocation + MARGE_LEFT_INVESTMENT + float64(index)*80
	y = LOCATION_Y
	w = float64((config.General.WindowSizeX)) / 20
	h = float64((config.General.WindowSizeY)) / 16
	return
}

func OutilsBuy(lvl int) {
	switch lvl {
	case 1:
		OutilsMultiplier = 0.9
	case 2:
		OutilsMultiplier = 0.8
	case 3:
		OutilsMultiplier = 0.7
	default:
		OutilsMultiplier = 1.0
	}

}

func GetRnD(lvl int) string {

	switch lvl {
	case 1:
		return "Enceinte_Portable"
	case 2:
		return "Bracelet_Connecté"
	case 3:
		return "Console_Portable"
	case 4:
		return "Smartphone"
	case 5:
		return "Casque_VR"
	case 6:
		return "PC_Portable"
	case 7:
		return "Drone_Pro"
	case 8:
		return "Serveur_Quantique"
	case 9:
		return "Robot_IA"
	}

	return ""
}

func RnDBuy(lvl int) {
	newMerch := GetRnD(lvl)
	if newMerch == "" {
		return
	}
	newSlot := findLowestPriceMerch()

	sellReplacedProductStock(newSlot)

	setDefaultProduct(newMerch, newSlot)
	UpdateDefaultProduct()
}

func TransportBuy(lvl int) {
	switch lvl {
	case 1:
		TransportMultiplier = 1.1
	case 2:
		TransportMultiplier = 1.2
	case 3:
		TransportMultiplier = 1.3
	default:
		TransportMultiplier = 1.0
	}
}

var coeffEntrepot float64 = 1

func EntrepotBuy(lvl int) {
	switch lvl {
	case 1:
		coeffEntrepot = 0.5
	case 2:
		coeffEntrepot = 0.25
	}

}

var coeffLuck float64 = 1

func ConseillerBuy(lvl int) {
	switch lvl {
	case 1:
		coeffLuck = 0.5
	case 2:
		coeffLuck = 0.25
	}
}

func whichInvestPlayerBought(index int, lvl int) {
	switch index {

	case 0:
		OutilsBuy(lvl)
	case 1:
		RnDBuy(lvl)
	case 2:
		TransportBuy(lvl)
	case 3:
		EntrepotBuy(lvl)
	case 4:
		ConseillerBuy(lvl)
	}
}

func findLowestPriceMerch() int {
	lowestIndex := 0
	lowestPrice := getPrice(ProductionConfig[DefaultProduc[0]].Items, KeyProduction)

	for i := 1; i < 3; i++ {
		newID := DefaultProduc[i]
		newPrice := getPrice(ProductionConfig[newID].Items, KeyProduction)
		if newPrice < lowestPrice {
			lowestPrice = newPrice
			lowestIndex = i
		}
	}
	return lowestIndex
}

func sellReplacedProductStock(slotIndex int) {
	if slotIndex < 0 || slotIndex >= len(DefaultProduc) {
		return
	}

	currentProdID := DefaultProduc[slotIndex]
	if currentProdID < 0 || currentProdID >= len(ProductionConfig) {
		return
	}

	currentStock := GetStock(slotIndex)
	if currentStock <= 0 {
		return
	}

	currentProduct := ProductionConfig[currentProdID].Items
	if currentProduct == nil || currentProduct.Coust[KeySell] == nil {
		return
	}

	minSellPrice := currentProduct.Coust[KeySell].Min

	totalRevenue := float64(currentStock) * minSellPrice
	AddTresorerie(totalRevenue)
	SetStock(slotIndex, 0)
}
