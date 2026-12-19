package ctxid

import (
	"context"
	"testing"
)

type benchGenerator struct {
	id  string
	err error
}

func (g benchGenerator) GenerateID() (string, error) {
	return g.id, g.err
}

func mustWithCtx(b *testing.B, ctx context.Context, id string) context.Context {
	b.Helper()
	got, err := WithCtx(ctx, id)
	if err != nil {
		b.Fatalf("WithCtx: %v", err)
	}
	return got
}

func reportThroughput(b *testing.B) {
	elapsed := b.Elapsed()
	b.ReportMetric(float64(b.N)/elapsed.Seconds(), "ids/s")
	b.ReportMetric(float64(elapsed.Nanoseconds())/float64(b.N), "ns/id")
}

func BenchmarkWithCtx(b *testing.B) {
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		_, _ = WithCtx(ctx, "req-123")
	}
	reportThroughput(b)
}

func BenchmarkWithCtxParallel(b *testing.B) {
	ctx := context.Background()
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = WithCtx(ctx, "req-123")
		}
	})
	reportThroughput(b)
}

func BenchmarkFromCtxHit(b *testing.B) {
	ctx := mustWithCtx(b, context.Background(), "req-123")
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := FromCtx(ctx); !ok {
			b.Fatal("missing ID")
		}
	}
}

func BenchmarkFromCtxMiss(b *testing.B) {
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := FromCtx(ctx); ok {
			b.Fatal("unexpected ID")
		}
	}
}

func BenchmarkInjectExisting(b *testing.B) {
	ctx := mustWithCtx(b, context.Background(), "req-123")
	gen := benchGenerator{id: "generated-1"}
	b.ReportAllocs()
	for b.Loop() {
		got, err := Inject(ctx, gen)
		if err != nil {
			b.Fatal(err)
		}
		if got != ctx {
			b.Fatal("context replaced for existing ID")
		}
	}
	reportThroughput(b)
}

func BenchmarkInjectExistingParallel(b *testing.B) {
	ctx := mustWithCtx(b, context.Background(), "req-123")
	gen := benchGenerator{id: "generated-1"}
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			got, err := Inject(ctx, gen)
			if err != nil {
				b.Fatal(err)
			}
			if got != ctx {
				b.Fatal("context replaced for existing ID")
			}
		}
	})
	reportThroughput(b)
}

func BenchmarkInjectGenerate(b *testing.B) {
	ctx := context.Background()
	gen := benchGenerator{id: "generated-1"}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Inject(ctx, gen); err != nil {
			b.Fatal(err)
		}
	}
	reportThroughput(b)
}

func BenchmarkReplaceExisting(b *testing.B) {
	ctx := mustWithCtx(b, context.Background(), "req-123")
	gen := benchGenerator{id: "generated-1"}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Replace(ctx, gen); err != nil {
			b.Fatal(err)
		}
	}
	reportThroughput(b)
}

func BenchmarkReplaceMissing(b *testing.B) {
	ctx := context.Background()
	gen := benchGenerator{id: "generated-1"}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Replace(ctx, gen); err != nil {
			b.Fatal(err)
		}
	}
	reportThroughput(b)
}
