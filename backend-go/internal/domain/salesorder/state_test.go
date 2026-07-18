package salesorder

import "testing"

// TestCanTransition 覆盖文档化的所有合法迁移，以及常见的非法迁移用例。
// 任何对 Transitions 表的修改都必须同时更新本测试。
func TestCanTransition(t *testing.T) {
	allowed := []struct {
		from, to string
	}{
		{"draft", "confirmed"},
		{"draft", "cancelled"},
		{"confirmed", "shipped"},
		{"confirmed", "cancelled"},
		{"shipped", "closed"},
	}
	for _, tc := range allowed {
		if !CanTransition(tc.from, tc.to) {
			t.Errorf("expected %s -> %s to be allowed", tc.from, tc.to)
		}
	}

	denied := []struct {
		from, to string
	}{
		// 跳过 confirmed 直接进入 shipped
		{"draft", "shipped"},
		{"draft", "closed"},
		// 已经在 shipped，不能再次 confirm
		{"shipped", "confirmed"},
		// 终态 closed 不能再迁移
		{"closed", "draft"},
		{"closed", "cancelled"},
		// cancelled 不可重开
		{"cancelled", "draft"},
		{"cancelled", "confirmed"},
		// 逆向流转
		{"confirmed", "draft"},
		{"shipped", "draft"},
		// 未知状态
		{"unknown", "draft"},
		{"", "draft"},
	}
	for _, tc := range denied {
		if CanTransition(tc.from, tc.to) {
			t.Errorf("expected %s -> %s to be denied", tc.from, tc.to)
		}
	}
}

func TestCanTransition_TerminalState(t *testing.T) {
	// closed 是终态，不允许任何迁出
	for _, target := range []string{"draft", "confirmed", "shipped", "cancelled"} {
		if CanTransition("closed", target) {
			t.Errorf("closed -> %s should be denied", target)
		}
	}
}

func TestCanTransition_CancelledIsTerminal(t *testing.T) {
	// cancelled 也是终态，不可重开
	for _, target := range []string{"draft", "confirmed", "shipped", "closed"} {
		if CanTransition("cancelled", target) {
			t.Errorf("cancelled -> %s should be denied", target)
		}
	}
}

func TestActionToStatus(t *testing.T) {
	cases := []struct {
		action     string
		wantStatus string
		wantOk     bool
	}{
		{"confirm", "confirmed", true},
		{"ship", "shipped", true},
		{"close", "closed", true},
		{"cancel", "cancelled", true},
		{"unknown", "", false},
		{"", "", false},
		{"CONFIRM", "", false}, // 大小写敏感
	}

	for _, tc := range cases {
		s, ok := ActionToStatus(tc.action)
		if ok != tc.wantOk {
			t.Errorf("ActionToStatus(%q) ok=%v, want %v", tc.action, ok, tc.wantOk)
		}
		if s != tc.wantStatus {
			t.Errorf("ActionToStatus(%q) status=%q, want %q", tc.action, s, tc.wantStatus)
		}
	}
}

func TestActionToStatus_ConfirmToCancelledNotAllowed(t *testing.T) {
	// 校验常见错误：cancel 应当映射到 cancelled（而不是 closed）
	s, ok := ActionToStatus("cancel")
	if !ok {
		t.Fatal("cancel 应当被识别")
	}
	if s != "cancelled" {
		t.Errorf("cancel 应映射到 cancelled，当前=%s", s)
	}
}
