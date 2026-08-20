package payoutaudit

type Audit struct {
	Events []string
	seen   map[string]bool
}

func New() *Audit { return &Audit{seen: map[string]bool{}} }

// Complete 记录赔付完成通知。对同一流水号只通知一次：重试或重复调用不会多发。
func (a *Audit) Complete(operationID string) bool {
	if a.seen[operationID] {
		return false
	}
	a.seen[operationID] = true
	a.Events = append(a.Events, operationID)
	return true
}
