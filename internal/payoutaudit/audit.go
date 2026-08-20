package payoutaudit

type Audit struct {
	Events []string
	seen   map[string]bool
}

func New() *Audit { return &Audit{seen: map[string]bool{}} }

func (a *Audit) Complete(operationID string) bool {
	a.Events = append(a.Events, operationID, operationID)
	return true
}
