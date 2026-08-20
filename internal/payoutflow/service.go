package payoutflow

import (
	"fmt"

	"insurance/internal/payoutaudit"
	"insurance/internal/payoutmodel"
	"insurance/internal/payoutstore"
)

type Service struct {
	Store *payoutstore.Store
	Audit *payoutaudit.Audit
}

// Pay 执行一次赔付：扣款记账 → 提交支付方 → 完成通知。
// 用同一流水号（operationID）重试可恢复：扣款与通知对同一流水号幂等，
// 因此失败后接着处理只会扣一次款、发一次完成通知。
func (s *Service) Pay(operationID string) error {
	if !payoutmodel.CanBegin(s.Store.Status) {
		return fmt.Errorf("cannot pay from status %s", s.Store.Status)
	}
	s.Store.Begin(operationID)
	if err := s.Store.Commit(operationID); err != nil {
		return err
	}
	s.Audit.Complete(operationID)
	return nil
}
