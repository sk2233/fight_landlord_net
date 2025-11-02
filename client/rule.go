package main

import "fight_landlord/common"

// IsValidCards 校验斗地主牌型是否合法
func IsValidCards(cards []*common.Card) bool {
	if len(cards) == 0 {
		return false
	}

	// 统计每个点数的牌数
	pointCount := make(map[int]int)
	for _, card := range cards {
		pointCount[card.Point]++
	}

	// 1. 单张
	if len(cards) == 1 {
		return true
	}

	// 2. 王炸（小王+大王）- 必须在其他2张判断之前
	if len(cards) == 2 {
		if isJokerBomb(cards) {
			return true
		}
		// 对子（2张相同点数）
		for _, count := range pointCount {
			if count == 2 {
				return true
			}
		}
		return false
	}

	// 3. 三张（3张相同点数）
	if len(cards) == 3 {
		for _, count := range pointCount {
			if count == 3 {
				return true
			}
		}
		return false
	}

	// 4. 炸弹（4张相同点数）- 必须在三带一之前判断
	if len(cards) == 4 {
		for _, count := range pointCount {
			if count == 4 {
				return true
			}
		}
		// 三带一（3张相同点数+1张其他）
		hasThree := false
		for _, count := range pointCount {
			if count == 3 {
				hasThree = true
				break
			}
		}
		return hasThree
	}

	// 5. 三带二（3张相同点数+2张相同点数的其他牌）
	if len(cards) == 5 {
		hasThree := false
		hasTwo := false
		for _, count := range pointCount {
			if count == 3 {
				hasThree = true
			}
			if count == 2 {
				hasTwo = true
			}
		}
		return hasThree && hasTwo
	}

	// 6. 顺子（至少5张连续单牌，不能包含2和王）
	if len(cards) >= 5 {
		if isStraight(cards) {
			return true
		}
	}

	// 7. 连对（至少3对连续对子，不能包含2和王）
	if len(cards) >= 6 && len(cards)%2 == 0 {
		if isDoubleStraight(pointCount, len(cards)/2) {
			return true
		}
	}

	// 8. 飞机（至少2组连续三张）
	if len(cards) >= 6 {
		if isAirplane(pointCount, len(cards)) {
			return true
		}
	}

	return false
}

// isStraight 判断是否是顺子
func isStraight(cards []*common.Card) bool {
	// 使用Value来判断连续性，更符合斗地主规则
	valueSet := make(map[int]bool)
	for _, card := range cards {
		// 不能包含2（Value=13）和王（Value>=14）
		if card.Value >= 13 {
			return false
		}
		valueSet[card.Value] = true
	}

	if len(valueSet) != len(cards) {
		return false // 有重复，不是顺子
	}

	// 获取所有Value并排序
	values := make([]int, 0, len(valueSet))
	for v := range valueSet {
		values = append(values, v)
	}

	// 简单排序
	for i := 0; i < len(values)-1; i++ {
		for j := 0; j < len(values)-1-i; j++ {
			if values[j] > values[j+1] {
				values[j], values[j+1] = values[j+1], values[j]
			}
		}
	}

	// 检查是否连续
	for i := 1; i < len(values); i++ {
		if values[i]-values[i-1] != 1 {
			return false
		}
	}

	return true
}

// isDoubleStraight 判断是否是连对
func isDoubleStraight(pointCount map[int]int, pairCount int) bool {
	if pairCount < 3 {
		return false
	}

	// 收集所有对子的点数，并验证都是对子
	pairPoints := make([]int, 0, pairCount)
	for point, count := range pointCount {
		// 不能包含2（Point=13）和王（Point>=14）
		if point >= 14 || point == 13 {
			return false
		}
		if count == 2 {
			pairPoints = append(pairPoints, point)
		} else if count != 2 {
			return false // 有非对子的牌
		}
	}

	if len(pairPoints) != pairCount {
		return false
	}

	// 检查Point的连续性（在3-A的连续范围内，Point和Value的连续性是对应的）
	for i := 0; i < len(pairPoints)-1; i++ {
		for j := 0; j < len(pairPoints)-1-i; j++ {
			if pairPoints[j] > pairPoints[j+1] {
				pairPoints[j], pairPoints[j+1] = pairPoints[j+1], pairPoints[j]
			}
		}
	}

	// 检查是否连续
	for i := 1; i < len(pairPoints); i++ {
		if pairPoints[i]-pairPoints[i-1] != 1 {
			return false
		}
	}

	return true
}

// isAirplane 判断是否是飞机
func isAirplane(pointCount map[int]int, totalCards int) bool {
	// 找出所有三张的点数
	threes := make([]int, 0)
	others := make(map[int]int) // 其他牌（可能是带牌）

	for point, count := range pointCount {
		if point >= 14 {
			return false // 不能包含王
		}
		if count == 3 {
			threes = append(threes, point)
		} else if count == 1 || count == 2 {
			others[point] = count
		} else {
			return false // 有不合法的情况
		}
	}

	if len(threes) < 2 {
		return false
	}

	// 排序
	for i := 0; i < len(threes)-1; i++ {
		for j := 0; j < len(threes)-1-i; j++ {
			if threes[j] > threes[j+1] {
				threes[j], threes[j+1] = threes[j+1], threes[j]
			}
		}
	}

	// 检查三张是否连续
	for i := 1; i < len(threes); i++ {
		if threes[i]-threes[i-1] != 1 {
			return false
		}
	}

	// 计算带牌
	threeCount := len(threes)
	threeCardsCount := threeCount * 3
	otherCardsCount := totalCards - threeCardsCount

	// 飞机可以不带牌，带单张，或带对子
	// 不带牌
	if otherCardsCount == 0 {
		return true
	}

	// 带单张：需要带的单张数量等于三张组数
	if otherCardsCount == threeCount {
		singleCount := 0
		for _, count := range others {
			if count == 1 {
				singleCount++
			}
		}
		return singleCount == threeCount
	}

	// 带对子：需要带的对子数量等于三张组数，每个对子2张，所以总带牌数是2*threeCount
	if otherCardsCount == threeCount*2 {
		pairCount := 0
		for _, count := range others {
			if count == 2 {
				pairCount++
			}
		}
		return pairCount == threeCount
	}

	return false
}

// IsBigCards 比较两个合法牌型，判断 cards1 是否大于 cards2
func IsBigCards(cards1 []*common.Card, cards2 []*common.Card) bool {
	// 任何牌都比空牌大
	if len(cards2) == 0 {
		return true
	}
	type1 := getCardType(cards1)
	type2 := getCardType(cards2)

	// 王炸最大，可以压任何牌型
	if type1 == CardTypeJokerBomb {
		return true
	}
	if type2 == CardTypeJokerBomb {
		return false
	}

	// 炸弹可以压普通牌型，炸弹之间比较点数
	if type1 == CardTypeBomb && type2 != CardTypeBomb {
		return true
	}
	if type1 != CardTypeBomb && type2 == CardTypeBomb {
		return false
	}
	if type1 == CardTypeBomb && type2 == CardTypeBomb {
		return compareBomb(cards1, cards2)
	}

	// 不同类型普通牌型不能比较
	if type1 != type2 {
		return false
	}

	// 相同牌型，需要检查长度是否相同（顺子、连对、飞机必须长度相同）
	if type1 == CardTypeStraight || type1 == CardTypeDoubleStraight || type1 == CardTypeAirplane {
		if len(cards1) != len(cards2) {
			return false
		}
	}

	// 相同牌型且长度相同，比较主牌点数
	return compareSameType(cards1, cards2, type1)
}

// 牌型类型枚举
const (
	CardTypeSingle         = iota + 1 // 单张
	CardTypePair                      // 对子
	CardTypeTriple                    // 三张
	CardTypeTripleOne                 // 三带一
	CardTypeTripleTwo                 // 三带二
	CardTypeStraight                  // 顺子
	CardTypeDoubleStraight            // 连对
	CardTypeAirplane                  // 飞机
	CardTypeBomb                      // 炸弹
	CardTypeJokerBomb                 // 王炸
)

// isJokerBomb 判断是否是王炸
func isJokerBomb(cards []*common.Card) bool {
	if len(cards) != 2 {
		return false
	}
	hasJoker14 := false
	hasJoker15 := false
	for _, card := range cards {
		if card.Point == 14 && card.Suit == common.SuitJoker {
			hasJoker14 = true
		}
		if card.Point == 15 && card.Suit == common.SuitJoker {
			hasJoker15 = true
		}
	}
	return hasJoker14 && hasJoker15
}

// getCardType 识别牌型类型
func getCardType(cards []*common.Card) int {
	cardLen := len(cards)
	if cardLen == 0 {
		return 0
	}

	pointCount := make(map[int]int)
	for _, card := range cards {
		pointCount[card.Point]++
	}

	// 按长度和特征判断
	switch cardLen {
	case 1:
		return CardTypeSingle

	case 2:
		if isJokerBomb(cards) {
			return CardTypeJokerBomb
		}
		// 对子
		if pointCount[cards[0].Point] == 2 {
			return CardTypePair
		}

	case 3:
		return CardTypeTriple

	case 4:
		// 炸弹优先于三带一
		for _, count := range pointCount {
			if count == 4 {
				return CardTypeBomb
			}
		}
		return CardTypeTripleOne

	case 5:
		hasThree := false
		hasTwo := false
		for _, count := range pointCount {
			if count == 3 {
				hasThree = true
			}
			if count == 2 {
				hasTwo = true
			}
		}
		if hasThree && hasTwo {
			return CardTypeTripleTwo
		}
	}

	// 复杂牌型判断
	if cardLen >= 5 {
		if isStraight(cards) {
			return CardTypeStraight
		}
	}

	if cardLen >= 6 && cardLen%2 == 0 {
		if isDoubleStraight(pointCount, cardLen/2) {
			return CardTypeDoubleStraight
		}
	}

	if cardLen >= 6 {
		if isAirplane(pointCount, cardLen) {
			return CardTypeAirplane
		}
	}

	return 0
}

// compareBomb 比较炸弹大小（比较点数）
func compareBomb(cards1 []*common.Card, cards2 []*common.Card) bool {
	return getMainPoint(cards1, CardTypeBomb) > getMainPoint(cards2, CardTypeBomb)
}

// compareSameType 比较相同类型牌型的大小
func compareSameType(cards1 []*common.Card, cards2 []*common.Card, cardType int) bool {
	point1 := getMainPoint(cards1, cardType)
	point2 := getMainPoint(cards2, cardType)
	return point1 > point2
}

// getValueByPoint 获取某个Point对应的Value（相同Point的牌Value相同）
func getValueByPoint(cards []*common.Card, point int) int {
	for _, card := range cards {
		if card.Point == point {
			return card.Value
		}
	}
	return 0
}

// getMainPoint 获取牌型的主牌价值（用于比较大小，返回Value而不是Point）
func getMainPoint(cards []*common.Card, cardType int) int {
	pointCount := make(map[int]int)
	for _, card := range cards {
		pointCount[card.Point]++
	}

	switch cardType {
	case CardTypeSingle:
		return cards[0].Value

	case CardTypePair, CardTypeTriple, CardTypeTripleOne, CardTypeTripleTwo, CardTypeBomb:
		// 这些牌型都有一个主要点数（对子、三张、炸弹等）
		targetCount := 2
		if cardType == CardTypeTriple || cardType == CardTypeTripleOne || cardType == CardTypeTripleTwo {
			targetCount = 3
		} else if cardType == CardTypeBomb {
			targetCount = 4
		}

		for point, count := range pointCount {
			if count == targetCount {
				return getValueByPoint(cards, point)
			}
		}

	case CardTypeStraight:
		// 顺子，比较最大的Value（顺子末尾的牌）
		maxValue := 0
		for _, card := range cards {
			if card.Value > maxValue {
				maxValue = card.Value
			}
		}
		return maxValue

	case CardTypeDoubleStraight:
		// 连对，比较最大对子的Value（末尾对子）
		maxValue := 0
		for point, count := range pointCount {
			if count == 2 {
				value := getValueByPoint(cards, point)
				if value > maxValue {
					maxValue = value
				}
			}
		}
		return maxValue

	case CardTypeAirplane:
		// 飞机，比较最大三张的Value（末尾三张）
		maxValue := 0
		for point, count := range pointCount {
			if count == 3 {
				value := getValueByPoint(cards, point)
				if value > maxValue {
					maxValue = value
				}
			}
		}
		return maxValue

	case CardTypeJokerBomb:
		// 王炸，返回最大值
		return 20
	}

	return 0
}
