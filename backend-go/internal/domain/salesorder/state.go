package salesorder

var Transitions = map[string][]string{
	"draft":     {"confirmed", "cancelled"},
	"confirmed": {"shipped", "cancelled"},
	"shipped":   {"closed"},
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
		"confirm": "confirmed",
		"ship":    "shipped",
		"close":   "closed",
		"cancel":  "cancelled",
	}
	s, ok := m[action]
	return s, ok
}
