package service

import (
	"sync"
	"time"
)

// LoginGuardOptions 登录防爆破参数，零值字段使用默认值
type LoginGuardOptions struct {
	Window       time.Duration // 失败计数窗口
	LockDuration time.Duration // 触发阈值后的锁定时长
	IPUserLimit  int           // 同一 IP + 用户名失败上限
	IPLimit      int           // 同一 IP 失败上限
	UserLimit    int           // 同一用户名失败上限
	Now          func() time.Time
}

type guardAttempt struct {
	count       int
	windowStart time.Time
	lockedUntil time.Time
}

// LoginGuard 内存登录防爆破守卫，按 IP+用户名、IP、用户名三个维度统计失败次数
type LoginGuard struct {
	mu     sync.Mutex
	opts   LoginGuardOptions
	ipUser map[string]*guardAttempt
	byIP   map[string]*guardAttempt
	byUser map[string]*guardAttempt
}

// NewLoginGuard 创建登录守卫，未配置的参数使用默认值
func NewLoginGuard(opts LoginGuardOptions) *LoginGuard {
	if opts.Window <= 0 {
		opts.Window = 15 * time.Minute
	}
	if opts.LockDuration <= 0 {
		opts.LockDuration = 15 * time.Minute
	}
	if opts.IPUserLimit <= 0 {
		opts.IPUserLimit = 5
	}
	if opts.IPLimit <= 0 {
		opts.IPLimit = 20
	}
	if opts.UserLimit <= 0 {
		opts.UserLimit = 10
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	return &LoginGuard{
		opts:   opts,
		ipUser: make(map[string]*guardAttempt),
		byIP:   make(map[string]*guardAttempt),
		byUser: make(map[string]*guardAttempt),
	}
}

// NewDefaultLoginGuard 使用默认阈值创建登录守卫
func NewDefaultLoginGuard() *LoginGuard {
	return NewLoginGuard(LoginGuardOptions{})
}

func (g *LoginGuard) now() time.Time {
	return g.opts.Now()
}

// Allowed 判断当前 IP 与用户名是否仍允许尝试登录
func (g *LoginGuard) Allowed(ip, username string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	g.cleanupLocked(now)

	if a, ok := g.ipUser[ipUserKey(ip, username)]; ok && a.lockedUntil.After(now) {
		return false
	}
	if a, ok := g.byIP[ip]; ok && a.lockedUntil.After(now) {
		return false
	}
	if a, ok := g.byUser[username]; ok && a.lockedUntil.After(now) {
		return false
	}
	return true
}

// RecordFailure 记录一次登录失败，并判断是否触发锁定
func (g *LoginGuard) RecordFailure(ip, username string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	g.bumpLocked(g.ipUser, ipUserKey(ip, username), now, g.opts.IPUserLimit)
	g.bumpLocked(g.byIP, ip, now, g.opts.IPLimit)
	g.bumpLocked(g.byUser, username, now, g.opts.UserLimit)
}

// Reset 登录成功后清空该 IP+用户名 与用户名维度的失败计数
func (g *LoginGuard) Reset(ip, username string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.ipUser, ipUserKey(ip, username))
	delete(g.byUser, username)
}

func (g *LoginGuard) bumpLocked(m map[string]*guardAttempt, key string, now time.Time, limit int) {
	a, ok := m[key]
	if !ok {
		a = &guardAttempt{windowStart: now}
		m[key] = a
	}
	if now.Sub(a.windowStart) >= g.opts.Window {
		a.count = 0
		a.windowStart = now
		a.lockedUntil = time.Time{}
	}
	a.count++
	if a.count >= limit {
		a.lockedUntil = now.Add(g.opts.LockDuration)
	}
}

func (g *LoginGuard) cleanupLocked(now time.Time) {
	clean := func(m map[string]*guardAttempt) {
		for k, a := range m {
			if !a.lockedUntil.IsZero() && a.lockedUntil.After(now) {
				continue
			}
			if now.Sub(a.windowStart) >= g.opts.Window {
				delete(m, k)
			}
		}
	}
	clean(g.ipUser)
	clean(g.byIP)
	clean(g.byUser)
}

func ipUserKey(ip, username string) string {
	return ip + "\x00" + username
}
