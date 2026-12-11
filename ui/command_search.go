package nui

import (
	"container/heap"
	"context"
	"slices"
	"unicode"
)

// commandMarks are rune positions within the displayed fields. They are plain
// immutable data shared with the existing choice-search worker.
type commandMarks struct{ label, description, suffix []int }
type commandHit struct {
	index, score int
	marks        commandMarks
}
type commandHeap []commandHit

func (h commandHeap) Len() int { return len(h) }
func (h commandHeap) Less(i, j int) bool {
	if h[i].score == h[j].score {
		return h[i].index > h[j].index
	}
	return h[i].score < h[j].score
}
func (h commandHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *commandHeap) Push(v any)   { *h = append(*h, v.(commandHit)) }
func (h *commandHeap) Pop() any     { a := *h; v := a[len(a)-1]; *h = a[:len(a)-1]; return v }

func fuzzy(label, query []rune, scratch []int) ([]int, int, bool) {
	positions := scratch[:0]
	at, score, previous := 0, 0, -2
	for _, q := range query {
		found := false
		for at < len(label) {
			i := at
			at++
			if label[i] != q {
				continue
			}
			score += 10
			if i == previous+1 {
				score += 8
			}
			if i == 0 || unicode.IsSpace(label[i-1]) || label[i-1] == '-' {
				score += 12
			}
			score -= i / 4
			positions = append(positions, i)
			previous = i
			found = true
			break
		}
		if !found {
			return nil, 0, false
		}
	}
	return positions, score, true
}

// commandMatches keeps at most limit hits, with the previous fuzzy ordering,
// using the same normalized immutable records and cancellation as other choices.
func (x *choiceSearchIndex) commandMatches(ctx context.Context, query string, limit int) ([]int, map[int]commandMarks) {
	limit = commandLimit(limit)
	q := []rune(query)
	var scratch [4][]int
	for i := range scratch {
		scratch[i] = make([]int, 0, len(q))
	}
	hits := commandHeap{}
	for i, texts := range x.commandRunes {
		if choiceSearchCancelled(ctx, i) {
			return nil, nil
		}
		var marks [4][]int
		score, found := 0, false
		for field, text := range texts {
			if x.fields&(1<<field) == 0 {
				continue
			}
			positions, points, ok := fuzzy(text, q, scratch[field])
			if !ok {
				continue
			}
			marks[field] = positions
			points -= [4]int{0, 10, 5, 20}[field]
			if !found || points > score {
				score, found = points, true
			}
		}
		if !found || len(hits) >= limit && score <= hits[0].score {
			continue
		}
		hit := commandHit{i, score, commandMarks{slices.Clone(marks[0]), slices.Clone(marks[1]), slices.Clone(marks[2])}}
		if len(hits) < limit {
			heap.Push(&hits, hit)
		} else {
			hits[0] = hit
			heap.Fix(&hits, 0)
		}
	}
	slices.SortFunc(hits, func(a, b commandHit) int {
		if a.score != b.score {
			return b.score - a.score
		}
		return a.index - b.index
	})
	indices := make([]int, len(hits))
	marks := make(map[int]commandMarks, len(hits))
	for i, hit := range hits {
		indices[i] = hit.index
		marks[hit.index] = hit.marks
	}
	return indices, marks
}
func commandLimit(n int) int {
	if n <= 0 {
		return 200
	}
	return min(n, 1000)
}
