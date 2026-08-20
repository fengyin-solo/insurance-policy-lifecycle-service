package payoutaudit

type Audit struct {
	Events []string
	seen   map[string]bool
}

func New() *Audit { return &Audit{seen: map[string]bool{}} }

func (a *Audit) Complete(operationID string) bool {
	if a.seen[operationID] {
		return false
	}
	a.seen[operationID] = true
	a.Events = append(a.Events, operationID)
	return true
}
