package service

import (
	"fmt"
	"testing"
	"time"
)

func TestLoginGuardWindowAndLock(t *testing.T) {
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	g := NewLoginGuard(LoginGuardOptions{
		Window:       10 * time.Minute,
		LockDuration: 5 * time.Minute,
		IPUserLimit:  3,
		IPLimit:      5,
		UserLimit:    4,
		Now:          func() time.Time { return now },
	})

	if !g.Allowed("1.1.1.1", "alice") {
		t.Fatalf("初始状态应允许登录尝试")
	}

	// 未达阈值不锁定
	g.RecordFailure("1.1.1.1", "alice")
	g.RecordFailure("1.1.1.1", "alice")
	if !g.Allowed("1.1.1.1", "alice") {
		t.Fatalf("未达阈值不应锁定")
	}

	// 第 3 次触发 IP+用户名 锁定
	g.RecordFailure("1.1.1.1", "alice")
	if g.Allowed("1.1.1.1", "alice") {
		t.Fatalf("达到 IP+用户名 阈值应锁定")
	}
	// 其他 IP 同用户名未达用户名阈值，应仍允许
	if !g.Allowed("2.2.2.2", "alice") {
		t.Fatalf("其他 IP 同用户名未达阈值应允许")
	}

	// 锁定到期解锁
	now = now.Add(5*time.Minute + time.Second)
	if !g.Allowed("1.1.1.1", "alice") {
		t.Fatalf("锁定到期后应解锁")
	}

	// 成功登录重置计数
	g.Reset("1.1.1.1", "alice")
	g.RecordFailure("1.1.1.1", "alice")
	if !g.Allowed("1.1.1.1", "alice") {
		t.Fatalf("Reset 后单次失败不应触发锁定")
	}

	// 用户名维度锁定：不同 IP 失败 4 次
	for i := 0; i < 4; i++ {
		g.RecordFailure(fmt.Sprintf("3.0.0.%d", i), "bob")
	}
	if g.Allowed("9.9.9.9", "bob") {
		t.Fatalf("达到用户名维度阈值应锁定")
	}

	// IP 维度锁定：同一 IP 不同用户名失败 5 次
	for i := 0; i < 5; i++ {
		g.RecordFailure("4.4.4.4", fmt.Sprintf("user%d", i))
	}
	if g.Allowed("4.4.4.4", "brandnew") {
		t.Fatalf("达到 IP 维度阈值应锁定")
	}

	// 窗口与锁定过期后，记录被清理，单次失败不应直接锁定
	now = now.Add(11 * time.Minute)
	if !g.Allowed("4.4.4.4", "brandnew") {
		t.Fatalf("窗口与锁定过期后应允许尝试")
	}
	g.RecordFailure("4.4.4.4", "u1")
	if !g.Allowed("4.4.4.4", "brandnew") {
		t.Fatalf("过期记录应已清理，单次失败不应锁定")
	}
	if len(g.byIP) > 1 || len(g.byUser) > 1 {
		t.Fatalf("过期记录应被清理，当前 byIP=%d byUser=%d", len(g.byIP), len(g.byUser))
	}
}

func TestLoginGuardDefaultLimits(t *testing.T) {
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	g := NewDefaultLoginGuard()
	g.opts.Now = func() time.Time { return now }

	// 默认同一 IP+用户名 5 次锁定
	for i := 0; i < 5; i++ {
		if !g.Allowed("5.5.5.5", "carol") {
			t.Fatalf("第 %d 次失败前不应锁定", i+1)
		}
		g.RecordFailure("5.5.5.5", "carol")
	}
	if g.Allowed("5.5.5.5", "carol") {
		t.Fatalf("默认阈值 5 次失败后应锁定")
	}
	// 15 分钟后解锁
	now = now.Add(15 * time.Minute)
	if !g.Allowed("5.5.5.5", "carol") {
		t.Fatalf("默认锁定时长 15 分钟后应解锁")
	}
}
