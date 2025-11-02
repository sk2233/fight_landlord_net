package main

import (
	"fight_landlord/common"
	"fmt"
	"net"

	"github.com/hajimehoshi/ebiten/v2"
)

type Tip struct {
	Msg string
	Y   float32
}

type Game struct {
	Conn      net.Conn
	State     int
	Frames    map[int]IFrame
	Cards     []*common.Card // 变更时注意更新 CardItems
	CardItems *CardItems
	CardEnv   *CardEnv
	Win       bool
	MaxCards  []*common.Card
	Tips      []*Tip // 一般因该使用单独的组件管理
}

func NewGame() *Game {
	res := &Game{
		State:     common.StateOnline,
		CardItems: NewCardItems(360 - 90),
		CardEnv:   NewCardEnv(0, 120),
	}
	res.Frames = map[int]IFrame{
		common.StateOnline:       NewOnlineFrame(res),
		common.StateWaitMatch:    NewWaitMatchFrame(),
		common.StateGrabLandlord: NewGrabLandlordFrame(res, res.CardItems),
		common.StateWaitLandlord: NewWaitLandlordFrame(res.CardItems),
		common.StatePlayCard:     NewPlayCardFrame(res, res.CardItems, res.CardEnv),
		common.StateWaitCard:     NewWaitCardFrame(res.CardItems, res.CardEnv),
		common.StateCheckout:     NewCheckoutFrame(res),
	}
	return res
}

func (g *Game) Update() error {
	if g.Conn == nil {
		return nil
	}
	g.Frames[g.State].Update()
	tips := make([]*Tip, 0)
	for _, tip := range g.Tips {
		tip.Y--
		if tip.Y > -16 {
			tips = append(tips, tip)
		}
	}
	g.Tips = tips
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.Conn == nil {
		DrawText(screen, "Wait For Conn", 320, 180)
		return
	}
	g.Frames[g.State].Draw(screen)
	for _, tip := range g.Tips {
		DrawText(screen, tip.Msg, 320, tip.Y)
	}
}

func (g *Game) Layout(w, h int) (int, int) {
	return w / 2, h / 2
}

func (g *Game) StartConnect(port int) {
	conn, err := net.Dial("tcp", fmt.Sprintf(":%d", port))
	common.HandleErr(err)
	g.Conn = conn
	for {
		cmd := common.ReadCmd(conn)
		switch cmd.Type {
		case common.TypeReset:
			g.State = common.StateOnline
		case common.TypeStartGame:
			g.State = common.StateGrabLandlord
			cmd.Unmarshal(&g.Cards)
			g.CardItems.SetCards(g.Cards)
		case common.TypeSetLandlord:
			tmp := &common.SetLandlord{}
			cmd.Unmarshal(tmp)
			if tmp.IsLandlord {
				g.Cards = append(g.Cards, tmp.LandlordCards...)
				g.CardItems.SetCards(g.Cards)
			}
			g.CardEnv.SetLandlordCards(tmp.LandlordCards)
		case common.TypeSetCardState:
			tmp := &common.SetCardState{}
			cmd.Unmarshal(tmp)
			g.State = tmp.State
			g.MaxCards = tmp.MaxCards
			g.CardEnv.Update(tmp.MaxCards, tmp.PreCardCount, tmp.NextCardCount)
			g.CardItems.Reset()
		case common.TypeCheckout:
			g.State = common.StateCheckout
			cmd.Unmarshal(&g.Win)
		default:
			panic(fmt.Sprintf("unknown command: %v", cmd.Type))
		}
	}
}

func (g *Game) StartMatch() {
	g.State = common.StateWaitMatch
	g.WriteCmd(common.TypeStartMatch, nil)
}

func (g *Game) ExitMain() {
	g.State = common.StateOnline
	g.WriteCmd(common.TypeExitMain, nil)
}

func (g *Game) WriteCmd(type0 int, data any) {
	common.WriteCmd(g.Conn, type0, data)
}

func (g *Game) GrabLandlord(grab bool) {
	g.State = common.StateWaitLandlord
	g.WriteCmd(common.TypeGrabLandlord, grab)
}

func (g *Game) PlayCard(cards []*common.Card) {
	if len(cards) > 0 {
		if !IsValidCards(cards) {
			g.AddTip("Invalid cards")
			return
		}
		if !IsBigCards(cards, g.MaxCards) {
			g.AddTip("Cards too small")
			return
		}
		g.Cards = common.RemoveCards(g.Cards, cards)
		g.CardItems.SetCards(g.Cards)
	} else {
		if len(g.MaxCards) == 0 {
			g.AddTip("Must play cards")
			return
		}
	}
	g.WriteCmd(common.TypePlayCard, cards)
}

func (g *Game) AddTip(tip string) {
	g.Tips = append(g.Tips, &Tip{Msg: tip, Y: 180})
}
