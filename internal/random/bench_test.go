package random

import (
	"context"
	"testing"
)

func mustBenchGenerator(b *testing.B, opts ...Options) *generatorRandom {
	b.Helper()
	gen, err := NewGenerator(opts...)
	if err != nil {
		b.Fatalf("NewGenerator: %v", err)
	}
	return gen
}

func reportThroughput(b *testing.B) {
	elapsed := b.Elapsed()
	b.ReportMetric(float64(b.N)/elapsed.Seconds(), "ids/s")
	b.ReportMetric(float64(elapsed.Nanoseconds())/float64(b.N), "ns/id")
}

func BenchmarkGenerateID(b *testing.B) {
	configs := []struct {
		name string
		opts []Options
	}{
		{name: "Size16/Base64URL", opts: []Options{WithSize(Bytes16), WithEncoding(UrlEnc)}},
		{name: "Size24/Base64URL", opts: []Options{WithSize(Bytes24), WithEncoding(UrlEnc)}},
		{name: "Size32/Base64URL", opts: []Options{WithSize(Bytes32), WithEncoding(UrlEnc)}},
		{name: "Size16/Hex", opts: []Options{WithSize(Bytes16), WithEncoding(HexEnc)}},
		{name: "Size24/Hex", opts: []Options{WithSize(Bytes24), WithEncoding(HexEnc)}},
		{name: "Size32/Hex", opts: []Options{WithSize(Bytes32), WithEncoding(HexEnc)}},
	}

	for _, cfg := range configs {
		b.Run(cfg.name, func(b *testing.B) {
			gen := mustBenchGenerator(b, cfg.opts...)
			b.ReportAllocs()
			for b.Loop() {
				if _, err := gen.GenerateID(); err != nil {
					b.Fatal(err)
				}
			}
			reportThroughput(b)
		})
	}
}

func BenchmarkGenerateIDParallel(b *testing.B) {
	gen := mustBenchGenerator(b)
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if _, err := gen.GenerateID(); err != nil {
				b.Fatal(err)
			}
		}
	})
	reportThroughput(b)
}

func BenchmarkValidateID(b *testing.B) {
	configs := []struct {
		name string
		opts []Options
	}{
		{name: "Size16/Base64URL", opts: []Options{WithSize(Bytes16), WithEncoding(UrlEnc)}},
		{name: "Size24/Base64URL", opts: []Options{WithSize(Bytes24), WithEncoding(UrlEnc)}},
		{name: "Size32/Base64URL", opts: []Options{WithSize(Bytes32), WithEncoding(UrlEnc)}},
		{name: "Size16/Hex", opts: []Options{WithSize(Bytes16), WithEncoding(HexEnc)}},
		{name: "Size24/Hex", opts: []Options{WithSize(Bytes24), WithEncoding(HexEnc)}},
		{name: "Size32/Hex", opts: []Options{WithSize(Bytes32), WithEncoding(HexEnc)}},
	}

	for _, cfg := range configs {
		b.Run(cfg.name, func(b *testing.B) {
			gen := mustBenchGenerator(b, cfg.opts...)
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
	gen := mustBenchGenerator(b)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := gen.InjectID(context.Background()); err != nil {
			b.Fatal(err)
		}
	}
	reportThroughput(b)
}

func BenchmarkReplaceID(b *testing.B) {
	gen := mustBenchGenerator(b)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := gen.ReplaceID(context.Background()); err != nil {
			b.Fatal(err)
		}
	}
	reportThroughput(b)
}
