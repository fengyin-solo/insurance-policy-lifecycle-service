package batchflow

import (
	"reflect"
	"testing"

	"insurance/internal/batchcache"
	"insurance/internal/batchdecoder"
	"insurance/internal/batchexporter"
)

func TestQueuedBatchKeepsRequestOwnership(t *testing.T) {
	service := &Service{Decoder: &batchdecoder.Decoder{}, Cache: batchcache.New(), Exporter: &batchexporter.Exporter{}}
	service.Import("policy-a", []string{"Alice", "Bob"})
	service.Import("policy-b", []string{"Carol", "Dave"})
	if got := service.Cache.Get("policy-a"); !reflect.DeepEqual(got, []string{"Alice", "Bob"}) {
		t.Fatalf("first cache entry changed after second import: %v", got)
	}
	entries := service.Exporter.Flush()
	if len(entries) != 2 || !reflect.DeepEqual(entries[0].Names, []string{"Alice", "Bob"}) {
		t.Fatalf("first queued export changed before flush: %+v", entries)
	}
}
