package sandbox

import (
	"context"
	"testing"
)

// hashIndex 稳定且落在 [0,n)
func TestHashIndexStable(t *testing.T) {
	for _, n := range []int{1, 2, 3, 5} {
		a := hashIndex("session-abc", n)
		b := hashIndex("session-abc", n)
		if a != b {
			t.Fatalf("hashIndex 不稳定: %d vs %d", a, b)
		}
		if a < 0 || a >= n {
			t.Fatalf("hashIndex 越界: %d (n=%d)", a, n)
		}
	}
	// 不同会话应有机会分到不同槽(弱校验:100 个会话在 n=3 时至少覆盖 2 个槽)
	seen := map[int]bool{}
	for i := 0; i < 100; i++ {
		seen[hashIndex("sess-"+string(rune('a'+i%26))+string(rune('0'+i%10)), 3)] = true
	}
	if len(seen) < 2 {
		t.Fatalf("哈希分布过于集中: %v", seen)
	}
}

// 无 Redis 时 slotForSession 走哈希兜底(不 panic、结果稳定)
func TestSlotForSessionNoRedis(t *testing.T) {
	oldPool, oldContainers := pool, poolContainers
	defer func() { pool, poolContainers = oldPool, oldContainers }()
	pool = []*Client{{}, {}, {}}
	poolContainers = []string{"", "c2", "c3"}
	a := slotForSession(context.Background(), "sess-x")
	b := slotForSession(context.Background(), "sess-x")
	if a != b || a < 0 || a >= 3 {
		t.Fatalf("无 Redis 兜底不稳定: %d vs %d", a, b)
	}
}

// minWarm 边界:未配置=全部常驻;超过实例数收敛
func TestMinWarmBounds(t *testing.T) {
	oldPool := pool
	defer func() { pool = oldPool }()
	pool = []*Client{{}, {}, {}}
	if got := minWarm(); got != 3 { // 默认配置 MinWarm=0 → 全部常驻
		t.Fatalf("默认 minWarm 应为全部(3): %d", got)
	}
}
