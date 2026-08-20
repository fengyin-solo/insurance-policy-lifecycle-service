package reserveadapter

import (
	"fmt"

	"insurance/internal/reserverepo"
)

type Adapter struct{ Repo *reserverepo.Repo }

func (a *Adapter) Reserve(policyID string) error {
	if err := a.Repo.Reserve(policyID); err != nil {
		return fmt.Errorf("reserve storage: %v", err)
	}
	return nil
}
