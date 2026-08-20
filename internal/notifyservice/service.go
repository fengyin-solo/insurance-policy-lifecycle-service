package notifyservice

import "insurance/internal/notifyloader"

type Service struct{ Loader *notifyloader.Loader }

func (s *Service) Dispatch(policyID, address string) error {
	notifier := s.Loader.Load(address)
	if notifier == nil {
		return ErrUnavailable
	}
	return notifier.Send(policyID)
}

type unavailableError struct{}

func (unavailableError) Error() string { return "notification target unavailable" }

var ErrUnavailable error = unavailableError{}
