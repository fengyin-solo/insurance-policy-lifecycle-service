package batchexporter

type Entry struct {
	PolicyID string
	Names    []string
}

type Exporter struct{ pending []Entry }

func (e *Exporter) Queue(policyID string, names []string) {
	owned := append([]string(nil), names...)
	e.pending = append(e.pending, Entry{PolicyID: policyID, Names: owned})
}

func (e *Exporter) Flush() []Entry {
	out := make([]Entry, len(e.pending))
	for i, entry := range e.pending {
		out[i] = Entry{PolicyID: entry.PolicyID, Names: append([]string(nil), entry.Names...)}
	}
	e.pending = nil
	return out
}
