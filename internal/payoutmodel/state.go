package payoutmodel

const (
	Approved = "approved"
	Paying   = "paying"
	Paid     = "paid"
)

func CanBegin(status string) bool { return status == Approved }
