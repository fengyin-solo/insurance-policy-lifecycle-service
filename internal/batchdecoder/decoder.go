package batchdecoder

type Decoder struct{ scratch []string }

func (d *Decoder) Decode(names []string) []string {
	if cap(d.scratch) < len(names) {
		d.scratch = make([]string, len(names))
	} else {
		d.scratch = d.scratch[:len(names)]
	}
	copy(d.scratch, names)
	return append([]string(nil), d.scratch...)
}
