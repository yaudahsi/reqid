package uuidv7

import "testing"

func BenchmarkGenerateID(b *testing.B) {
	gen := GeneratorUUIDV7{}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := gen.GenerateID(); err != nil {
			b.Fatal(err)
		}
	}
	elapsed := b.Elapsed()
	b.ReportMetric(float64(b.N)/elapsed.Seconds(), "ids/s")
	b.ReportMetric(float64(elapsed.Nanoseconds())/float64(b.N), "ns/id")
}

func BenchmarkGenerateIDParallel(b *testing.B) {
	gen := GeneratorUUIDV7{}
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if _, err := gen.GenerateID(); err != nil {
				b.Fatal(err)
			}
		}
	})
	elapsed := b.Elapsed()
	b.ReportMetric(float64(b.N)/elapsed.Seconds(), "ids/s")
	b.ReportMetric(float64(elapsed.Nanoseconds())/float64(b.N), "ns/id")
}

func BenchmarkValidateID(b *testing.B) {
	gen := GeneratorUUIDV7{}
	id, err := gen.GenerateID()
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if err := gen.ValidateID(id); err != nil {
			b.Fatal(err)
		}
	}
}
