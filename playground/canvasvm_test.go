package playground

import (
	"math"
	"strings"
	"testing"

	"github.com/go-slides/slides/deck"
	sedit "github.com/go-slides/slides/edit"
	"github.com/go-slides/slides/editor"
)

// designHost is a host that can talk to the preview frame about the design mode.
type designHost struct {
	*fakeHost
	posts []DesignMessage
}

func (h *designHost) PostDesign(m DesignMessage) { h.posts = append(h.posts, m) }

// planHold is a transport that answers renders at once, as the worker does, and
// keeps the gesture requests until the test answers them.
type planHold struct {
	vm    *ViewModel
	held  []Request
	early []Request
	hold  bool
}

func (p *planHold) Send(r Request) {
	if p.vm == nil {
		p.early = append(p.early, r) // the view-model is still being built
		return
	}
	if r.Gesture != nil && p.hold {
		p.held = append(p.held, r)
		return
	}
	p.vm.Receive(Serve(r))
}

const designDeck = "# T\n\n![w:200 cat](a.png) and ![dog](b.png)\n\n![h:50 bird](c.png)\n"

// designVM is a view-model in design mode on src, with an editor that applies
// each change as one step (counted).
func designVM(t *testing.T, src string, hold bool) (*ViewModel, *designHost, *planHold, *int) {
	t.Helper()
	SetLocale("en")
	t.Cleanup(func() { SetLocale("en") })
	h := &designHost{fakeHost: newHost()}
	tr := &planHold{hold: hold}
	vm := NewViewModel(tr, h, "")
	tr.vm = vm
	for _, r := range tr.early {
		vm.Receive(Serve(r))
	}
	steps := 0
	vm.Insert.Apply = func(c Change) {
		steps++
		vm.Source.Set(Replace(vm.Source.Get(), c))
	}
	vm.Source.Set(src)
	vm.Canvas.On.Set(true)
	return vm, h, tr, &steps
}

func f(v float64) *float64 { return &v }

func TestDesignModeCarriesTheMapOfTheImages(t *testing.T) {
	vm, h, _, _ := designVM(t, designDeck, false)
	m := vm.Canvas.Map()
	if m == nil {
		t.Fatal("design mode on: the render carries no map")
	}
	var ids []string
	for _, b := range m.Blocks {
		ids = append(ids, b.Images...)
	}
	if got := strings.Join(ids, " "); got != "s0.b1.i0 s0.b1.i1 s0.b2.i0" {
		t.Errorf("image ids %q", got)
	}
	if last := h.posts[len(h.posts)-1]; !last.On || last.Unit != "px" || last.Map == nil || last.LockTip == "" {
		t.Errorf("the frame was told %+v", last)
	}
	vm.Canvas.On.Set(false)
	if last := h.posts[len(h.posts)-1]; last.On || last.Map != nil {
		t.Errorf("design off: the frame was told %+v", last)
	}
	if vm.last.Design {
		t.Error("design off: the render still asks for the map")
	}
}

func TestOneGestureIsOneTextEditAndOneUndoStep(t *testing.T) {
	vm, _, _, steps := designVM(t, designDeck, false)
	vm.Canvas.Gesture(Gesture{ID: "s0.b1.i0", Width: f(320), Unit: "px"})
	if *steps != 1 {
		t.Fatalf("%d editor changes for one gesture", *steps)
	}
	if want := "![w:320 cat](a.png) and ![dog](b.png)"; !strings.Contains(vm.Source.Get(), want) {
		t.Errorf("source %q lacks %q", vm.Source.Get(), want)
	}
	if !strings.Contains(vm.Status.Get(), "Resized") {
		t.Errorf("status %q", vm.Status.Get())
	}
	// the preview follows: the render of the new text carries the map again
	if vm.Canvas.Map() == nil || vm.Canvas.src != vm.Source.Get() {
		t.Error("the map is not that of the new text")
	}
	// height only, on an image that has one, then both on one that has none
	vm.Canvas.Gesture(Gesture{ID: "s0.b2.i0", Height: f(80), Unit: "px"})
	vm.Canvas.Gesture(Gesture{ID: "s0.b1.i1", Width: f(120), Height: f(90), Unit: "px"})
	if *steps != 3 {
		t.Errorf("%d changes for three gestures", *steps)
	}
	for _, want := range []string{"![h:80 bird](c.png)", "![dog w:120 h:90](b.png)"} {
		if !strings.Contains(vm.Source.Get(), want) {
			t.Errorf("source %q lacks %q", vm.Source.Get(), want)
		}
	}
}

func TestPercentUnit(t *testing.T) {
	vm, _, _, _ := designVM(t, "# T\n\n![cat](a.png)\n", false)
	vm.Canvas.Unit.Set(1)
	vm.Canvas.Gesture(Gesture{ID: "s0.b1.i0", Width: f(40), Unit: "%"})
	if vm.Canvas.unit() != "%" {
		t.Error("the unit is not %")
	}
	// the renderer ignores a percentage on this image: the editor refuses, and the
	// page says so (in its language) rather than writing a size nothing shows
	if vm.Source.Get() != "# T\n\n![cat](a.png)\n" || vm.Status.Get() != T(KDesignUnsupported) {
		t.Errorf("source %q, status %q", vm.Source.Get(), vm.Status.Get())
	}
}

func TestAStaleGestureIsRefusedInThePagesLanguage(t *testing.T) {
	vm, _, tr, steps := designVM(t, designDeck, true)
	vm.Canvas.Gesture(Gesture{ID: "s0.b1.i0", Width: f(300), Unit: "px"})
	if len(tr.held) != 1 {
		t.Fatalf("%d gesture requests", len(tr.held))
	}
	// the text moves while the worker plans: the plan is for another text
	vm.Source.Set(designDeck + "\nmore\n")
	vm.Receive(Serve(tr.held[0]))
	if *steps != 0 {
		t.Error("a gesture planned on another text was applied")
	}
	if got, want := vm.Status.Get(), T(KDesignStale); got != want {
		t.Errorf("status %q, want %q", got, want)
	}
	// the digest of an older render is refused by the editor itself
	vm.Canvas.design.Digest = "0-0000000000000000"
	vm.Canvas.Gesture(Gesture{ID: "s0.b1.i0", Width: f(300), Unit: "px"})
	tr.hold = false
	vm.Receive(Serve(tr.held[1]))
	if *steps != 0 || vm.Status.Get() != T(KDesignStale) {
		t.Errorf("a wrong digest: %d changes, status %q", *steps, vm.Status.Get())
	}
	SetLocale("fr")
	if vm.Canvas.design != nil {
		vm.Canvas.refuse("stale")
	}
	if !strings.Contains(vm.Status.Get(), "diaporama") {
		t.Errorf("in French: %q", vm.Status.Get())
	}
}

func TestRefusalsAreSaidInEveryLanguage(t *testing.T) {
	t.Cleanup(func() { SetLocale("en") })
	for _, code := range []string{"stale", "unsafe", "unsupported", "locked", "bad-size", "no-target", "parse", "bad-request"} {
		seen := map[string]Lang{}
		for _, l := range Langs {
			SetLocale(string(l))
			s := designRefusal(code)
			if s == "" || strings.HasPrefix(s, "design.") {
				t.Errorf("%s %s: %q", l, code, s)
			}
			if o, dup := seen[s]; dup && l != LangEN && o != LangEN && l != o {
				t.Errorf("%s: %s and %s say the same %q", code, l, o, s)
			}
			seen[s] = l
		}
	}
}

func TestAGestureNoOneCanTrustIsRefused(t *testing.T) {
	vm, _, tr, steps := designVM(t, designDeck, true)
	for name, g := range map[string]Gesture{
		"no id":      {Width: f(10), Unit: "px"},
		"bad id":     {ID: "s0.b1.i0 <script>", Width: f(10), Unit: "px"},
		"no size":    {ID: "s0.b1.i0", Unit: "px"},
		"zero":       {ID: "s0.b1.i0", Width: f(0), Unit: "px"},
		"negative":   {ID: "s0.b1.i0", Width: f(-5), Unit: "px"},
		"NaN":        {ID: "s0.b1.i0", Width: f(math.NaN()), Unit: "px"},
		"Inf":        {ID: "s0.b1.i0", Height: f(math.Inf(1)), Unit: "px"},
		"huge":       {ID: "s0.b1.i0", Width: f(1e12), Unit: "px"},
		"bad unit":   {ID: "s0.b1.i0", Width: f(10), Unit: "em"},
		"empty unit": {ID: "s0.b1.i0", Width: f(10)},
	} {
		vm.Canvas.Gesture(g)
		if len(tr.held) != 0 || *steps != 0 {
			t.Errorf("%s: a request was sent or a change made", name)
		}
	}
	// a gesture outside the design mode, or with no map, is stale
	vm.Canvas.On.Set(false)
	vm.Canvas.Gesture(Gesture{ID: "s0.b1.i0", Width: f(10), Unit: "px"})
	if len(tr.held) != 0 || vm.Status.Get() != T(KDesignStale) {
		t.Errorf("design off: %d requests, status %q", len(tr.held), vm.Status.Get())
	}
}

func TestAnUnknownImageIsARefusalNotAnEdit(t *testing.T) {
	vm, _, tr, steps := designVM(t, designDeck, true)
	vm.Canvas.Gesture(Gesture{ID: "s0.b9.i0", Width: f(10), Unit: "px"})
	vm.Receive(Serve(tr.held[0]))
	if *steps != 0 || vm.Status.Get() != T(KDesignNoTarget) {
		t.Errorf("%d changes, status %q", *steps, vm.Status.Get())
	}
}

func TestAGestureThatChangesNothingIsNotAStep(t *testing.T) {
	vm, _, _, steps := designVM(t, designDeck, false)
	vm.Canvas.Gesture(Gesture{ID: "s0.b1.i0", Width: f(200), Unit: "px"}) // it is 200 already
	if *steps != 0 {
		t.Errorf("%d changes for a size the image has", *steps)
	}
}

func TestLockedElementsAreListed(t *testing.T) {
	// a map with a locked slide: the frame shows its images as locked
	r := editor.Result{
		Digest: "d",
		Elements: []deck.Element{
			{ID: "s0.b1", Slide: 0, Span: [2]int{3, 5}},
			{ID: "s1.b0", Slide: 1, Lock: "templated"},
		},
		Images: []deck.Image{{ID: "s0.b1.i0", Element: "s0.b1"}, {ID: "s0.b1.i1", Element: "s0.b1", Background: true}},
	}
	d := buildDesign("a\n\nbcd\n", r)
	if len(d.Locked) != 1 || d.Locked[0] != 1 || len(d.Blocks) != 1 || len(d.Blocks[0].Images) != 1 || d.Blocks[0].Line != 2 {
		t.Errorf("%+v", d)
	}
}

func TestChangeOfMakesOneChangeOfManyEdits(t *testing.T) {
	src := "αβγ δ\nline ![a](x.png) two ![b](y.png)\nend"
	at := func(s string) int { return strings.Index(src, s) }
	edits := []sedit.TextEdit{
		{Start: at("a]"), End: at("a]") + 1, Text: "w:10 a"},
		{Start: at("b]"), End: at("b]") + 1, Text: "h:20 b"},
	}
	c, ok := changeOf(src, edits)
	if !ok {
		t.Fatal("not ok")
	}
	want, err := sedit.Apply(src, edits)
	if err != nil {
		t.Fatal(err)
	}
	if got := Replace(src, c); got != want {
		t.Errorf("change gives %q, edits give %q", got, want)
	}
	if c.From.Line != 1 || c.To.Line != 1 {
		t.Errorf("change %+v", c)
	}
	if _, ok := changeOf(src, nil); ok {
		t.Error("no edit, a change")
	}
	if _, ok := changeOf(src, []sedit.TextEdit{{Start: 5, End: 99999}}); ok {
		t.Error("an edit past the text was accepted")
	}
	if _, ok := changeOf(src, []sedit.TextEdit{{Start: 9, End: 12}, {Start: 4, End: 5}}); ok {
		t.Error("edits out of order were accepted")
	}
	if _, ok := changeOf(src, []sedit.TextEdit{{Start: -1, End: 2, Text: "x"}}); ok {
		t.Error("an edit before the text was accepted")
	}
	if _, ok := changeOf(src, []sedit.TextEdit{{Start: 3, End: 1}}); ok {
		t.Error("an edit that ends before it starts was accepted")
	}
	if _, ok := changeOf(src, []sedit.TextEdit{{Start: 2, End: 3, Text: "x"}, {Start: 4, End: len(src) + 1}}); ok {
		t.Error("an edit that ends past the text was accepted")
	}
	if _, ok := changeOf(src, []sedit.TextEdit{{Start: len(src), End: len(src), Text: "x"}}); !ok {
		t.Error("an edit at the very end was refused")
	}
}

func TestTheUnitFallsBackToPixels(t *testing.T) {
	vm, _, _, _ := designVM(t, designDeck, false)
	for _, i := range []int{-1, len(DesignUnits), 99} {
		vm.Canvas.Unit.Set(i)
		if got := vm.Canvas.unit(); got != "px" {
			t.Errorf("unit %d: %q", i, got)
		}
	}
	vm.Canvas.Unit.Set(len(DesignUnits) - 1)
	if got := vm.Canvas.unit(); got != DesignUnits[len(DesignUnits)-1] {
		t.Errorf("the last unit: %q", got)
	}
}

// answers to a gesture request: only the one asked for is taken, a failed or
// empty one says so, and a plan whose edits do not fit the text is stale.
func TestTheAnswerToAGestureIsCheckedBeforeItIsApplied(t *testing.T) {
	g := Gesture{ID: "s0.b1.i0", Width: f(320), Unit: "px"}
	ask := func() (*ViewModel, Request, *int) {
		vm, _, tr, steps := designVM(t, designDeck, true)
		vm.Canvas.Gesture(g)
		if len(tr.held) != 1 {
			t.Fatalf("%d gesture requests", len(tr.held))
		}
		return vm, tr.held[0], steps
	}
	// an answer to another request (one given up on) changes nothing and leaves the wait
	vm, req, steps := ask()
	other := req
	other.ID += 100
	vm.Receive(Serve(other))
	if *steps != 0 || vm.Canvas.gid != req.ID {
		t.Errorf("a foreign answer: %d changes, gid %d (want %d)", *steps, vm.Canvas.gid, req.ID)
	}
	vm.Receive(Serve(req))
	if *steps != 1 || vm.Canvas.gid != 0 {
		t.Errorf("the right answer: %d changes, gid %d", *steps, vm.Canvas.gid)
	}
	// a worker error is shown, the plan beside it is not applied
	vm, req, steps = ask()
	vm.Canvas.planned(Response{ID: req.ID, Error: "boom", Plan: &editor.PlanResult{Edits: []sedit.TextEdit{{Start: 0, End: 1, Text: "x"}}}})
	if *steps != 0 || !strings.Contains(vm.Status.Get(), "boom") || vm.Canvas.gid != 0 {
		t.Errorf("an error: %d changes, status %q", *steps, vm.Status.Get())
	}
	// no plan and no error: nothing applied, and no crash
	vm, req, steps = ask()
	vm.Canvas.planned(Response{ID: req.ID})
	if *steps != 0 || vm.Canvas.gid != 0 {
		t.Errorf("no plan: %d changes", *steps)
	}
	// edits that do not fit the text the plan was made for are stale
	vm, req, steps = ask()
	vm.Canvas.planned(Response{ID: req.ID, Plan: &editor.PlanResult{Edits: []sedit.TextEdit{{Start: 2, End: len(designDeck) + 50, Text: "x"}}}})
	if *steps != 0 || vm.Status.Get() != T(KDesignStale) || vm.Source.Get() != designDeck {
		t.Errorf("edits past the text: %d changes, status %q", *steps, vm.Status.Get())
	}
}

func TestPosOfCountsRunes(t *testing.T) {
	src := "αβγ\nδε"
	if p := posOf(src, strings.Index(src, "ε")); p != (Pos{1, 1}) {
		t.Errorf("%+v", p)
	}
	if p := posOf(src, 1); p != (Pos{0, 0}) { // inside α: back to its start
		t.Errorf("%+v", p)
	}
}

func TestThePreviewPageKeepsItsPolicyAndNamesTheOverlayByNonce(t *testing.T) {
	page := overviewPage(`<div id="go-slides-preview"></div>`, SlideTop{I: -1})
	i := strings.Index(page, `content="default-src`)
	if i < 0 {
		t.Fatal("no policy")
	}
	policy := page[i+len(`content="`) : i+strings.Index(page[i:], `">`)]
	nonce := policy[strings.Index(policy, "'nonce-")+len("'nonce-") : strings.Index(policy, "'; base-uri")]
	if want := csp("'nonce-" + nonce + "'"); policy != want {
		t.Errorf("the policy changed:\n%s\n%s", policy, want)
	}
	for _, bad := range []string{"unsafe-inline'; ", "unsafe-eval", "script-src 'unsafe"} {
		if strings.Contains(policy, bad) {
			t.Errorf("policy has %q", bad)
		}
	}
	if n := strings.Count(page, `<script nonce="`+nonce+`">`); n != 3 || strings.Count(page, "<script") != n {
		t.Errorf("%d nonce'd scripts of %d", n, strings.Count(page, "<script"))
	}
	if !strings.Contains(page, "goSlidesDesign") {
		t.Error("the overlay is not in the page")
	}
	for _, bad := range []string{"eval(", "new Function", "innerHTML=m", "fetch(", "XMLHttpRequest", "importScripts"} {
		if strings.Contains(designScript, bad) {
			t.Errorf("the overlay uses %q", bad)
		}
	}
}
