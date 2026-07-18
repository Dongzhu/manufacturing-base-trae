package production

var Transitions = map[string][]string{
	"planned":       {"released", "cancelled"},
	"released":      {"in_progress", "cancelled"},
	"in_progress":   {"quality_check", "paused", "cancelled"},
	"paused":        {"in_progress", "cancelled"},
	"quality_check": {"completed", "in_progress"},
	"completed":     {"closed"},
}

func CanTransition(from, to string) bool {
	for _, s := range Transitions[from] {
		if s == to {
			return true
		}
	}
	return false
}

func ActionToStatus(action string) (string, bool) {
	m := map[string]string{
		"release":  "released",
		"start":    "in_progress",
		"pause":    "paused",
		"resume":   "in_progress",
		"inspect":  "quality_check",
		"complete": "completed",
		"close":    "closed",
		"cancel":   "cancelled",
	}
	s, ok := m[action]
	return s, ok
}
