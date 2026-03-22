package widget

import "image/color"

type UIWidget struct{}

// KeyType identifies the UI action type
type KeyType string

const (
	KeyProduction KeyType = "Coût :"
	KeySell       KeyType = "Prix :"
)

type PositionBox struct {
	X1, Y1 float64
	X2, Y2 float64
}

type BoxContent struct {
	Title    string
	Subtitle []string
}

type renderBox struct {
	Pos             PositionBox
	BackgroungColor color.Color
	OutlineColor    color.Color
	SizeX           float64
	SizeY           float64
	Content         BoxContent
}

type Price struct {
	Amount     float64
	Multiplier float64
	Min        float64
	Max        float64
}

type Item struct {
	Box   renderBox
	Coust map[KeyType]*Price
}

type ProductionMainConfig struct {
	MainTitle string
	Items     *Item
}

var productIDByName = map[string]int{
	"Crayons":             0,
	"Piles":               1,
	"Petite_Calculatrice": 2,
	"Enceinte_Portable":   3,
	"Bracelet_Connecté":   4,
	"Console_Portable":    5,
	"Smartphone":          6,
	"Casque_VR":           7,
	"PC_Portable":         8,
	"Drone_Pro":           9,
	"Serveur_Quantique":   10,
	"Robot_IA":            11,
}

type sellerMainConfig struct {
	MainTitle     string
	Items         [3]*Item
	BuyMultiplier func(product string) float64
}

var sellIDByName = map[string]int{
	"SuperCorp":    0,
	"MegaBrand":    1,
	"UltraCompany": 2,
}

var ProductionConfig = []ProductionMainConfig{
	{
		MainTitle: "Crayons",
		Items: &Item{
			Box: renderBox{
				Content: BoxContent{
					Title:    "Crayons",
					Subtitle: []string{string(KeyProduction)},
				},
			},
			Coust: map[KeyType]*Price{
				KeyProduction: {Amount: 5, Min: 4, Max: 6, Multiplier: 1},
				KeySell:       {Amount: 3, Min: 3, Max: 7.5, Multiplier: 1},
			},
		},
	},
	{
		MainTitle: "Piles",
		Items: &Item{
			Box: renderBox{
				Content: BoxContent{
					Title:    "Piles",
					Subtitle: []string{string(KeyProduction)},
				},
			},
			Coust: map[KeyType]*Price{
				KeyProduction: {Amount: 20, Min: 16, Max: 24, Multiplier: 1},
				KeySell:       {Amount: 12, Min: 12, Max: 30, Multiplier: 1},
			},
		},
	},
	{
		MainTitle: "Petite_Calculatrice",
		Items: &Item{
			Box: renderBox{
				Content: BoxContent{
					Title:    "Petite Calculatrice",
					Subtitle: []string{string(KeyProduction)},
				},
			},
			Coust: map[KeyType]*Price{
				KeyProduction: {Amount: 40, Min: 32, Max: 48, Multiplier: 1},
				KeySell:       {Amount: 24, Min: 24, Max: 60, Multiplier: 1},
			},
		},
	},
	{
		MainTitle: "Enceinte_Portable",
		Items: &Item{
			Box: renderBox{
				Content: BoxContent{
					Title:    "Enceinte Portable",
					Subtitle: []string{string(KeyProduction)},
				},
			},
			Coust: map[KeyType]*Price{
				KeyProduction: {Amount: 75, Min: 60, Max: 90, Multiplier: 1},
				KeySell:       {Amount: 45, Min: 45, Max: 112.5, Multiplier: 1},
			},
		},
	},
	{
		MainTitle: "Bracelet_Connecté",
		Items: &Item{
			Box: renderBox{
				Content: BoxContent{
					Title:    "Bracelet Connecté",
					Subtitle: []string{string(KeyProduction)},
				},
			},
			Coust: map[KeyType]*Price{
				KeyProduction: {Amount: 175, Min: 140, Max: 210, Multiplier: 1},
				KeySell:       {Amount: 105, Min: 105, Max: 262.5, Multiplier: 1},
			},
		},
	},
	{
		MainTitle: "Console_Portable",
		Items: &Item{
			Box: renderBox{
				Content: BoxContent{
					Title:    "Console Portable",
					Subtitle: []string{string(KeyProduction)},
				},
			},
			Coust: map[KeyType]*Price{
				KeyProduction: {Amount: 350, Min: 280, Max: 420, Multiplier: 1},
				KeySell:       {Amount: 210, Min: 210, Max: 525, Multiplier: 1},
			},
		},
	},
	{
		MainTitle: "Smartphone",
		Items: &Item{
			Box: renderBox{
				Content: BoxContent{
					Title:    "Smartphone",
					Subtitle: []string{string(KeyProduction)},
				},
			},
			Coust: map[KeyType]*Price{
				KeyProduction: {Amount: 900, Min: 720, Max: 1080, Multiplier: 1},
				KeySell:       {Amount: 540, Min: 540, Max: 1350, Multiplier: 1},
			},
		},
	},
	{
		MainTitle: "Casque_VR",
		Items: &Item{
			Box: renderBox{
				Content: BoxContent{
					Title:    "Casque VR",
					Subtitle: []string{string(KeyProduction)},
				},
			},
			Coust: map[KeyType]*Price{
				KeyProduction: {Amount: 1500, Min: 1200, Max: 1800, Multiplier: 1},
				KeySell:       {Amount: 210, Min: 900, Max: 2250, Multiplier: 1},
			},
		},
	},
	{
		MainTitle: "PC_Portable",
		Items: &Item{
			Box: renderBox{
				Content: BoxContent{
					Title:    "PC Portable",
					Subtitle: []string{string(KeyProduction)},
				},
			},
			Coust: map[KeyType]*Price{
				KeyProduction: {Amount: 2600, Min: 2080, Max: 3120, Multiplier: 1},
				KeySell:       {Amount: 540, Min: 1560, Max: 3900, Multiplier: 1},
			},
		},
	},
	{
		MainTitle: "Drone_Pro",
		Items: &Item{
			Box: renderBox{
				Content: BoxContent{
					Title:    "Drone Pro",
					Subtitle: []string{string(KeyProduction)},
				},
			},
			Coust: map[KeyType]*Price{
				KeyProduction: {Amount: 5000, Min: 4000, Max: 6000, Multiplier: 1},
				KeySell:       {Amount: 1290, Min: 3000, Max: 7500, Multiplier: 1},
			},
		},
	},

	{
		MainTitle: "Serveur_Quantique",
		Items: &Item{
			Box: renderBox{
				Content: BoxContent{
					Title:    "Serveur Quantique",
					Subtitle: []string{string(KeyProduction)},
				},
			},
			Coust: map[KeyType]*Price{
				KeyProduction: {Amount: 14000, Min: 11200, Max: 16800, Multiplier: 1},
				KeySell:       {Amount: 4500, Min: 8400, Max: 21000, Multiplier: 1},
			},
		},
	},
	{
		MainTitle: "Robot_IA",
		Items: &Item{
			Box: renderBox{
				Content: BoxContent{
					Title:    "Robot_IA",
					Subtitle: []string{string(KeyProduction)},
				},
			},
			Coust: map[KeyType]*Price{
				KeyProduction: {Amount: 25000, Min: 20000, Max: 30000, Multiplier: 1},
				KeySell:       {Amount: 19200, Min: 15000, Max: 37500, Multiplier: 1},
			},
		},
	},
}

var SellConfig = []sellerMainConfig{
	{
		MainTitle: "SuperCorp",
		Items: [3]*Item{
			{
				Box: renderBox{
					Pos:     PositionBox{},
					SizeX:   0,
					SizeY:   0,
					Content: BoxContent{},
				},
				Coust: map[KeyType]*Price{
					KeySell: {},
				},
			},
			{
				Box: renderBox{
					Pos:     PositionBox{},
					SizeX:   0,
					SizeY:   0,
					Content: BoxContent{},
				},
				Coust: map[KeyType]*Price{
					KeySell: {},
				},
			},
			{
				Box: renderBox{
					Pos:     PositionBox{},
					SizeX:   0,
					SizeY:   0,
					Content: BoxContent{},
				},
				Coust: map[KeyType]*Price{
					KeySell: {},
				},
			},
		},
		BuyMultiplier: func(product string) float64 {

			switch product {
			case "Petit_Calculateur":
				return 0.8
			default:
				return 1.4
			}
		},
	},
	{
		MainTitle: "MegaBrand",
		Items: [3]*Item{
			{
				Box: renderBox{
					Pos:     PositionBox{},
					SizeX:   0,
					SizeY:   0,
					Content: BoxContent{},
				},
				Coust: map[KeyType]*Price{
					KeySell: {},
				},
			},
			{
				Box: renderBox{
					Pos:     PositionBox{},
					SizeX:   0,
					SizeY:   0,
					Content: BoxContent{},
				},
				Coust: map[KeyType]*Price{
					KeySell: {},
				},
			},
			{
				Box: renderBox{
					Pos:     PositionBox{},
					SizeX:   0,
					SizeY:   0,
					Content: BoxContent{},
				},
				Coust: map[KeyType]*Price{
					KeySell: {},
				},
			},
		},
		BuyMultiplier: func(product string) float64 {

			switch product {
			case "Petit_Calculateur":
				return 0.8
			default:
				return 1.4
			}
		},
	},
	{
		MainTitle: "UltraCompany",
		Items: [3]*Item{
			{
				Box: renderBox{
					Pos:     PositionBox{},
					SizeX:   0,
					SizeY:   0,
					Content: BoxContent{},
				},
				Coust: map[KeyType]*Price{
					KeySell: {},
				},
			},
			{
				Box: renderBox{
					Pos:     PositionBox{},
					SizeX:   0,
					SizeY:   0,
					Content: BoxContent{},
				},
				Coust: map[KeyType]*Price{
					KeySell: {},
				},
			},
			{
				Box: renderBox{
					Pos:     PositionBox{},
					SizeX:   0,
					SizeY:   0,
					Content: BoxContent{},
				},
				Coust: map[KeyType]*Price{
					KeySell: {},
				},
			},
		},
		BuyMultiplier: func(product string) float64 {

			switch product {
			case "Petit_Calculateur":
				return 0.8
			default:
				return 1.4
			}
		},
	},
}
