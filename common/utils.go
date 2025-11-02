package common

import "github.com/samber/lo"

func HandleErr(err error) {
	if err != nil {
		panic(err)
	}
}

func RemoveCards(cards []*Card, lostCards []*Card) []*Card {
	set := make(map[string]bool)
	for _, card := range lostCards {
		set[card.GetKey()] = true
	}
	return lo.Filter(cards, func(item *Card, _ int) bool {
		return !set[item.GetKey()]
	})
}

func CopyCards(cards []*Card) []*Card {
	temp := make([]*Card, len(cards))
	copy(temp, cards)
	return temp
}
