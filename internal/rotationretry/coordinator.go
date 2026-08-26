package rotationretry

import (
	"fmt"
	"sync"

	"secretsvault/internal/rotationstate"
)

type External struct {
	mu   sync.Mutex
	seen map[string]struct{}
}

func NewExternal() *External { return &External{seen: make(map[string]struct{})} }

// Apply 幂等地向外部系统应用一次密钥轮换结果。
// 同一 key（密钥 + 轮换 attempt）只应用一次：重试成功后不应把外部凭据应用两遍。
// 返回 true 表示本次是新应用，false 表示该轮换已被应用过（重试命中旧 attempt 或重复回调）。
func (e *External) Apply(key string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, ok := e.seen[key]; ok {
		return false
	}
	e.seen[key] = struct{}{}
	return true
}

func (e *External) Count() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.seen)
}

// Retry 重演一次失败后重试成功的密钥轮换流程：
//
//	first  attempt：失败，外部密钥不得应用（失败的凭据不应下发）。
//	second attempt：成功，外部密钥只应用这一次。
//	晚到的第一次回调：尝试把状态改回 running，必须被忽略——新状态（active）不得被旧回调覆盖。
//
// 修复后：external 只应用一次（second），Detail/Listed 最终均为 active。
func Retry(store *rotationstate.Store, external *External, secretID string) {
	// 第一次尝试：失败。失败的外部凭据不下发。
	first := store.Start(secretID)
	store.Update(secretID, first, "failed")

	// 第二次尝试：重试成功。外部密钥只在这里应用一次。
	second := store.Start(secretID)
	external.Apply(fmt.Sprintf("%s:%d", secretID, second))
	store.Update(secretID, second, "active")

	// 晚到的第一次回调：attempt 早于当前，不得覆盖已成功的 active 状态。
	_ = store.Update(secretID, first, "running")
}
