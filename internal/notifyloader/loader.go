package notifyloader

type Notifier interface{ Send(string) error }

type Email struct{ Sent *[]string }

func (e *Email) Send(policyID string) error {
	*e.Sent = append(*e.Sent, policyID)
	return nil
}

type Loader struct{ Sent []string }

func (l *Loader) Load(address string) Notifier {
	if address == "" {
		var missing *Email
		return missing
	}
	return &Email{Sent: &l.Sent}
}
