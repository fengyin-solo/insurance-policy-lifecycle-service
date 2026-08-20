package batchflow

import (
	"insurance/internal/batchcache"
	"insurance/internal/batchdecoder"
	"insurance/internal/batchexporter"
)

type Service struct {
	Decoder  *batchdecoder.Decoder
	Cache    *batchcache.Cache
	Exporter *batchexporter.Exporter
}

func (s *Service) Import(policyID string, names []string) {
	decoded := s.Decoder.Decode(names)
	s.Cache.Put(policyID, decoded)
	s.Exporter.Queue(policyID, decoded)
}
