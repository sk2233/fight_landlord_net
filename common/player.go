package common

// 先不做超时控制，操作先无限等待
const (
	StateOnline       = iota + 1 // 线上闲置状态
	StateWaitMatch               // 等待匹配
	StateGrabLandlord            // 抢地主
	StateWaitLandlord            // 等待地主分配
	StatePlayCard                // 出牌
	StateWaitCard                // 等待出牌
	StateCheckout                // 结算
	StateOffline                 // 掉线/离线
)
