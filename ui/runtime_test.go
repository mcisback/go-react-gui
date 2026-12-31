package ui

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
)

func column(children ...Node) Node { return Column(children...) }

func TestCounter(t *testing.T) {
	w := open(t, func(ctx Context) Node {
		count := UseState(ctx, "count", 0)
		return ColumnWithProps(StackProps{Gap: 16, Padding: 24},
			Text(fmt.Sprintf("Count: %d", count.Get())),
			Button("Increment", func() { count.Update(func(n int) int { return n + 1 }) }),
			Button("Reset", func() { count.Set(0) }),
		)
	})
	w.expect("Count: 0|Increment|Reset")
	w.Click("Increment")
	w.Click("Increment")
	w.expect("Count: 2|Increment|Reset")
	w.Click("Reset")
	w.expect("Count: 0|Increment|Reset")
}

func TestClickWithinOneFrame(t *testing.T) {
	clicks := 0
	w := open(t, func(ctx Context) Node { return Button("Go", func() { clicks++ }) })
	w.moveTo("Go")
	w.Frame(down, up, down, up)
	if clicks != 2 {
		t.Errorf("%d clicks, want 2", clicks)
	}
}

func TestIdleDoesNothing(t *testing.T) {
	evals := 0
	var s State[int]
	w := open(t, func(ctx Context) Node {
		evals++
		s = UseState(ctx, "s", 1)
		return Text("static")
	})
	if w.Frame() || evals != 1 {
		t.Errorf("idle frame redrew or evaluated (%d evaluations)", evals)
	}
	s.Set(1)
	if w.Frame() || evals != 1 {
		t.Error("setting an equal value caused work")
	}
	s.Set(2)
	if w.Frame() {
		t.Error("an evaluation without visible change caused a redraw")
	}
	if evals != 2 {
		t.Errorf("%d evaluations, want 2", evals)
	}
}

func TestUpdatesAreBatched(t *testing.T) {
	evals := 0
	var a, b State[int]
	w := open(t, func(ctx Context) Node {
		evals++
		a, b = UseState(ctx, "a", 0), UseState(ctx, "b", 0)
		return Text(fmt.Sprint(a.Get(), b.Get()))
	})
	for range 100 {
		a.Update(func(n int) int { return n + 1 })
		b.Set(a.Get())
	}
	w.expect("100 100")
	if evals != 2 {
		t.Errorf("%d evaluations, want 2", evals)
	}
}

func TestConcurrentUpdates(t *testing.T) {
	var count State[int]
	var ctx0 Context
	w := open(t, func(ctx Context) Node {
		ctx0 = ctx
		count = UseState(ctx, "count", 0)
		return Text(fmt.Sprint(count.Get()))
	})
	dispatched := 0 // only touched on the UI thread
	var wg sync.WaitGroup
	handle, ctx := count, ctx0 // the component keeps assigning the variables
	for range 8 {
		wg.Go(func() {
			for range 500 {
				handle.Update(func(n int) int { return n + 1 })
				Dispatch(ctx, func() { dispatched++ })
			}
		})
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	for running := true; running; {
		select {
		case <-done:
			running = false
		default:
			w.Frame()
		}
	}
	w.expect("4000")
	if dispatched != 4000 {
		t.Errorf("%d dispatched functions ran", dispatched)
	}
}

type itemProps struct{ name string }

func item(ctx Context, p itemProps) Node {
	first := UseState(ctx, "first", p.name) // remembers the name it was mounted with
	return Text(p.name + ":" + first.Get())
}

func TestKeyedChildrenKeepTheirState(t *testing.T) {
	var names State[string]
	w := open(t, func(ctx Context) Node {
		names = UseState(ctx, "names", "a b c")
		var items []Node
		for name := range strings.FieldsSeq(names.Get()) {
			items = append(items, Keyed(name, ComponentWithProps(item, itemProps{name})))
		}
		return column(items...)
	})
	for _, c := range []struct{ names, want string }{
		{"a b c", "a:a|b:b|c:c"},
		{"c a b", "c:c|a:a|b:b"},
		{"x c b y", "x:x|c:c|b:b|y:y"},
		{"b", "b:b"},
		{"", ""},
		{"b a", "b:b|a:a"},
	} {
		names.Set(c.names)
		w.expect(c.want)
	}
}

func TestUnkeyedChildrenAreMatchedByPosition(t *testing.T) {
	var step State[int]
	w := open(t, func(ctx Context) Node {
		step = UseState(ctx, "step", 0)
		var banner Node
		if step.Get() == 1 {
			banner = Text("banner")
		}
		name := "x"
		if step.Get() == 2 {
			name = "y"
		}
		return column(banner, ComponentWithProps(item, itemProps{name}))
	})
	w.expect("x:x")
	step.Set(1)
	w.expect("banner|x:x") // a nil node keeps its place
	step.Set(2)
	w.expect("y:x") // same position, same instance
}

func TestDifferentComponentGetsNewState(t *testing.T) {
	one := func(ctx Context) Node { return Text(UseState(ctx, "s", "one").Get()) }
	two := func(ctx Context) Node { return Text(UseState(ctx, "s", "two").Get()) }
	var second State[bool]
	w := open(t, func(ctx Context) Node {
		second = UseState(ctx, "second", false)
		if second.Get() {
			return Component(two)
		}
		return Component(one)
	})
	w.expect("one")
	second.Set(true)
	w.expect("two")
	second.Set(false)
	w.expect("one")
}

func generic[T any](ctx Context, v T) Node {
	return Text(fmt.Sprintf("%v/%v", v, UseState(ctx, "first", v).Get()))
}

func TestGenericInstantiationsAreDistinct(t *testing.T) {
	type meters int
	var second State[bool]
	w := open(t, func(ctx Context) Node {
		second = UseState(ctx, "second", false)
		if second.Get() {
			return ComponentWithProps(generic[meters], 2)
		}
		return ComponentWithProps(generic[int], 1)
	})
	second.Set(true)
	w.expect("2/2")
}

func TestFragments(t *testing.T) {
	var on State[bool]
	inner := func(ctx Context) Node {
		on = UseState(ctx, "on", false)
		if on.Get() {
			return Fragment(Text("b1"), Fragment(Text("b2")))
		}
		return nil
	}
	w := open(t, func(ctx Context) Node { return column(Text("a"), Component(inner), Text("c")) })
	w.expect("a|c")
	on.Set(true)
	w.expect("a|b1|b2|c")
	on.Set(false)
	w.expect("a|c")
}

func TestEffects(t *testing.T) {
	var log []string
	take := func() string { s := strings.Join(log, " "); log = nil; return s }
	effect := func(name string) func() func() {
		return func() func() {
			log = append(log, "+"+name)
			return func() { log = append(log, "-"+name) }
		}
	}
	var dep, other State[int]
	var skip, gone State[bool]
	child := func(ctx Context) Node {
		dep, other, skip = UseState(ctx, "value", 0), UseState(ctx, "other", 0), UseState(ctx, "skip", false)
		UseEffect(ctx, "once", effect("once"), Once())
		UseEffect(ctx, "dep", effect(fmt.Sprint("dep", dep.Get())), On(dep.Get()))
		if !skip.Get() {
			UseEffect(ctx, "always", effect("always"), Always())
		}
		return nil
	}
	w := open(t, func(ctx Context) Node {
		gone = UseState(ctx, "gone", false)
		UseEffect(ctx, "parent", effect("parent"), Once())
		if gone.Get() {
			return nil
		}
		return Component(child)
	})
	check := func(step, want string) {
		t.Helper()
		if got := take(); got != want {
			t.Errorf("%s: %q, want %q", step, got, want)
		}
	}
	check("mount", "+once +dep0 +always +parent")
	other.Set(1)
	w.Frame()
	check("update", "-always +always")
	dep.Set(1)
	w.Frame()
	check("dependency", "-dep0 -always +dep1 +always")
	skip.Set(true)
	w.Frame()
	check("skipped effect", "-always")
	gone.Set(true)
	w.Frame()
	check("unmount", "-dep1 -once")
	dep.Set(5) // harmless
	w.Frame()
	check("update after unmount", "")
	w.Close()
	check("close", "-parent")
}

func TestStateSetInEffectShowsInTheSameFrame(t *testing.T) {
	w := open(t, func(ctx Context) Node {
		s := UseState(ctx, "s", "before")
		UseEffect(ctx, "e", func() func() { s.Set("after"); return nil }, Once())
		return Text(s.Get())
	})
	if got := w.Text(); got != "after" {
		t.Errorf("first frame shows %q", got)
	}
}

func TestMemoAndRef(t *testing.T) {
	computed := 0
	var in, tick State[int]
	var ref *Ref[int]
	w := open(t, func(ctx Context) Node {
		in, tick = UseState(ctx, "in", 2), UseState(ctx, "tick", 0)
		ref = UseRef(ctx, "evals", 0)
		ref.Current++
		sq := UseMemo(ctx, "square", func() int { computed++; return in.Get() * in.Get() }, On(in.Get()))
		return Text(fmt.Sprint(sq))
	})
	tick.Set(1)
	w.expect("4")
	in.Set(3)
	w.expect("9")
	if computed != 2 || ref.Current != 3 {
		t.Errorf("computed %d times in %d evaluations", computed, ref.Current)
	}
}

var testContext = NewContext("test", "fallback")

func TestContextReachesThroughMemo(t *testing.T) {
	evals := 0
	leaf := func(ctx Context, _ int) Node { evals++; return Text(UseContext(ctx, testContext)) }
	middle := func(ctx Context, _ int) Node { return Memo(leaf, 0) }
	var v, tick State[string]
	w := open(t, func(ctx Context) Node {
		v, tick = UseState(ctx, "v", "one"), UseState(ctx, "tick", "")
		return column(
			Memo(leaf, 0),
			testContext.Provide(v.Get(), Memo(middle, 0), testContext.Provide("inner", Memo(leaf, 0))),
		)
	})
	w.expect("fallback|one|inner")
	evals = 0
	tick.Set("x")
	w.Frame()
	if evals != 0 {
		t.Errorf("%d evaluations although nothing relevant changed", evals)
	}
	v.Set("two")
	w.expect("fallback|two|inner")
	if evals != 1 {
		t.Errorf("%d evaluations, want only the affected one", evals)
	}
}

func TestOnlyAffectedComponentsAreEvaluated(t *testing.T) {
	counts := map[string]int{}
	states := map[string]State[int]{}
	leaf := func(ctx Context, name string) Node {
		counts[name]++
		states[name] = UseState(ctx, "s", 0)
		return Text(fmt.Sprint(name, states[name].Get()))
	}
	w := open(t, func(ctx Context) Node {
		counts["app"]++
		return column(ComponentWithProps(leaf, "a"), ComponentWithProps(leaf, "b"))
	})
	states["b"].Set(7)
	w.expect("a0|b7")
	if counts["app"] != 1 || counts["a"] != 1 || counts["b"] != 2 {
		t.Errorf("evaluations: %v", counts)
	}
}

func TestReusedNodeIsSkipped(t *testing.T) {
	evals := 0
	child := func(ctx Context) Node { evals++; return Text("child") }
	var open_ State[bool]
	frame := func(ctx Context, children []Node) Node {
		open_ = UseState(ctx, "open", false)
		return column(children...)
	}
	w := open(t, func(ctx Context) Node { return ComponentWithProps(frame, []Node{Component(child)}) })
	open_.Set(true)
	w.expect("child")
	if evals != 1 {
		t.Errorf("children passed through were evaluated %d times", evals)
	}
}

func Broken(ctx Context) Node {
	n := UseState(ctx, "n", 0)
	brokenState = n
	if n.Get() == 1 {
		panic("boom")
	}
	return Text(fmt.Sprint("fine ", n.Get()))
}

var brokenState State[int]

func TestPanicIsContained(t *testing.T) {
	w := open(t, func(ctx Context) Node { return column(Text("before"), Keyed("k", Component(Broken))) })
	brokenState.Set(1)
	w.Frame()
	w.expectError("panic in component", "ui.Broken[k]: boom")
	if got := w.Text(); !strings.HasPrefix(got, "before|panic in") {
		t.Errorf("on screen: %q", got)
	}
	brokenState.Set(2)
	w.expect("before|fine 2")
}

func TestHandlerAndEffectPanics(t *testing.T) {
	w := open(t, func(ctx Context) Node {
		UseEffect(ctx, "bad", func() func() { panic("effect boom") }, Once())
		return Button("Go", func() { panic("click boom") })
	})
	w.expectError(`effect "bad"`, "effect boom")
	w.Click("Go")
	w.expectError("event handler", "click boom")
}

func TestDiagnostics(t *testing.T) {
	var kept Context
	for _, c := range []struct {
		name string
		app  func(Context) Node
		want []string
	}{
		{"duplicate id", func(ctx Context) Node {
			UseState(ctx, "x", 0)
			UseRef(ctx, "x", 0)
			return nil
		}, []string{`UseRef("x")`, "already used by UseState"}},
		{"uncomparable dependency", func(ctx Context) Node {
			tick := UseState(ctx, "tick", 0)
			UseEffect(ctx, "again", func() func() { tick.Set(1); return nil }, Once())
			UseEffect(ctx, "e", func() func() { return nil }, On([]int{1}))
			return nil
		}, []string{`"e"`, "[]int", "cannot be compared"}},
		{"changed type", func(ctx Context) Node {
			tick := UseState(ctx, "tick", 0)
			UseEffect(ctx, "again", func() func() { tick.Set(1); return nil }, Once())
			if tick.Get() == 0 {
				UseState(ctx, "v", 1)
			} else {
				UseState(ctx, "v", "one")
			}
			return nil
		}, []string{`UseState("v")`, "different id"}},
		{"stale context", func(ctx Context) Node {
			UseEffect(ctx, "e", func() func() { UseState(kept, "late", 0); return nil }, Once())
			kept = ctx
			return nil
		}, []string{`UseState("late")`, "outside the evaluation"}},
		{"duplicate keys", func(ctx Context) Node {
			return column(Keyed(1, Spacer()), Keyed(1, Spacer()))
		}, []string{"duplicate key 1"}},
	} {
		t.Run(c.name, func(t *testing.T) { open(t, c.app).expectError(c.want...) })
	}
}

func TestUpdateLoopIsReportedAndDoesNotHang(t *testing.T) {
	w := open(t, func(ctx Context) Node {
		n := UseState(ctx, "n", 0)
		UseEffect(ctx, "loop", func() func() { n.Set(n.Get() + 1); return nil }, Always())
		return nil
	})
	for range 100 {
		w.Frame()
	}
	if len(w.errs) != 1 {
		t.Errorf("%d reports, want 1", len(w.errs))
	}
	w.expectError("update loop")
}

func TestStateOfIncomparableType(t *testing.T) {
	var s State[[]int]
	var a State[any]
	w := open(t, func(ctx Context) Node {
		s, a = UseState(ctx, "s", []int{1}), UseState[any](ctx, "a", []int{1})
		return Text(fmt.Sprint(s.Get(), a.Get()))
	})
	s.Update(func(v []int) []int { return append(slices.Clone(v), 2) })
	a.Set([]int{3})
	w.expect("[1 2] [3]")
}

type row struct {
	id       int
	label    string
	selected bool
}

func rowComponent(ctx Context, r row) Node {
	return RowWithProps(StackProps{Gap: 8}, Text(r.label), Spacer(), Button("Select", nil))
}

func benchList(b *testing.B, memo bool, update func(rows []row, i int)) {
	const n = 1000
	rows := make([]row, n)
	for i := range rows {
		rows[i] = row{id: i, label: fmt.Sprint("Row ", i)}
	}
	var version State[int]
	w := open(b, func(ctx Context) Node {
		version = UseState(ctx, "version", 0)
		nodes := make([]Node, len(rows))
		for i, r := range rows {
			if memo {
				nodes[i] = Keyed(r.id, Memo(rowComponent, r))
			} else {
				nodes[i] = Keyed(r.id, ComponentWithProps(rowComponent, r))
			}
		}
		return column(nodes...)
	})
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		i++
		update(rows, i)
		version.Set(i)
		w.Frame()
	}
}

func BenchmarkList1000EvaluateAll(b *testing.B) {
	benchList(b, false, func([]row, int) {})
}

func BenchmarkList1000MemoOneChanged(b *testing.B) {
	benchList(b, true, func(rows []row, i int) { rows[i%1000].selected = !rows[i%1000].selected })
}

func BenchmarkList1000MemoReverse(b *testing.B) {
	benchList(b, true, func(rows []row, _ int) { slices.Reverse(rows) })
}

func BenchmarkCounterUpdate(b *testing.B) {
	var s State[int]
	w := open(b, func(ctx Context) Node {
		s = UseState(ctx, "s", 0)
		return column(Text(fmt.Sprint(s.Get()%10)), Button("Increment", nil))
	})
	b.ReportAllocs()
	for b.Loop() {
		s.Update(func(n int) int { return n + 1 })
		w.Frame()
	}
}

func BenchmarkIdleFrame(b *testing.B) {
	w := open(b, func(ctx Context) Node { return Text("idle") })
	b.ReportAllocs()
	for b.Loop() {
		w.Frame()
	}
}
