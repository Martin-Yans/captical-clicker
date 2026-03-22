package widget

import (
	"capital-clicker/config"
	"image/color"
	"log"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

var Bx, By float64
var Sbx, Sby float64
var Width, Height float64
var MargeLeftX, MargeLeftY float64
var MargeRightX, MargeRightY float64

var WidthLineLocation float64
var UpHeightLineLocation float64
var BottumHeightLineLocation float64

var DefaultProduc [3]int = [3]int{0, 1, 2}
var DefaultSeller [3]int = [3]int{0, -1, -1}

var tresorerie float64
var Stock [3]int = [3]int{0, 0, 0}

var CurrentPopUp *renderBox

// Timeurs
var dangerTimer int = 0
var TimeStockCost int = 0
var TimePrice int = 0

// Variables pour le système de game over
var isInDanger bool = false
var gameOver bool = false

var sumOfRefresh int
var boolPhase1Seller bool = false
var boolPhase2Seller bool = false
var boolOnlyExecution bool = false

var stockManagementCosts = map[int]float64{
	0:  0.01,  // Crayons
	1:  0.01,  // Piles
	2:  0.05,  // Petite Calculatrice
	3:  0.10,  // Enceinte Portable
	4:  0.08,  // Bracelet Connecté
	5:  0.10,  // Console Portable
	6:  0.10,  // Smartphone
	7:  0.26,  // Casque VR
	8:  0.50,  // PC Portable
	9:  1.25,  // Drone Pro
	10: 3.00,  // Serveur Quantique
	11: 10.00, // Robot IA
}

func (w *UIWidget) Update() {
	onlyExecution()
	updateGlobalVariables()

	if gameOver || w == nil {
		return
	}

	updateGameOverState()
	//checkPopUp()
	PhaseOfSeller()

	if delay(&TimeStockCost, 1) {
		applyStockManagementCosts()
	}

	refreshMultiplicator()

	if isLeftClickJustPressed() {
		handleClickByPosition()
	}

}

/*
cette fonction permet d'etre executer q'une fois
*/
func onlyExecution() {
	if !boolOnlyExecution {
		boolOnlyExecution = true
		refreshMultiplicatorProductionAndSeller()
	}
}

/*
mes a jour tout les variables global de Update.go
*/
func updateGlobalVariables() {
	Width, Height = float64(config.General.WindowSizeX), float64(config.General.WindowSizeY)
	Bx, By = GetBoxLocation()
	Sbx, Sby = GetBoxSize()
	MargeLeftX, MargeLeftY = GetMargeLeft()
	MargeRightX, MargeRightY = GetMargeRight()
	WidthLineLocation = Width / 4
	UpHeightLineLocation = Height / 8
	BottumHeightLineLocation = Height * 6 / 8
}

/*
gere la fonction game over
*/
func updateGameOverState() {
	currentTresorerie := GetTresorerie()

	if currentTresorerie > 0 {
		isInDanger = false
		dangerTimer = 0
		return
	}
	if !isInDanger {
		isInDanger = true
		dangerTimer = 0

	} else if delay(&dangerTimer, 5) {
		gameOver = true
	}

}

func checkPopUp() {
	cx, cy := ebiten.CursorPosition()

	posX := 200.0
	posY := 200.0
	sizeX := 200.0
	sizeY := 200.0

	if isPointInBounds(float64(cx), float64(cy), posX, posY, posX+sizeX, posY+sizeY) {

		OptionBox := renderBox{Pos: PositionBox{X1: posX, Y1: posY}, SizeX: sizeX, SizeY: sizeY, BackgroungColor: color.RGBA{255, 0, 0, 255}, OutlineColor: color.RGBA{0, 0, 255, 255}, Content: BoxContent{Title: "Title", Subtitle: []string{"Subtitle 1", "Subtitle 2", "Subtitle 3"}}}
		CurrentPopUp = &OptionBox

	} else {
		CurrentPopUp = nil
	}
}

func PhaseOfSeller() {
	if sumOfRefresh >= 7 && !boolPhase1Seller {
		boolPhase1Seller = true
		setNewSeller(1, "MegaBrand")
	}

	if sumOfRefresh >= 15 && !boolPhase2Seller {
		boolPhase2Seller = true
		setNewSeller(2, "UltraCompany")
	}
}

/*
la fonction permet de demarre le timer et de faire le deconte et quand le deconte et terminer il appelle refreshMultiplicatorColumn()
*/
func refreshMultiplicator() {
	if delay(&TimePrice, TIMER_TIME_OUT) {
		sumOfRefresh++
		refreshMultiplicatorProductionAndSeller()
	}
}

/*
la fonction permet de changer de colonne pour chaque acheteur
*/
func refreshMultiplicatorProductionAndSeller() {
	for indexColumn := range multiProduct {
		multiProduct[indexColumn] = rand.Float64()
		refreshMultiplicatorSeller(indexColumn)
	}
}

/*
la fonction permet d'appliquer une valeur aléatoire dans multi qui sera utiliser dans draw
*/
func refreshMultiplicatorSeller(indexColumn int) {
	for indexLigne := range multiSeller[indexColumn] {
		multiSeller[indexColumn][indexLigne] = rand.Float64()
	}
}

/*

verifie si le click gauche et appuier

- return :
	bool
*/

func isLeftClickJustPressed() bool {
	return inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
}

/*

change le type de clé en fonction de la localisation de la sourie pour savoir si on produit ou on vend
*/

func handleClickByPosition() {
	cx, _ := ebiten.CursorPosition()
	if cx < int(WidthLineLocation) {
		handleItemClick(KeyProduction)
	} else {
		handleItemClick(KeySell)
	}
}

/*
TODO

  - parametre :
    key : la clé par defaut
*/
func handleItemClick(key KeyType) {
	defaultElementArrayIndex := getDefaultByKey(key)
	if defaultElementArrayIndex == nil {
		log.Printf("AnyGetConfig est nil pour key %v\n", key)
		return
	}

	containsPoduc := Contains(defaultElementArrayIndex, DefaultProduc[:])
	containsSeller := Contains(defaultElementArrayIndex, DefaultSeller[:])

	if !containsPoduc && !containsSeller {
		log.Printf("un element dans defaultElementArrayIndex n'existe pas dans les deux tables.contains in DefaultProduc = %d, contains in DefaultProduc = %d, contains in DefaultSeller = %d", defaultElementArrayIndex, DefaultProduc, DefaultSeller)
	}

	for _, indexElement := range defaultElementArrayIndex {
		if indexElement == -1 {
			continue
		}

		if key == KeySell && indexElement < len(SellConfig) {

			ArayOfSellItem := SellConfig[indexElement].Items
			for index, item := range ArayOfSellItem {
				if item != nil {
					processItemClick(item, index, KeySell)
				}
			}

		} else if indexElement < len(ProductionConfig) {

			item := ProductionConfig[indexElement].Items
			index, ok := getIndexInDefaultElement(indexElement, DefaultProduc)
			if ok {

				processItemClick(item, index, KeyProduction)
			}

		}

	}

}

/*
obtient le DefaultElement en fonction de la clé

  - parametre :
    key : la clé par defaut

  - retour :
    []int : la table DefaultElement
*/
func getDefaultByKey(key KeyType) []int {
	switch key {
	case KeyProduction:
		return DefaultProduc[:]
	case KeySell:
		return DefaultSeller[:]
	default:
		log.Printf("la keyType n'est pas correcte, vous avez KeyProduction ou KeySell. mais vous avez mis : %q", key)
		return nil
	}
}

/*

obtient l'index du defaultElement

-parametre :

	targetIndex : la sible qui faut trouver dans defaultElement
	defaultElement : entre entre defaultProduct et defaultSell

-return :

	int : l'index de la position de l'element
	bool : si il est trouvez

*/

func getIndexInDefaultElement(targetIndex int, defaultElement [3]int) (int, bool) {

	if Contain(targetIndex, defaultElement[:]) {
		for index, element := range defaultElement {
			if targetIndex == element {
				return index, true
			}
		}
	}
	return -1, false
}

/*

permet de faire les operations de click

-parametre :
	item : l'item ou regarder et faire des verifications
	index : l'index de la valeur de DefaultProduct pour obtenir le pris
	key : clé d'où y acceder

*/

func processItemClick(item *Item, index int, key KeyType) {

	if key == KeySell && !hasStockForSale(index) {
		return
	}

	cx, cy := ebiten.CursorPosition()

	if !isClickInBox(item, cx, cy) {
		return
	}

	//indexOfProduct := DefaultProduc[index]

	var price float64

	switch key {
	case KeySell:

		AddStock(index, -1)

	case KeyProduction:

		AddStock(index, 1)

	}
	price = calculatePrice(item, cx, cy)
	AddTresorerie(price)
}

/*

si il est possible de vendre

-parametre :
	prodID : regarde à partir de prodID dans stock la quantité disponible

-retour :
	bool : si il est possible de vendre
*/

func hasStockForSale(prodID int) bool {
	return GetStock(prodID) > 0
}

/*

recuper le pris est le passe en negative si c'est une production

-parametre :
	item : endroit ou on recuper le prix
	cx ,cy : coordonée de la souris

-retour :
	float64 : le prix
*/

func calculatePrice(item *Item, cx, cy int) float64 {
	if cx < int(WidthLineLocation) {
		price := getPrice(item, KeyProduction) * OutilsMultiplier * -1
		return price
	}
	return getPrice(item, KeySell) * TransportMultiplier
}

/*
test si on click dans une box

-parametre :

	item : endroit ou on recuper le prix
	cx ,cy : coordonée de la souris

	- retour :
	  bool : dit si il est clicker dans une box
*/
func isClickInBox(item *Item, cx, cy int) bool {
	pos := item.Box.Pos
	return isPointInBounds(float64(cx), float64(cy), pos.X1, pos.Y1, pos.X2, pos.Y2)
}

/*
test si on click dans une box

-parametre :

	x, y : les coordonée de la souris
	 x1, y1, x2, y2 : les coordonées de la box (haut gauche, bas droit)
*/
func isPointInBounds(x, y, x1, y1, x2, y2 float64) bool {
	return x >= x1 && x <= x2 && y >= y1 && y <= y2
}

/*
recuper la location de la box
*/
func GetBoxLocation() (x float64, y float64) {
	return 40.0, 40.0
}

/*
recuper la taille de la box
*/
func GetBoxSize() (x float64, y float64) {
	return 150.0, 100.0
}

/*
recuper la marge gauche de la box
*/
func GetMargeLeft() (x float64, y float64) {
	return (Width / 4) / 2, (Height / 5) + Sby/4
}

/*
recuper la marge droit de la box
*/
func GetMargeRight() (x float64, y float64) {
	return (3*Width/4)/4 - Sbx/2, (Height / 6) + Sby/4
}

/*
Obtient la valeur actuelle de la tresorerie

return :
- float64 : la valeur de la tressorerie
*/
func GetTresorerie() float64 {
	return tresorerie
}

/*
definit la valeur de la tresorerie

parametre :
- value : valeur qui va remplacer la tressorerie
*/
func SetTresorerie(value float64) {
	tresorerie = value
}

/*
ajoute la valeur dans la tresorerie

pour reduire la valeur mettre '-' devant

parametre :
- value : valeur qui va etre aditionner à la tressorerie
*/
func AddTresorerie(value float64) {
	tresorerie += value
}

/*
Obtient la valeur actuelle de la tresorerie

return :
- float64 : la valeur de la stock
*/
func GetStock(prodID int) int {

	if prodID >= 0 && prodID < len(Stock) {
		return Stock[prodID]
	}

	return 0
}

/*
definit la valeur de la tresorerie

parametre :
- item : item ou les modif doit etre faite
- value : valeur qui va remplacer la stock
*/
func SetStock(prodID int, value int) {
	if prodID >= 0 && prodID < len(Stock) {
		Stock[prodID] = value
	}
}

/*
ajoute la valeur dans la stock

pour reduire la valeur mettre '-' devant

parametre :
- item : item ou les modif doit etre faite
- value : valeur qui va etre aditionner à la stock
*/
func AddStock(stockID int, value int) {
	if stockID >= 0 && stockID < len(Stock) {
		Stock[stockID] += value
	}
}

func applyStockManagementCosts() {
	totalCost := 0.0

	for index, prodID := range DefaultProduc {
		if prodID < 0 || index >= len(Stock) {
			continue
		}

		stockAmount := Stock[index]
		if stockAmount <= 0 {
			continue
		}

		costPerUnit, exists := stockManagementCosts[prodID]
		if !exists {
			continue
		}

		productCost := float64(stockAmount) * costPerUnit
		totalCost += productCost
	}

	totalCost *= coeffEntrepot

	if totalCost > 0 {
		totalCostRounded := math.Floor(totalCost*10) / 10
		AddTresorerie(-totalCostRounded)
	}
}

/*
creer un temps avant de faire une action de time a 0 justqu'à timeOut

-parametre :

	timer : un pointer de int qui inisie le temps par defaut
	timeOut : temps avant de faire une action

-retour :

	bool : true si on est arriver au bout du delay sinon false
*/
func delay(timer *int, timeOut int) bool {
	*timer++
	frameCount := int(timeOut * 60)
	if *timer >= frameCount {
		*timer = 0
		return true
	}
	return false
}

func getRatioMinMax(price Price) (ration float64) {
	ratio := price.Max - price.Min
	if ratio <= 0.1 {
		return price.Amount
	}

	return ratio
}

/*
permet d'obtenir le prix

-parametre :

	item : l'endroie ou on recuper les valeur
	key : si c'est une depence ou une vente

-return :

	float64 : le prix
*/
func getPrice(item *Item, key KeyType) float64 {
	if item == nil {
		log.Printf("item n'est pas assigné")
		return 0
	}
	return getFinalPrice(*item.Coust[key])
}

/*
permet d'obtenir le prix final entre amount et le multiplicateur

-parametre :

	price : la structure ou tu veut obtenir la valeur

-return :

	float64 : le prix final
*/
func getFinalPrice(price Price) float64 {
	return price.Min + price.Multiplier*getRatioMinMax(price)

}

/*
permet de definir le prix final

-parametre :

	item :l'endroie ou on recuper les valeur
	valueAmount : valeur qu'on change dans amount
	valueMultiplier :valeur qu'on change dans multiplier
*/
func setPrice(item *Item, valueAmount float64, valueMultiplier float64) {
	if item == nil {
		log.Printf("item n'est pas assigné")
		return
	}
	setAmount(item, valueAmount)
	setMultiplier(item, valueMultiplier)
}

/*
permet de definir le prix final

-parametre :

	item :l'endroie ou on recuper les valeur
	valueAmount : valeur qu'on change dans amount
*/
func setAmount(item *Item, valueAmount float64) {
	if item == nil {
		log.Printf("item n'est pas assigné")
		return
	}
	item.Coust[KeyProduction].Amount = float64(valueAmount)
}

/*
permet de definir le prix final

-parametre :

	item :l'endroie ou on recuper les valeur

	valueMultiplier :valeur qu'on change dans multiplier
*/
func setMultiplier(item *Item, valueMultiplier float64) {
	if item == nil {
		log.Printf("item n'est pas assigné")
		return
	}
	item.Coust[KeyProduction].Multiplier = float64(valueMultiplier)
}

/*
permet de definir et de mettre a jour le defaultProduct

-parametre :

	productName : nom qu'on modif a la place de l'autre
	productIndex : endroit ou on remplace le nom
*/
func setAndUpdateDefaultProduct(productName string, productIndex int) {
	setDefaultProduct(productName, productIndex)
	UpdateDefaultProduct()

}

func getDefautProduct() [3]string {
	return config.General.ProductionConfig
}

/*
permet de definir le defaultProduct

-parametre :

	productName : nom qu'on modif a la place de l'autre
	productIndex : endroit ou on remplace le nom
*/
func setDefaultProduct(productName string, productIndex int) {

	_, ok := ExisteProductName(productName)
	if ok {
		config.General.ProductionConfig[productIndex] = productName
	}

}

/*
permet de mettre a jour le defaultProduct
*/
func UpdateDefaultProduct() {
	for index, stringELement := range getDefautProduct() {
		DefaultProduc[index] = productIDByName[stringELement]
		UpdateSellConfig(index, stringELement)
	}
}

/*
permet de mettre a jour le defaultSellConfig pour vendre se qu'on modifie dans UpdateDefaultProduct [ligne 558]

-parametre :

	index : endroit ou on remplace le nom
	stringElement : element pour modifier le title
*/
func UpdateSellConfig(index int, stringElement string) {

	for _, sellerElement := range SellConfig {
		if index < len(sellerElement.Items) && sellerElement.Items[index] != nil {
			sellerElement.Items[index].Box.Content.Title = stringElement
		}
	}

}

/*
permet de definir le defaultProduct

-parametre :

	productName : nom qu'on modif a la place de l'autre
	productIndex : endroit ou on remplace le nom
*/
func setDefaultSell(sellName string, sellIndex int) {
	if sellIndex >= len(DefaultSeller) {
		log.Printf("sellIndex est en dehors des limites")
		return
	}

	DefaultSeller[sellIndex] = sellIDByName[sellName]

}

/*
permet d'obtenir le prix final entre amount et le multiplicateur

-parametre :

	productName : le name qu'on trouver dans productIDByName

-return :

	int : index ou est le productName
	bool : si il est trouvez
*/
func ExisteProductName(productName string) (int, bool) {

	for stringELement, index := range productIDByName {
		if productName == stringELement {
			return index, true
		}
	}
	log.Printf("productName n'existement dans la base de donné")

	return -1, false
}

/*
test si target est contenue dans source

-parametre :

	target : le type qu'on veut cherché
	source : le []type ou on veut le trouver

-return :

	bool : si la value et contenue dans tableau
*/
func Contain[Type comparable](target Type, source []Type) bool {

	for _, sourceElement := range source {
		if sourceElement == target {
			return true
		}
	}
	return false
}

/*
test si target est contenue dans source

-parametre :

	target : le []type qu'on veut cherché
	source : le []type ou on veut le trouver

-return :

	bool : si le tableau et contenue dans l'autre tableau
*/
func Contains[Type comparable](target []Type, source []Type) bool {

	foundCount := 0

	for _, targetElement := range target {
		if Contain(targetElement, source) {

			foundCount += 1

			if foundCount >= len(target) {
				return true
			}

		}
	}
	return false
}

/*
defini le nouveau acheteur dans la table DefaultSeller

  - parametre :
    indexOfSellerSlot : l'index ou changer la vauleur
    sellerName : le nom de l'acheteur
*/
func setNewSeller(indexOfSellerSlot int, sellerName string) {

	if indexOfSellerSlot < 0 || indexOfSellerSlot > len(DefaultSeller) {
		return
	}

	DefaultSeller[indexOfSellerSlot] = sellIDByName[sellerName]

}
