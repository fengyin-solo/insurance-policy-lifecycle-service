package batchexporter

type Entry struct {
	PolicyID string
	Names    []string
}

type Exporter struct{ pending []Entry }

func (e *Exporter) Queue(policyID string, names []string) {
	e.pending = append(e.pending, Entry{PolicyID: policyID, Names: names})
}

func (e *Exporter) Flush() []Entry {
	out := append([]Entry(nil), e.pending...)
	e.pending = nil
	return out
}
