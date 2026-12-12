package main

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestStableSortOwnsResultsAndLeavesInputOrder(t *testing.T) {
	rows := []record{{0, "b", 2}, {1, "a", 1}, {2, "a", 2}, {3, "a", 2}}
	original := slices.Clone(rows)
	got, err := sortedRecords(context.Background(), rows, []ui.SortOrder{{Column: "name"}, {Column: "score", Descending: true}})
	if err != nil || !slices.Equal(got, []record{rows[2], rows[3], rows[1], rows[0]}) || !slices.Equal(rows, original) {
		t.Fatalf("sort=%v error=%v input=%v", got, err, rows)
	}
	got[0].Name = "edited"
	if !slices.Equal(rows, original) {
		t.Fatal("output aliases immutable input")
	}
	_, _ = sortedRecords(context.Background(), rows, []ui.SortOrder{{Column: "score"}})
	if got[0].Name != "edited" {
		t.Fatal("a later job reused published output")
	}
}

func TestManualSortPublishesAndCleansUp(t *testing.T) {
	a := newApplication([]record{{0, "b", 2}, {1, "a", 1}, {2, "c", 0}})
	tt := ui.NewTester(a.view, 820, 620)
	t.Cleanup(tt.Close)
	settle := func() {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for a.busy.Peek() && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
			tt.Frame()
		}
		if a.busy.Peek() {
			t.Fatal("the sort did not publish")
		}
	}
	if err := tt.Click("Name"); err != nil {
		t.Fatal(err)
	}
	settle()
	if a.items.Peek()[0].ID != 1 || a.version != 1 {
		t.Fatal("the header did not request and publish one manual sort")
	}
	if err := tt.Click("Restore original order"); err != nil {
		t.Fatal(err)
	}
	settle()
	if !slices.Equal(a.items.Peek(), a.original) || a.version != 2 {
		t.Fatal("restoring input order started an extra sort or retained the old order")
	}
	clean(t, tt)
	tt.Close()
	select {
	case <-a.done:
	case <-time.After(2 * time.Second):
		t.Fatal("unmount did not stop the sorting worker")
	}
	if !a.closed || a.lifetime.Err() != context.Canceled {
		t.Fatal("unmount did not cancel the example lifetime")
	}
}

func clean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatalf("lifecycle: untracked=%v writes=%v effects=%v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
	if m := tt.DisposedMemos(); len(m) > 0 {
		t.Fatal("disposed memos", m)
	}
}

type cancelDuringWork struct {
	context.Context
	checks int
}

func (c *cancelDuringWork) Err() error {
	c.checks++
	if c.checks >= 6 {
		return context.Canceled
	}
	return nil
}

func TestSortCancellationAndObsoletePublication(t *testing.T) {
	ctx := &cancelDuringWork{Context: context.Background()}
	if rows, err := sortedRecords(ctx, make([]record, 1024), []ui.SortOrder{{Column: "score"}}); err != context.Canceled || rows != nil {
		t.Fatal("canceled merge published rows")
	}
	a := newApplication([]record{{0, "Current", 0}})
	a.version = 2
	a.busy.Set(true)
	a.accept(sortRequest{ctx: context.Background(), generation: 1}, []record{{1, "Old", 0}})
	if a.items.Peek()[0].ID != 0 || !a.busy.Peek() {
		t.Fatal("obsolete generation published")
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	a.accept(sortRequest{ctx: canceled, generation: 2}, []record{{1, "Canceled", 0}})
	if a.items.Peek()[0].ID != 0 {
		t.Fatal("canceled result published")
	}
	a.accept(sortRequest{ctx: context.Background(), generation: 2}, []record{{2, "Latest", 0}})
	if a.items.Peek()[0].ID != 2 || a.busy.Peek() {
		t.Fatal("latest result was not accepted")
	}
	a.close()
	a.accept(sortRequest{ctx: context.Background(), generation: 2}, nil)
	if len(a.items.Peek()) != 1 {
		t.Fatal("closed owner accepted a delayed result")
	}
}
