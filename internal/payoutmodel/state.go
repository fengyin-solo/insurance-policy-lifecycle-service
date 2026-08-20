package payoutmodel

const (
	Approved = "approved"
	Paying   = "paying"
	Paid     = "paid"
)

// CanBegin 判定是否可以发起（或恢复）一次赔付：
//   - Approved：可发起首次扣款；
//   - Paying：扣款已记账但提交支付方失败，可凭同一流水号恢复继续提交；
//   - Paid：已完成，不可重复发起。
func CanBegin(status string) bool {
	return status == Approved || status == Paying
}
