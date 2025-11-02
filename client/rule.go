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
		has14 := false
		has15 := false
		for _, card := range cards {
			if card.Point == 14 && card.Suit == common.SuitJoker {
				has14 = true
			}
			if card.Point == 15 && card.Suit == common.SuitJoker {
				has15 = true
			}
		}
		if has14 && has15 {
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
	points := make([]int, 0)
	for _, card := range cards {
		// 不能包含2和王
		if card.Point >= 14 || card.Point == 13 {
			return false
		}
		points = append(points, card.Point)
	}

	// 去重并排序
	pointSet := make(map[int]bool)
	for _, p := range points {
		pointSet[p] = true
	}

	if len(pointSet) != len(cards) {
		return false // 有重复点数，不是顺子
	}

	// 检查是否连续
	sortedPoints := make([]int, 0, len(pointSet))
	for p := range pointSet {
		sortedPoints = append(sortedPoints, p)
	}

	// 简单冒泡排序
	for i := 0; i < len(sortedPoints)-1; i++ {
		for j := 0; j < len(sortedPoints)-1-i; j++ {
			if sortedPoints[j] > sortedPoints[j+1] {
				sortedPoints[j], sortedPoints[j+1] = sortedPoints[j+1], sortedPoints[j]
			}
		}
	}

	// 检查是否连续
	for i := 1; i < len(sortedPoints); i++ {
		if sortedPoints[i]-sortedPoints[i-1] != 1 {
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

	// 收集所有对子的点数
	pairs := make([]int, 0)
	for point, count := range pointCount {
		// 不能包含2和王
		if point >= 14 || point == 13 {
			return false
		}
		if count == 2 {
			pairs = append(pairs, point)
		} else if count != 2 {
			return false // 有非对子的牌
		}
	}

	if len(pairs) != pairCount {
		return false
	}

	// 排序
	for i := 0; i < len(pairs)-1; i++ {
		for j := 0; j < len(pairs)-1-i; j++ {
			if pairs[j] > pairs[j+1] {
				pairs[j], pairs[j+1] = pairs[j+1], pairs[j]
			}
		}
	}

	// 检查是否连续
	for i := 1; i < len(pairs); i++ {
		if pairs[i]-pairs[i-1] != 1 {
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

func IsBigCards(cards1 []*common.Card, cards2 []*common.Card) bool {
	return false
}
