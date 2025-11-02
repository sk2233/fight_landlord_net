package main

import (
	"fight_landlord/common"
	"math/rand"
)

type Game struct {
	Server        *Server
	Players       []*Player
	LandlordCards []*common.Card // 地主牌
	LandlordIdx   int            // 地主位置
	CurrentIdx    int            // 当前行动用户
	MaxCards      []*common.Card
	MaxIdx        int // 最大牌的玩家
}

func (g *Game) genCards() []*common.Card {
	cards := make([]*common.Card, 0)
	for i := 1; i <= 13; i++ { // 3 -> 2
		point := i + 2
		if point > 13 {
			point -= 13
		}
		cards = append(cards, &common.Card{Point: point, Suit: common.SuitHeart, Value: i})
		cards = append(cards, &common.Card{Point: point, Suit: common.SuitDiamond, Value: i})
		cards = append(cards, &common.Card{Point: point, Suit: common.SuitClub, Value: i})
		cards = append(cards, &common.Card{Point: point, Suit: common.SuitSpade, Value: i})
	}
	cards = append(cards, &common.Card{Point: 14, Suit: common.SuitJoker, Value: 14}) // 小王
	cards = append(cards, &common.Card{Point: 15, Suit: common.SuitJoker, Value: 15}) // 大王
	rand.Shuffle(len(cards), func(i, j int) {
		cards[i], cards[j] = cards[j], cards[i]
	})
	return cards
}

func (g *Game) StartGame() {
	cards := g.genCards()
	count := (len(cards) - 3) / len(g.Players)
	for i, player := range g.Players {
		player.StartGame(g, common.CopyCards(cards[i*count:(i+1)*count]))
	}
	g.LandlordCards = common.CopyCards(cards[len(g.Players)*count:])
}

func (g *Game) WaitLandlord() { // 各种状态流转都应该有验证的
	g.LandlordIdx = 0 // 默认 1 号位地主
	for i, player := range g.Players {
		if player.State != common.StateWaitLandlord {
			return
		}
		if player.GrabLandlord {
			g.LandlordIdx = i
		}
	}
	for i, player := range g.Players {
		if i == g.LandlordIdx {
			player.SetLandlord(true, g.LandlordCards)
		} else {
			player.SetLandlord(false, g.LandlordCards)
		}
	}
	g.CurrentIdx = g.LandlordIdx
	g.StartRound()
}

func (g *Game) StartRound() {
	for i, player := range g.Players {
		preCardCount := len(g.Players[(i-1+len(g.Players))%len(g.Players)].Cards)
		nextCardCount := len(g.Players[(i+1)%len(g.Players)].Cards)
		if i == g.CurrentIdx {
			player.SetCardState(common.StatePlayCard, g.MaxCards, preCardCount, nextCardCount)
		} else {
			player.SetCardState(common.StateWaitCard, g.MaxCards, preCardCount, nextCardCount)
		}
	}
}

func (g *Game) PlayCard(cards []*common.Card) {
	if len(cards) > 0 {
		g.MaxCards = cards
		g.MaxIdx = g.CurrentIdx
	}
	if len(g.Players[g.CurrentIdx].Cards) == 0 { // 进行结算
		landlordWin := g.CurrentIdx == g.LandlordIdx
		for i, player := range g.Players {
			if i == g.LandlordIdx {
				player.CheckOut(landlordWin)
			} else {
				player.CheckOut(!landlordWin)
			}
		}
		g.Server.RemoveGame(g)
		return
	}
	g.CurrentIdx = (g.CurrentIdx + 1) % len(g.Players)
	if g.CurrentIdx == g.MaxIdx { // 最大牌是当前玩家直接过
		g.MaxCards = nil
	}
	g.StartRound()
}

func NewGame(server *Server, players []*Player) *Game {
	return &Game{Server: server, Players: players}
}
