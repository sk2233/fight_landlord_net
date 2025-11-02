package common

import "fmt"

const (
	SuitHeart   = iota + 1 // 红桃
	SuitDiamond            // 方片
	SuitClub               // 梅花
	SuitSpade              // 黑桃
	SuitJoker
)

type Card struct {
	Point int
	Suit  int
	Value int
}

func (c *Card) GetKey() string {
	return fmt.Sprintf("%d_%d_%d", c.Point, c.Suit, c.Value)
}
