package reqid_test

import (
	"context"
	"testing"

	"github.com/yaudahsi/reqid"
)

func benchReportThroughput(b *testing.B) {
	elapsed := b.Elapsed()
	b.ReportMetric(float64(b.N)/elapsed.Seconds(), "ids/s")
	b.ReportMetric(float64(elapsed.Nanoseconds())/float64(b.N), "ns/id")
}

func benchGenerators(b *testing.B) map[string]reqid.Generator {
	b.Helper()
	randomGen, err := reqid.NewRandom()
	if err != nil {
		b.Fatalf("NewRandom: %v", err)
	}
	return map[string]reqid.Generator{
		"UUIDv7": reqid.New(),
		"Random": randomGen,
	}
}

func BenchmarkGenerateID(b *testing.B) {
	for name, gen := range benchGenerators(b) {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := gen.GenerateID(); err != nil {
					b.Fatal(err)
				}
			}
			benchReportThroughput(b)
		})
	}
}

func BenchmarkValidateID(b *testing.B) {
	for name, gen := range benchGenerators(b) {
		b.Run(name, func(b *testing.B) {
			id, err := gen.GenerateID()
			if err != nil {
				b.Fatalf("GenerateID: %v", err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				if err := gen.ValidateID(id); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkInjectID(b *testing.B) {
	for name, gen := range benchGenerators(b) {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := gen.InjectID(context.Background()); err != nil {
					b.Fatal(err)
				}
			}
			benchReportThroughput(b)
		})
	}
}

func BenchmarkReplaceID(b *testing.B) {
	for name, gen := range benchGenerators(b) {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := gen.ReplaceID(context.Background()); err != nil {
					b.Fatal(err)
				}
			}
			benchReportThroughput(b)
		})
	}
}
