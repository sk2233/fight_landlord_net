package main

import (
	"fight_landlord/common"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/samber/lo"
)

type IFrame interface {
	Update()
	Draw(screen *ebiten.Image)
}

type OnlineFrame struct {
	MatchBtn *Button
	Game     *Game
}

func NewOnlineFrame(game *Game) *OnlineFrame {
	return &OnlineFrame{Game: game, MatchBtn: NewButton("Start Match", 320-72/2, 180-16/2, 72, 16)}
}

func (o *OnlineFrame) Update() {
	pos := GetClickPos()
	if pos == nil {
		return
	}
	if o.MatchBtn.Click(pos) {
		o.Game.StartMatch()
	}
}

func (o *OnlineFrame) Draw(screen *ebiten.Image) {
	o.MatchBtn.Draw(screen)
}

type WaitMatchFrame struct {
}

func (w *WaitMatchFrame) Update() {
}

func (w *WaitMatchFrame) Draw(screen *ebiten.Image) {
	DrawText(screen, "Wait For Match", 320, 180)
}

func NewWaitMatchFrame() *WaitMatchFrame {
	return &WaitMatchFrame{}
}

type GrabLandlordFrame struct {
	Game             *Game
	Items            *CardItems
	GrabBtn, PassBtn *Button
}

func (g *GrabLandlordFrame) Update() {
	pos := GetClickPos()
	if pos == nil {
		return
	}
	if g.GrabBtn.Click(pos) {
		g.Game.GrabLandlord(true)
	}
	if g.PassBtn.Click(pos) {
		g.Game.GrabLandlord(false)
	}
}

func (g *GrabLandlordFrame) Draw(screen *ebiten.Image) {
	g.Items.Draw(screen)
	g.GrabBtn.Draw(screen)
	g.PassBtn.Draw(screen)
}

func NewGrabLandlordFrame(game *Game, cards *CardItems) *GrabLandlordFrame {
	return &GrabLandlordFrame{Game: game, Items: cards,
		GrabBtn: NewButton("Grab", 320-36, 270-32, 36, 16),
		PassBtn: NewButton("Pass", 320, 270-32, 36, 16)}
}

type WaitLandlordFrame struct {
	Items *CardItems
}

func (w *WaitLandlordFrame) Update() {
}

func (w *WaitLandlordFrame) Draw(screen *ebiten.Image) {
	w.Items.Draw(screen)
	DrawText(screen, "Wait For Other", 320, 180)
}

func NewWaitLandlordFrame(items *CardItems) *WaitLandlordFrame {
	return &WaitLandlordFrame{Items: items}
}

type PlayCardFrame struct {
	Game             *Game
	Items            *CardItems
	Env              *CardEnv
	PlayBtn, PassBtn *Button
}

func (p *PlayCardFrame) Update() {
	p.Items.Update()
	pos := GetClickPos()
	if pos == nil {
		return
	}
	if p.PlayBtn.Click(pos) {
		p.Game.PlayCard(p.Items.GetSelectCards())
	}
	if p.PassBtn.Click(pos) {
		p.Game.PlayCard(make([]*common.Card, 0))
	}
}

func (p *PlayCardFrame) Draw(screen *ebiten.Image) {
	p.Items.Draw(screen)
	p.Env.Draw(screen)
	p.PlayBtn.Draw(screen)
	p.PassBtn.Draw(screen)
}

func NewPlayCardFrame(game *Game, items *CardItems, env *CardEnv) *PlayCardFrame {
	return &PlayCardFrame{Game: game, Items: items, Env: env,
		PlayBtn: NewButton("Play", 320-36, 270-16-20, 36, 16),
		PassBtn: NewButton("Pass", 320, 270-16-20, 36, 16)}
}

type WaitCardFrame struct {
	Items *CardItems
	Env   *CardEnv
}

func (p *WaitCardFrame) Update() {
}

func (p *WaitCardFrame) Draw(screen *ebiten.Image) {
	p.Items.Draw(screen)
	p.Env.Draw(screen)
}

func NewWaitCardFrame(items *CardItems, env *CardEnv) *WaitCardFrame {
	return &WaitCardFrame{Items: items, Env: env}
}

type CheckoutFrame struct {
	Game            *Game
	NewBtn, ExitBtn *Button
}

func (c *CheckoutFrame) Update() {
	pos := GetClickPos()
	if pos == nil {
		return
	}
	if c.NewBtn.Click(pos) {
		c.Game.StartMatch()
	}
	if c.ExitBtn.Click(pos) {
		c.Game.ExitMain()
	}
}

func (c *CheckoutFrame) Draw(screen *ebiten.Image) {
	DrawText(screen, "You are "+lo.If(c.Game.Win, "Win").Else("Lost"), 320, 180)
	c.NewBtn.Draw(screen)
	c.ExitBtn.Draw(screen)
}

func NewCheckoutFrame(game *Game) *CheckoutFrame {
	return &CheckoutFrame{Game: game,
		NewBtn:  NewButton("New", 320-36, 270-16-20, 36, 16),
		ExitBtn: NewButton("Exit", 320, 270-16-20, 36, 16)}
}
