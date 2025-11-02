package main

import (
	"fight_landlord/common"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/samber/lo"
)

type Server struct {
	Port    int
	Mutex   sync.Mutex
	Players []*Player
	Games   []*Game
}

func (s *Server) Start() {
	go s.startListen() // 监听新用户上线
	//go s.startCheck()  // 监听用户离线
	go s.startMatch() // 开始匹配
	select {}
}

func (s *Server) startListen() {
	listen, err := net.Listen("tcp", fmt.Sprintf(":%d", s.Port))
	common.HandleErr(err)

	for {
		conn, err := listen.Accept()
		common.HandleErr(err)
		s.Mutex.Lock()
		player := NewPlayer(conn)
		go player.StartListen()
		s.Players = append(s.Players, player)
		s.Mutex.Unlock()
	}
}

func (s *Server) startCheck() {
	Schedule(5*time.Second, func() {
		for _, player := range s.Players {
			player.Check()
		}
		s.Mutex.Lock() // 移除下线用户
		s.Players = lo.Filter(s.Players, func(item *Player, _ int) bool {
			return item.State != common.StateOffline
		})
		s.Mutex.Unlock()
	})
}

func (s *Server) startMatch() {
	Schedule(3*time.Second, func() {
		players := lo.Filter(s.Players, func(item *Player, _ int) bool {
			return item.State == common.StateWaitMatch
		})
		for i := 0; i+3 <= len(players); i += 3 {
			game := NewGame(s, players[i:i+3])
			game.StartGame()
			s.Games = append(s.Games, game)
		}
	})
}

func (s *Server) RemoveGame(game *Game) {
	s.Games = lo.Filter(s.Games, func(item *Game, _ int) bool {
		return item != game
	})
}

func NewServer(port int) *Server {
	return &Server{Port: port}
}
