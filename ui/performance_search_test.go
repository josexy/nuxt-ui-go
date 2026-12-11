package nui

import (
	"fmt"
	"runtime"
	"testing"
)

// These are synchronous worker-kernel timings, not UI dispatch latency or
// background completion latency. First includes normalization; cached reuses it.
func BenchmarkChoiceSearchOperations(b *testing.B) {
	for _, n := range []int{100, 100000} {
		for _, operation := range []string{"first", "cached-changed"} {
			b.Run(fmt.Sprintf("N=%d/%s", n, operation), func(b *testing.B) {
				data := numberedChoices(n)
				var index *choiceSearchIndex
				if operation == "cached-changed" {
					index = searchOnce(nil, data, "item", nil).index
				}
				var result choiceSearchResult
				turn := false
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					query := "000"
					turn = !turn
					if turn {
						query = "001"
					}
					result = searchOnce(index, data, query, nil)
				}
				b.StopTimer()
				runtime.KeepAlive(result)
			})
		}
	}
}
