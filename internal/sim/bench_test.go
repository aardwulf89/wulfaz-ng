package sim

import "testing"

func BenchmarkRun(b *testing.B) {
	c := repoContent(b)
	for i := 0; i < b.N; i++ {
		l := Run(c, Config{Seed: int64(i + 1), RandomRate: 0.1}, NewGreedy(0.1))
		b.ReportMetric(float64(len(l.Steps)), "steps")
		b.ReportMetric(float64(len(l.Fights)), "fights")
	}
}
