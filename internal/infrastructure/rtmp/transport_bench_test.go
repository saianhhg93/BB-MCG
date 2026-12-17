// Benchmark for pooled AMF0 body encoding in hot RTMP outbound path.
package rtmp

import "testing"

func BenchmarkEncodeAMFBody(b *testing.B) {
	args := []interface{}{
		map[string]interface{}{
			"flag":  true,
			"score": 1200,
			"list":  []interface{}{1, 2, 3, 4, 5},
		},
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		out, err := encodeAMFBody(args)
		if err != nil || len(out) == 0 {
			b.Fatal(err)
		}
	}
}
