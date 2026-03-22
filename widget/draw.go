package widget

import (
	"capital-clicker/assets"
	"capital-clicker/config"
	"image/color"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

var paddingYText int

var dangerOpacity float64 = 1.0
var dangerOpacityDirection int = -1

var multiSeller [3][3]float64
var multiProduct [3]float64

const (
	UP_LEFT_PADDING_GRID = 1.5
	X_TEXT_SCALE         = 7
	Y_TEXT_SCALE         = 16
	TIMER_TIME_OUT       = 10
)

var screen *ebiten.Image

// Draw dessine l'interface utilisateur avec du texte simple
func (w *UIWidget) Draw(screenMain *ebiten.Image) {

	if screen != screenMain || screen == nil {
		screen = screenMain
	}
	paddingYText = int(Sby / 8)

	drawBackground()
	drawHeaders()
	drawSeparator()

	drawLeftProdGrid()
	drawRightSellGrid()

	drawTimer()

	drawInvestmentsInterface(screen)
	// Gestion du danger et du game over
	if isInDanger && !gameOver {
		drawDangerOverlay()
	}

	if gameOver {
		drawGameOverMessage()
	}

	if CurrentPopUp != nil {
		popUp(*CurrentPopUp)
	}

}

func drawBackground() {
	bgOption := ebiten.DrawImageOptions{}
	bgOption.GeoM.Rotate(0)
	bgOption.GeoM.Scale(Width, Height)
	bgOption.GeoM.Translate(0, 0)
	bgOption.ColorScale.Scale(0, 1, 1, 0.2)
	screen.DrawImage(assets.BackGroundImage, &bgOption)
}

func drawTimer() {

	timer := TIMER_TIME_OUT - TimePrice/60

	title := strconv.FormatInt(int64(timer), 10)
	ebitenutil.DebugPrintAt(screen, title+" s", int(WidthLineLocation+(Width-WidthLineLocation)/2), int(UpHeightLineLocation)+paddingYText)
}

func drawHeaders() {
	drawProductionHeader()
	drawInvestissementHeader()
}

func drawProductionHeader() {
	ebitenutil.DebugPrintAt(screen, "production", 10, 10)
	ebitenutil.DebugPrintAt(screen, "Que décidez vous de fabriquez?", 10, 60)
	ebitenutil.DrawLine(screen, 10, 25, 70, 25, color.RGBA{255, 255, 255, 255})
}

func drawInvestissementHeader() {
	x := 10 + int(WidthLineLocation)
	ebitenutil.DebugPrintAt(screen, "investissement", x, 10)
	ebitenutil.DebugPrintAt(screen, "Choisissez le distributeur au quel vous voulez vendre : ", x, int(UpHeightLineLocation)+10)
	ebitenutil.DrawLine(screen, float64(x), 25, 98+WidthLineLocation, 25, color.RGBA{255, 255, 255, 255})
}

func drawSeparator() {
	ebitenutil.DrawLine(screen, WidthLineLocation, 0, WidthLineLocation, float64(config.General.WindowSizeY), color.RGBA{255, 255, 255, 255})

	ebitenutil.DrawLine(screen, WidthLineLocation, UpHeightLineLocation, float64(config.General.WindowSizeX), UpHeightLineLocation, color.RGBA{255, 255, 255, 255})
	ebitenutil.DrawLine(screen, WidthLineLocation, BottumHeightLineLocation, float64(config.General.WindowSizeX), BottumHeightLineLocation, color.RGBA{255, 255, 255, 255})

}

func drawLeftProdGrid() {
	var x, y float64
	for i, prodID := range DefaultProduc {
		x = MargeLeftX - Sbx/2
		y = UP_LEFT_PADDING_GRID*Sby + MargeLeftY*float64(i)
		drawProductionItem(prodID, i, x, y)
	}
	y += MargeLeftY
	drawTressorerie(x, y)
}

func drawProductionItem(prodID, index int, x, y float64) {
	content := ProductionConfig[prodID].Items
	setItemValue(content, x, y)
	drawingBox(content, KeyProduction, index, 0)

	drawStockInfo(index, x, y)
}

func drawStockInfo(index int, x, y float64) {
	vStock := strconv.FormatInt(int64(Stock[index]), 10)
	ebitenutil.DebugPrintAt(screen, "stock :", int(x), int(y+Sby))
	ebitenutil.DebugPrintAt(screen, vStock, int(x+Sbx/2), int(y+Sby))
}

func drawTressorerie(x, y float64) {
	label := "tresorerie : "
	value := formatTresorerie()
	drawTresorerieLabel(label, int(x), int(y))
	drawTresorerieValue(value, label, int(x), int(y))
}

func formatTresorerie() string {
	return strconv.FormatFloat(GetTresorerie(), 'f', 1, 64)
}

func drawTresorerieLabel(label string, x, y int) {
	ebitenutil.DebugPrintAt(screen, label, x, y)
}

func drawTresorerieValue(value, label string, x, y int) {
	labelLen := len(label)
	valueLen := len(value)
	xPos := x + labelLen*5 + 2 + valueLen*2
	ebitenutil.DebugPrintAt(screen, value, xPos, y)
}

func drawRightSellGrid() {
	for indexSeller, sellID := range DefaultSeller {
		if sellID == -1 {
			continue
		}

		if sellID >= len(SellConfig) {
			return
		}

		drawSellerGroup(indexSeller, sellID)
	}
}
func drawSellerGroup(indexSeller, sellID int) {

	itemParent := SellConfig[sellID]
	title := itemParent.MainTitle
	stringX, stringY := calculateSellerTitlePosition(indexSeller)
	stringX += len(title) * X_TEXT_SCALE / 2
	ebitenutil.DebugPrintAt(screen, title, stringX, stringY-paddingYText)
	drawBoxRightGrid(indexSeller)
}

func calculateSellerTitlePosition(indexSeller int) (int, int) {
	availableWidth := Width - WidthLineLocation
	spacing := availableWidth / 3
	x := int(WidthLineLocation) + int(spacing/2-Sbx/2) + int(spacing)*indexSeller
	y := int(UpHeightLineLocation) + int(Sbx/2)
	return x, y
}

func drawBoxRightGrid(indexSeller int) {
	itemArray := SellConfig[indexSeller].Items
	for indexItem, item := range itemArray {

		if item == nil {
			continue
		}
		x, y := calculateItemPosition(indexSeller, indexItem)
		drawBoxRightItem(item, x, y, indexSeller, indexItem)
	}
}

func calculateItemPosition(indexSeller, indexChildren int) (float64, float64) {

	posXTitle, posYTitle := calculateSellerTitlePosition(indexSeller)

	x := float64(posXTitle)

	y := posYTitle / 2
	sellerAreaHeight := BottumHeightLineLocation - UpHeightLineLocation - float64(y)
	y = y + int(UpHeightLineLocation)

	childVerticalSpacing := int(sellerAreaHeight*float64(indexChildren)) / len(SellConfig[indexSeller].Items)
	y = y + childVerticalSpacing
	return x, float64(y)
}

func drawBoxRightItem(item *Item, x, y float64, indexSeller, indexItem int) {
	setItemValue(item, x, y)
	drawingBox(item, KeySell, indexSeller, indexItem)
}

func drawingBox(item *Item, key KeyType, indexSeller, indexItem int) {
	drawBoxBackground(item.Box)
	drawBoxText(item, key, indexSeller, indexItem)
}

func drawBoxBackground(box renderBox) {
	cOptions := createBoxDrawOptions(box)
	screen.DrawImage(assets.BackGroundImage, &cOptions)
	drawBoxOutligne(box)

}

func drawBoxOutligne(box renderBox) {
	ebitenutil.DrawLine(screen, box.Pos.X1, box.Pos.Y1, box.Pos.X1+box.SizeX, box.Pos.Y1, box.OutlineColor)
	ebitenutil.DrawLine(screen, box.Pos.X1+box.SizeX, box.Pos.Y1, box.Pos.X1+box.SizeX, box.Pos.Y1+box.SizeY, box.OutlineColor)
	ebitenutil.DrawLine(screen, box.Pos.X1, box.Pos.Y1, box.Pos.X1, box.Pos.Y1+box.SizeY, box.OutlineColor)
	ebitenutil.DrawLine(screen, box.Pos.X1, box.Pos.Y1+box.SizeY, box.Pos.X1+box.SizeX, box.Pos.Y1+box.SizeY, box.OutlineColor)
}

func createBoxDrawOptions(box renderBox) ebiten.DrawImageOptions {
	cOptions := ebiten.DrawImageOptions{}
	cOptions.GeoM.Rotate(0)
	cOptions.GeoM.Scale(box.SizeX/480, box.SizeY/480)
	cOptions.GeoM.Translate(box.Pos.X1, box.Pos.Y1)

	if box.BackgroungColor != nil {
		r, g, b, a := box.BackgroungColor.RGBA()
		convertion := float32(65535)

		cr := float32(r) / convertion
		cg := float32(g) / convertion
		cb := float32(b) / convertion
		ca := float32(a) / convertion
		cOptions.ColorScale.Scale(cr, cg, cb, ca)
	} else {
		cOptions.ColorScale.Scale(0.5, 0.5, 0.5, 1)
	}
	return cOptions
}

func drawBoxText(item *Item, key KeyType, indexSeller, indexItem int) {
	title := item.Box.Content.Title
	subtitle := item.Box.Content.Subtitle
	var price string
	switch key {
	case KeySell:
		prodID, ok := findIndexProdByTitle(title)

		if ok {
			coust := item.Coust[key]

			prodCoust := ProductionConfig[prodID].Items.Coust[key]
			coust.Multiplier = multiSeller[indexSeller][indexItem]
			coust.Min = prodCoust.Min
			coust.Max = prodCoust.Max
			basePrice := getPrice(item, key)
			coust.Amount = basePrice * TransportMultiplier

			price = formatPrice(coust.Amount)

		}

	case KeyProduction:
		coust := item.Coust[key]
		coust.Multiplier = multiProduct[indexSeller]
		basePrice := getPrice(item, key)
		coust.Amount = basePrice * OutilsMultiplier
		price = formatPrice(coust.Amount)
	}

	drawText(item.Box, title)

	//subtitle
	var stringX, stringY int
	if len(subtitle) > 0 {
		firstSubtitle := subtitle[0]
		stringX, stringY = TextPosition(firstSubtitle, item.Box)
		stringX -= len(firstSubtitle) * X_TEXT_SCALE / 2
		ebitenutil.DebugPrintAt(screen, firstSubtitle, stringX, stringY+paddingYText)
	}

	//value
	valuePrintString := price + " $"

	stringX, stringY = TextPosition(valuePrintString, item.Box)
	stringX += len(valuePrintString) * X_TEXT_SCALE / 2
	ebitenutil.DebugPrintAt(screen, valuePrintString, stringX, stringY+paddingYText)
}

func drawText(box renderBox, text string) {
	stringX, stringY := TextPosition(text, box)
	ebitenutil.DebugPrintAt(screen, text, stringX, stringY-paddingYText)
}

func drawTextPopUp(box renderBox, text string, titleOrSubtitle bool) {
	var stringX, stringY int
	lenOfText := len(text)
	pos := box.Pos
	if titleOrSubtitle {
		stringX = int(pos.X1 + box.SizeX/2 - float64(lenOfText*X_TEXT_SCALE)/2)
		stringY = int(pos.Y1) + 3
		ebitenutil.DebugPrintAt(screen, text, stringX, stringY)
	} else {
		stringX = int(pos.X1) + 3
		stringY = int(pos.Y1) + Y_TEXT_SCALE + 8
		ebitenutil.DebugPrintAt(screen, text, stringX, stringY)
	}
}

func drawSubtitlesPopUp(box renderBox, subtitles []string) {
	if len(subtitles) == 0 {
		return
	}
	pos := box.Pos
	stringX := int(pos.X1) + 3
	baseY := int(pos.Y1) + Y_TEXT_SCALE + 8

	for i, subtitle := range subtitles {
		stringY := baseY + i*(Y_TEXT_SCALE+3)
		ebitenutil.DebugPrintAt(screen, subtitle, stringX, stringY)
	}
}

func TextPosition(text string, box renderBox) (stringX, stringY int) {
	lenOfText := len(text)
	pos := box.Pos
	stringX, stringY = calculateTextPosition(lenOfText, pos.X1, pos.Y1)
	return stringX, stringY
}

func calculateTextPosition(lenOfText int, x, y float64) (int, int) {
	return int(x+Sbx/2) - lenOfText*X_TEXT_SCALE/2, int(y+Sby/2) - Y_TEXT_SCALE/2
}

func findIndexProdByTitle(title string) (int, bool) {

	for index, MainOfProd := range ProductionConfig {
		if MainOfProd.MainTitle == title {
			return index, true
		}
	}

	return -1, false
}

func formatPrice(amount float64) string {
	return strconv.FormatFloat(amount, 'f', 1, 64)
}

func setItemValue(item *Item, x, y float64) {

	item.Box.Pos = PositionBox{
		X1: x,
		Y1: y,
		X2: x + Sbx,
		Y2: y + Sby,
	}
	item.Box.SizeX = Sbx
	item.Box.SizeY = Sby

	if item.Box.OutlineColor == nil {
		item.Box.OutlineColor = color.White
	}

	UpdateDefaultProduct()
}

func drawDangerOverlay() {
	timerProgress := float64(dangerTimer) / 300.0
	blinkSpeed := 0.05 * (1.0 + 3.0*timerProgress)

	dangerOpacity += float64(dangerOpacityDirection) * blinkSpeed

	if dangerOpacity <= 0.0 {
		dangerOpacity = 0.0
		dangerOpacityDirection = 1
	} else if dangerOpacity >= 1.0 {
		dangerOpacity = 1.0
		dangerOpacityDirection = -1
	}

	dangerOption := ebiten.DrawImageOptions{}
	bounds := assets.DangerImage.Bounds()
	dangerOption.GeoM.Scale(Width/float64(bounds.Dx()), Height/float64(bounds.Dy()))
	dangerOption.GeoM.Translate(0, 0)
	dangerOption.ColorScale.Scale(1, 1, 1, float32(dangerOpacity))
	screen.DrawImage(assets.DangerImage, &dangerOption)
}

func drawGameOverMessage() {

	message := "Tu as perdu"
	messageWidth := len(message) * 6
	messageHeight := 16

	centerX := int(Width/2) - messageWidth/2
	centerY := int(Height/2) - messageHeight/2

	redColor := color.RGBA{255, 0, 0, 200}
	for y := centerY - 10; y < centerY+messageHeight+10; y++ {
		ebitenutil.DrawLine(screen, float64(centerX-20), float64(y), float64(centerX+messageWidth+20), float64(y), redColor)
	}

	ebitenutil.DebugPrintAt(screen, message, centerX, centerY)
}

func popUp(box renderBox) {
	drawBoxBackground(box)
	drawTextPopUp(box, box.Content.Title, true)
	drawSubtitlesPopUp(box, box.Content.Subtitle)
}
