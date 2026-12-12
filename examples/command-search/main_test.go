package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	nui "github.com/josexy/nuxt-ui-go/ui"
)

func TestRemoteSearchRejectsGenerationsErrorsAndCleanup(t *testing.T) {
	type response struct {
		id  string
		err error
	}
	type job struct {
		ctx           context.Context
		query, parent string
		reply         chan response
		returned      chan struct{}
	}
	jobs := make(chan job, 8)
	fetch := func(ctx context.Context, query, parent string) ([]nui.CommandAction, error) {
		j := job{ctx, query, parent, make(chan response, 1), make(chan struct{})}
		jobs <- j
		r := <-j.reply // Deliberately finish even after cancellation.
		defer close(j.returned)
		return []nui.CommandAction{{ID: r.id, Label: r.id}}, r.err
	}
	a, shown := newApplication(), ui.NewSignal(true)
	tt := ui.NewTester(func() { ui.Show(shown.Get, func() { a.mountSearch(fetch) }) }, 320, 200)
	defer tt.Close()
	next := func() job {
		t.Helper()
		select {
		case j := <-jobs:
			return j
		case <-time.After(5 * time.Second):
			t.Fatal("request missing")
			return job{}
		}
	}
	finish := func(j job, r response) {
		t.Helper()
		j.reply <- r
		select {
		case <-j.returned:
		case <-time.After(5 * time.Second):
			t.Fatal("request did not finish")
		}
		tt.Advance(20 * time.Millisecond)
	}
	a.open.Set(true)
	tt.Frame()
	first := next()
	a.query.Set("new")
	tt.Frame()
	second := next()
	a.query.Set("")
	tt.Frame()
	third := next()
	if first.ctx.Err() == nil || second.ctx.Err() == nil || !a.results.Peek().Pending {
		t.Fatal("query change did not cancel")
	}
	finish(first, response{id: "obsolete same query"})
	finish(second, response{id: "obsolete other query"})
	if !a.results.Peek().Pending || len(a.results.Peek().Items) != 0 {
		t.Fatal("stale request published")
	}
	finish(third, response{id: "current"})
	deadline := time.Now().Add(5 * time.Second)
	for a.results.Peek().Pending && time.Now().Before(deadline) {
		tt.Advance(20 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
	if got := a.results.Peek(); got.Pending || len(got.Items) != 1 || got.Items[0].ID != "current" {
		t.Fatal("current request missing", got)
	}
	a.parent.Set("settings")
	tt.Frame()
	fourth := next()
	if fourth.parent != "settings" {
		t.Fatal("parent not captured")
	}
	finish(fourth, response{err: errors.New("service unavailable")})
	deadline = time.Now().Add(5 * time.Second)
	for a.results.Peek().Pending && time.Now().Before(deadline) {
		tt.Advance(20 * time.Millisecond)
		time.Sleep(time.Millisecond)
	}
	if a.results.Peek().Error != "service unavailable" {
		t.Fatal("missing error")
	}
	a.query.Set("closing")
	tt.Frame()
	closing := next()
	a.open.Set(false)
	tt.Frame()
	if closing.ctx.Err() == nil {
		t.Fatal("close did not cancel")
	}
	finish(closing, response{id: "after close"})
	a.open.Set(true)
	tt.Frame()
	last := next()
	shown.Set(false)
	tt.Frame()
	if last.ctx.Err() == nil {
		t.Fatal("unmount did not cancel")
	}
	finish(last, response{id: "after unmount"})
	if got := a.results.Peek(); !got.Pending || len(got.Items) != 0 {
		t.Fatal("removed owner published", got)
	}
	if len(tt.Untracked()) != 0 || len(tt.OwnedWrites()) != 0 || len(tt.StaticEffects()) != 0 {
		t.Fatal("lifecycle", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
	if m := tt.DisposedMemos(); len(m) > 0 {
		t.Fatal("disposed memos", m)
	}
}
