package main

import (
	"fight_landlord/common"
	"fmt"
	"net"
)

type Player struct {
	Conn         net.Conn
	State        int
	Game         *Game
	Cards        []*common.Card
	GrabLandlord bool
	IsLandlord   bool
}

func (p *Player) Check() {
	if p.State == common.StateOffline {
		return
	}
	if !p.Ping() {
		p.State = common.StateOffline
	}
}

const (
	PingMsg = "ping"
)

func (p *Player) Ping() bool {
	if _, err := p.Conn.Write([]byte(PingMsg)); err != nil {
		return false
	}
	bs := make([]byte, 4)
	if _, err := p.Conn.Read(bs); err != nil {
		return false
	}
	return PingMsg == string(bs)
}

func (p *Player) StartGame(game *Game, cards []*common.Card) {
	p.Game = game
	p.State = common.StateGrabLandlord
	p.Cards = cards
	p.WriteCmd(common.TypeStartGame, cards)
}

func (p *Player) WriteCmd(type0 int, data any) {
	common.WriteCmd(p.Conn, type0, data)
}

func (p *Player) StartListen() {
	for {
		cmd := common.ReadCmd(p.Conn)
		switch cmd.Type {
		case common.TypeGrabLandlord:
			p.State = common.StateWaitLandlord
			cmd.Unmarshal(&p.GrabLandlord)
			p.Game.WaitLandlord()
		case common.TypePlayCard:
			cards := make([]*common.Card, 0)
			cmd.Unmarshal(&cards)
			p.PlayCard(cards)
		case common.TypeStartMatch:
			p.State = common.StateWaitMatch
		case common.TypeExitMain:
			p.State = common.StateOnline
		default:
			panic(fmt.Sprintf("unknown command type: %v", cmd.Type))
		}
	}
}

func (p *Player) SetLandlord(isLandlord bool, landlordCards []*common.Card) {
	p.IsLandlord = isLandlord
	if isLandlord {
		p.Cards = append(p.Cards, landlordCards...)
	}
	p.WriteCmd(common.TypeSetLandlord, &common.SetLandlord{
		IsLandlord:    isLandlord,
		LandlordCards: landlordCards,
	})
}

func (p *Player) SetCardState(state int, maxCards []*common.Card, preCardCount int, nextCardCount int) {
	p.State = state
	p.WriteCmd(common.TypeSetCardState, &common.SetCardState{
		State:         state,
		MaxCards:      maxCards,
		PreCardCount:  preCardCount,
		NextCardCount: nextCardCount,
	})
}

func (p *Player) PlayCard(cards []*common.Card) {
	p.Cards = common.RemoveCards(p.Cards, cards)
	p.Game.PlayCard(cards)
}

func (p *Player) Reset() {
	p.State = common.StateOnline
	p.WriteCmd(common.TypeReset, nil)
}

func (p *Player) CheckOut(win bool) {
	p.State = common.StateCheckout
	p.Game = nil
	p.WriteCmd(common.TypeCheckout, win)
}

func NewPlayer(conn net.Conn) *Player {
	return &Player{Conn: conn, State: common.StateOnline}
}
