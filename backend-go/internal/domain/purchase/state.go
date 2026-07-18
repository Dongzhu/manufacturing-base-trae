package purchase

var Transitions = map[string][]string{
	"draft":     {"submitted", "cancelled"},
	"submitted": {"approved", "rejected", "cancelled"},
	"approved":  {"shipped", "cancelled"},
	"shipped":   {"received"},
	"received":  {"closed"},
	"rejected":  {"draft", "cancelled"},
}

func CanTransition(from, to string) bool {
	allowed, ok := Transitions[from]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == to {
			return true
		}
	}
	return false
}

func ActionToStatus(action string) (string, bool) {
	m := map[string]string{
		"submit":  "submitted",
		"approve": "approved",
		"reject":  "rejected",
		"ship":    "shipped",
		"receive": "received",
		"close":   "closed",
		"cancel":  "cancelled",
	}
	s, ok := m[action]
	return s, ok
}
