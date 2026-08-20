package payoutmodel

const (
	Approved = "approved"
	Paying   = "paying"
	Paid     = "paid"
)

func CanBegin(status string) bool {
	switch status {
	case Approved, Paying:
		return true
	case Paid:
		return false
	default:
		return false
	}
}
