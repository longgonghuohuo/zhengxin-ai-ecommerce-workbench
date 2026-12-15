// pool.go 沙箱实例池的会话分配与动态启停(实时开机)。
//
// 槽位制：全部实例(0..N-1)在配置里定死(地址/nginx 路由固定)；
//   - 0..MinWarm-1 常驻热机(不停机)；
//   - 其余槽平时可停机(docker stop)省内存，浏览器并发压力上来时秒级 docker start 拉起；
//   - 会话粘性：同一会话始终落同一实例(Jupyter 内核/技能文件/浏览器状态都在实例本地)。
//
// 依赖 Redis 做租约/忙碌标记(不可用时退回稳定哈希、动态启停停用)。
package sandbox

import (
	"context"
	"fmt"
	"hash/fnv"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentplugin "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/plugin"
	"go.uber.org/zap"
)

const (
	sandboxLeaseTTL   = 24 * time.Hour   // 会话→实例租约(读时续期)
	browserBusyTTL    = 10 * time.Minute // 浏览器忙碌标记:最近有 browser 工具调用
	slotIdleStopAfter = 30 * time.Minute // 非常驻槽空闲多久后停机
	reaperInterval    = 3 * time.Minute
)

var (
	poolMgrOnce sync.Once
	// runningCache 各槽可达性短缓存(ping /v1/ping)，避免每次分配都探测。
	runningCache   sync.Map // idx -> runningCacheEntry
	runningCacheMu sync.Mutex
)

type runningCacheEntry struct {
	running bool
	at      time.Time
}

// ForSession 按会话粘性选实例。同会话稳定；新会话优先分到「在跑且浏览器不忙」的槽，
// 全忙且有停机槽时实时开机一个。sessionID 为空回落 0 号。未配置返回 nil。
func ForSession(ctx context.Context, sessionID string) *Client {
	initOnce.Do(initPool)
	if len(pool) == 0 {
		return nil
	}
	if len(pool) == 1 || strings.TrimSpace(sessionID) == "" {
		return pool[0]
	}
	idx := slotForSession(ctx, sessionID)
	touchSlot(ctx, idx)
	return pool[idx]
}

// MarkBrowserActive 浏览器工具被调用时打点：该会话所在槽 10 分钟内视为「浏览器忙」，
// 新会话分配会避开它(这是并发分流的触发信号)。
func MarkBrowserActive(ctx context.Context, sessionID string) {
	if global.GVA_REDIS == nil || len(pool) <= 1 || sessionID == "" {
		return
	}
	idx := slotForSession(ctx, sessionID)
	global.GVA_REDIS.Set(ctx, busyKey(idx), 1, browserBusyTTL)
}

func leaseKey(sessionID string) string { return "agent:sandbox:inst:" + sessionID }
func busyKey(idx int) string           { return fmt.Sprintf("agent:sandbox:busy:%d", idx) }
func lastUseKey(idx int) string        { return fmt.Sprintf("agent:sandbox:lastuse:%d", idx) }

// slotForSession 会话→槽下标：已有租约(续期,槽停了则顺手拉起) → 新分配。
func slotForSession(ctx context.Context, sessionID string) int {
	n := len(pool)
	if global.GVA_REDIS == nil {
		return hashIndex(sessionID, n)
	}
	key := leaseKey(sessionID)
	if v, err := global.GVA_REDIS.Get(ctx, key).Int(); err == nil && v >= 0 && v < n {
		global.GVA_REDIS.Expire(ctx, key, sandboxLeaseTTL)
		if !slotRunning(ctx, v) {
			// 会话沉睡期间槽被停机:拉起(失败则重新分配)
			if err := startSlot(ctx, v); err != nil {
				global.GVA_LOG.Warn("[sandbox] 租约槽拉起失败,重新分配", zap.Int("slot", v), zap.Error(err))
				global.GVA_REDIS.Del(ctx, key)
				return allocateSlot(ctx, sessionID)
			}
		}
		return v
	}
	return allocateSlot(ctx, sessionID)
}

// allocateSlot 给新会话挑槽：在跑且不忙 > 实时开机一个停机槽 > 在跑但忙(轮转) > 0 号兜底。
func allocateSlot(ctx context.Context, sessionID string) int {
	n := len(pool)
	running := make([]bool, n)
	for i := 0; i < n; i++ {
		running[i] = slotRunning(ctx, i)
	}
	pick := -1
	// 1) 在跑且浏览器不忙
	for i := 0; i < n; i++ {
		if running[i] && !slotBusy(ctx, i) {
			pick = i
			break
		}
	}
	// 2) 全忙：实时开机一个停机槽
	if pick < 0 && dockerManageable() {
		for i := 0; i < n; i++ {
			if !running[i] && poolContainers[i] != "" {
				if err := startSlot(ctx, i); err == nil {
					pick = i
					break
				}
			}
		}
	}
	// 3) 还没有：在跑的里轮转
	if pick < 0 {
		if c, err := global.GVA_REDIS.Incr(ctx, "agent:sandbox:rr").Result(); err == nil {
			for off := 0; off < n; off++ {
				i := int((c + int64(off)) % int64(n))
				if running[i] {
					pick = i
					break
				}
			}
		}
	}
	if pick < 0 {
		pick = 0 // 0 号常驻兜底
	}
	if ok, err := global.GVA_REDIS.SetNX(ctx, leaseKey(sessionID), pick, sandboxLeaseTTL).Result(); err == nil && !ok {
		if v, err2 := global.GVA_REDIS.Get(ctx, leaseKey(sessionID)).Int(); err2 == nil && v >= 0 && v < n {
			return v
		}
	}
	return pick
}

func slotBusy(ctx context.Context, idx int) bool {
	if global.GVA_REDIS == nil {
		return false
	}
	v, _ := global.GVA_REDIS.Exists(ctx, busyKey(idx)).Result()
	return v > 0
}

func touchSlot(ctx context.Context, idx int) {
	if global.GVA_REDIS != nil {
		global.GVA_REDIS.Set(ctx, lastUseKey(idx), time.Now().Unix(), slotIdleStopAfter)
	}
}

// slotRunning ping /v1/ping(免鉴权) 判定实例是否在跑，5s 缓存。
func slotRunning(ctx context.Context, idx int) bool {
	if e, ok := runningCache.Load(idx); ok {
		ent := e.(runningCacheEntry)
		if time.Since(ent.at) < 5*time.Second {
			return ent.running
		}
	}
	runningCacheMu.Lock()
	defer runningCacheMu.Unlock()
	if e, ok := runningCache.Load(idx); ok { // double-check
		ent := e.(runningCacheEntry)
		if time.Since(ent.at) < 5*time.Second {
			return ent.running
		}
	}
	ok := pingSlot(ctx, idx)
	runningCache.Store(idx, runningCacheEntry{running: ok, at: time.Now()})
	return ok
}

func pingSlot(ctx context.Context, idx int) bool {
	c := pool[idx]
	pctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(pctx, http.MethodGet, c.baseURL+"/v1/ping", nil)
	if err != nil {
		return false
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode < 500
}

func invalidateRunning(idx int) { runningCache.Delete(idx) }

func dockerManageable() bool {
	return strings.TrimSpace(agentplugin.Config.Sandbox.DockerSock) != ""
}

func minWarm() int {
	m := agentplugin.Config.Sandbox.MinWarm
	if m <= 0 {
		m = len(pool) // 未配置 = 全部常驻(不动态)
	}
	if m > len(pool) {
		m = len(pool)
	}
	return m
}

// startSlot 实时开机：docker start 已存在容器(秒级) + 等 ping 就绪(最多 20s)。
func startSlot(ctx context.Context, idx int) error {
	if !dockerManageable() || poolContainers[idx] == "" {
		return fmt.Errorf("槽 %d 不可动态启动", idx)
	}
	if err := dockerStart(ctx, poolContainers[idx]); err != nil {
		return err
	}
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if pingSlot(ctx, idx) {
			invalidateRunning(idx)
			global.GVA_LOG.Info("[sandbox] 实例已实时开机", zap.Int("slot", idx), zap.String("container", poolContainers[idx]))
			return nil
		}
		time.Sleep(1 * time.Second)
	}
	return fmt.Errorf("槽 %d 启动后未就绪", idx)
}

// startPoolManager 启动池管理器(initPool 末尾调用)：保暖 + 空闲回收。
// 仅在配置了 docker-sock 且多实例时有意义。
func startPoolManager() {
	if len(pool) <= 1 || !dockerManageable() {
		return
	}
	poolMgrOnce.Do(func() {
		go func() {
			defer func() {
				if r := recover(); r != nil {
					global.GVA_LOG.Error("[sandbox] 池管理器 panic", zap.Any("recover", r))
				}
			}()
			ticker := time.NewTicker(reaperInterval)
			defer ticker.Stop()
			for {
				manageOnce(context.Background())
				<-ticker.C
			}
		}()
		global.GVA_LOG.Info("[sandbox] 动态池管理器已启动", zap.Int("instances", len(pool)), zap.Int("minWarm", minWarm()))
	})
}

// manageOnce 一轮管理：常驻槽保暖(停了拉起)；非常驻槽空闲(无忙碌标记且久未分配)则停机省内存。
func manageOnce(ctx context.Context) {
	warm := minWarm()
	for i := 0; i < len(pool); i++ {
		running := slotRunning(ctx, i)
		if i < warm {
			if !running && poolContainers[i] != "" {
				if err := startSlot(ctx, i); err != nil {
					global.GVA_LOG.Warn("[sandbox] 常驻槽保暖失败", zap.Int("slot", i), zap.Error(err))
				}
			}
			continue
		}
		if !running || poolContainers[i] == "" {
			continue
		}
		// 空闲判定：无浏览器忙碌标记 且 lastuse 键已过期(slotIdleStopAfter 内无分配)
		if global.GVA_REDIS == nil || slotBusy(ctx, i) {
			continue
		}
		if v, _ := global.GVA_REDIS.Exists(ctx, lastUseKey(i)).Result(); v > 0 {
			continue
		}
		if err := dockerStop(ctx, poolContainers[i]); err != nil {
			global.GVA_LOG.Warn("[sandbox] 空闲槽停机失败", zap.Int("slot", i), zap.Error(err))
			continue
		}
		invalidateRunning(i)
		global.GVA_LOG.Info("[sandbox] 空闲实例已停机回收", zap.Int("slot", i), zap.String("container", poolContainers[i]))
	}
}

func hashIndex(s string, n int) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return int(h.Sum32() % uint32(n))
}
