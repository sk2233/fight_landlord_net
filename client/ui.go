package main

import (
	"fight_landlord/common"
	"fmt"
	"image/color"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/colornames"
)

type Point struct {
	X, Y float32
}

type Rect struct {
	X, Y float32
	W, H float32
}

func (b *Rect) Click(pos *Point) bool {
	if pos.X < b.X || pos.X > b.X+b.W {
		return false
	}
	if pos.Y < b.Y || pos.Y > b.Y+b.H {
		return false
	}
	return true
}

type Button struct {
	Rect
	Text string // 每个字母宽 6 高 16
}

func (b *Button) Draw(screen *ebiten.Image) {
	vector.FillRect(screen, b.X, b.Y, b.W, b.H, colornames.Aqua, false)
	vector.StrokeRect(screen, b.X+0.5, b.Y+0.5, b.W-1, b.H-1, 1, colornames.Black, false)
	DrawText(screen, b.Text, b.MidX(), b.MidY())
}

func (b *Button) MidX() float32 {
	return b.X + b.W/2
}

func (b *Button) MidY() float32 {
	return b.Y + b.H/2
}

func NewButton(text string, x, y, w, h float32) *Button {
	return &Button{Text: text, Rect: Rect{X: x, Y: y, W: w, H: h}}
}

func GetClickPos() *Point {
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return nil
	}
	x, y := ebiten.CursorPosition()
	return &Point{
		X: float32(x), Y: float32(y),
	}
}

func DrawText(screen *ebiten.Image, text string, x, y float32) {
	x -= float32(len(text)) * 6 / 2
	y -= 16 / 2
	ebitenutil.DebugPrintAt(screen, text, int(x), int(y))
}

type CardItem struct {
	Rect
	Card     *common.Card
	Selected bool
}

var (
	suitNames = map[int]string{
		common.SuitHeart:   "H\ne\na",
		common.SuitDiamond: "D\ni\na",
		common.SuitClub:    "C\nl\nu",
		common.SuitSpade:   "S\np\na",
		common.SuitJoker:   "J\no\nk",
	}
	pointNames = map[int]string{
		1:  "A",
		2:  "2",
		3:  "3",
		4:  "4",
		5:  "5",
		6:  "6",
		7:  "7",
		8:  "8",
		9:  "9",
		10: "10",
		11: "J",
		12: "Q",
		13: "K",
		14: "S",
		15: "L",
	}
)

func (i *CardItem) Draw(screen *ebiten.Image) {
	vector.FillRect(screen, i.X, i.Y, i.W, i.H, colornames.Skyblue, false)
	vector.StrokeRect(screen, i.X+0.5, i.Y+0.5, i.W-1, i.H-1, 1, colornames.Black, false)
	str := fmt.Sprintf("%s\n\n%s", suitNames[i.Card.Suit], pointNames[i.Card.Point])
	ebitenutil.DebugPrintAt(screen, str, int(i.X+10), int(i.Y+10))
}

func (i *CardItem) getCardClr() color.Color {
	if i.Card.Suit == common.SuitHeart || i.Card.Suit == common.SuitDiamond {
		return colornames.Red
	}
	if i.Card.Suit == common.SuitJoker && i.Card.Point == 2 {
		return colornames.Red
	}
	return colornames.Black
}

func (i *CardItem) Toggle() {
	i.Selected = !i.Selected
	if i.Selected {
		i.Y -= 20
	} else {
		i.Y += 20
	}
}

func (i *CardItem) Reset() {
	if i.Selected {
		i.Toggle()
	}
}

func NewCardItem(card *common.Card) *CardItem {
	return &CardItem{Card: card, Rect: Rect{W: 60, H: 90}}
}

type CardItems struct {
	Y     float32
	Items []*CardItem
}

func (c *CardItems) Draw(screen *ebiten.Image) {
	for _, item := range c.Items {
		item.Draw(screen)
	}
}

func (c *CardItems) SetCards(cards []*common.Card) {
	c.Items = make([]*CardItem, 0)
	sort.Slice(cards, func(i, j int) bool {
		if cards[i].Value == cards[j].Value {
			return cards[i].Suit < cards[j].Suit
		}
		return cards[i].Value < cards[j].Value
	})
	x := (640 - ((len(cards)-1)*25 + 60)) / 2
	for _, card := range cards {
		item := NewCardItem(card)
		item.X, item.Y = float32(x), c.Y
		c.Items = append(c.Items, item)
		x += 25
	}
}

func (c *CardItems) Update() {
	pos := GetClickPos()
	if pos == nil {
		return
	}
	for i := len(c.Items) - 1; i >= 0; i-- {
		if c.Items[i].Click(pos) {
			c.Items[i].Toggle()
			return
		}
	}
}

func (c *CardItems) Reset() {
	for _, item := range c.Items {
		item.Reset()
	}
}

func (c *CardItems) GetSelectCards() []*common.Card {
	res := make([]*common.Card, 0)
	for _, item := range c.Items {
		if item.Selected {
			res = append(res, item.Card)
		}
	}
	return res
}

func NewCardItems(y float32) *CardItems {
	return &CardItems{Y: y}
}

type CardEnv struct {
	MaxCards                    *CardItems
	PreCardCount, NextCardCount int
	LandlordCards               *CardItems
}

func (e *CardEnv) Draw(screen *ebiten.Image) {
	e.MaxCards.Draw(screen)
	e.LandlordCards.Draw(screen)
	vector.FillRect(screen, 0, 0, 60, 90, colornames.Burlywood, false)
	DrawText(screen, fmt.Sprintf("%d Cards", e.PreCardCount), 30, 45)
	vector.FillRect(screen, 640-60, 0, 60, 90, colornames.Burlywood, false)
	DrawText(screen, fmt.Sprintf("%d Cards", e.NextCardCount), 640-60+30, 45)
}

func (e *CardEnv) Update(cards []*common.Card, preCount int, nextCount int) {
	e.MaxCards.SetCards(cards)
	e.PreCardCount = preCount
	e.NextCardCount = nextCount
}

func (e *CardEnv) SetLandlordCards(cards []*common.Card) {
	e.LandlordCards.SetCards(cards)
}

func NewCardEnv(y1, y2 float32) *CardEnv {
	return &CardEnv{LandlordCards: NewCardItems(y1), MaxCards: NewCardItems(y2)}
}
