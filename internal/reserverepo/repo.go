package reserverepo

import "errors"

var ErrConflict = errors.New("reserve conflict")

type Repo struct {
	FailNext bool
	reserved map[string]int
}

func New() *Repo { return &Repo{FailNext: true, reserved: map[string]int{}} }

func (r *Repo) Reserve(policyID string) error {
	r.reserved[policyID]++
	if r.FailNext {
		r.FailNext = false
		return ErrConflict
	}
	return nil
}

func (r *Repo) Count(policyID string) int { return r.reserved[policyID] }
