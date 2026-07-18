package contract

var actionToStatus = map[string]string{
	"submit":    "pending",
	"sign":      "signed",
	"execute":   "executing",
	"complete":  "completed",
	"terminate": "terminated",
	// M5 电子签署扩展
	"start_sign": "signing",
	"finish_sign": "signed",
}

func ActionToStatus(action string) (string, bool) {
	s, ok := actionToStatus[action]
	return s, ok
}

var transitions = map[string][]string{
	"draft":      {"pending", "terminated"},
	"pending":    {"signed", "signing", "terminated"},
	"signing":    {"signed", "terminated"},
	"signed":     {"executing", "terminated"},
	"executing":  {"completed", "terminated"},
	"completed":  {},
	"terminated": {},
}

func CanTransition(from, to string) bool {
	for _, allowed := range transitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}
