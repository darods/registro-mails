package functions

import "testing"

func TestSplitRangesCoversEveryLine(t *testing.T) {
	cases := []int{0, 1, 2, 3, 4, 5, 517425}
	for _, n := range cases {
		ranges := splitRanges(n, 4)
		if len(ranges) != 4 {
			t.Fatalf("n=%d: got %d ranges", n, len(ranges))
		}
		seen := 0
		next := 1
		for i, r := range ranges {
			from, to := r[0], r[1]
			if from > to {
				continue
			}
			if from != next {
				t.Fatalf("n=%d shard %d: expected start %d, got %d", n, i, next, from)
			}
			if to < from {
				t.Fatalf("n=%d shard %d: inverted range %v", n, i, r)
			}
			seen += to - from + 1
			next = to + 1
		}
		if seen != n {
			t.Fatalf("n=%d: covered %d lines", n, seen)
		}
	}
}
