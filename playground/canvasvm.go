package playground

import (
	"regexp"

	"github.com/go-widgets/mvvm"
)

// CanvasVM is the design mode's part of the view-model: the person selects an
// image on the preview and resizes it with the pointer, and the Markdown
// follows. The text is the only state. While the pointer is down the frame
// draws a ghost and asks nothing of the worker (design_script.go); on release
// the frame reports the gesture, the worker plans its text edit (editor.Plan,
// against the digest of the render the ids were read from), and the change goes
// through the same path as the Format tab's commands (Inserter.apply), so one
// gesture is one text edit and one undo step.
//
// It follows formatvm.go: no widget is referenced, the ribbon binds On and Unit.
type CanvasVM struct {
	vm *ViewModel

	// On is the design mode; Unit the unit sizes are written in (DesignUnits).
	On   *mvvm.Observable[bool]
	Unit *mvvm.Observable[int]

	// design is the map of the last render (nil: none, or design was off), and src
	// the text it was read from; gid is the request of the gesture in flight (0
	// none) and gesture its text.
	design *DesignMap
	src    string
	gid    int
	gesSrc string
	// token is the nonce of the preview document the page last set: the only
	// document whose gestures are taken (Gesture).
	token string
	// key names the images of the design renders (Request.DesignKey): drawn once
	// per view-model, it is not guessable by the deck.
	key string
}

// DesignUnits are the units a size is written in, by the index of Unit. Only
// pixels: the editor refuses a percentage on every image of the map (the
// background images, the only ones it accepts one for, are not in it), so the
// UI offers none.
var DesignUnits = []string{"px"}

func newCanvas(vm *ViewModel) *CanvasVM {
	c := &CanvasVM{vm: vm, On: mvvm.NewObservable(false), Unit: mvvm.NewObservable(0), key: newNonce()}
	c.On.Subscribe(func(bool) {
		c.design = nil
		c.post()
		vm.changed() // the render carries the map, or no longer does
	})
	c.Unit.Subscribe(func(int) { c.post() })
	vm.Doc.Subscribe(func(d string) { c.token = docToken(d) })
	return c
}

// docTokenRE finds the nonce of a preview document's policy: the token the
// document's overlay puts in every gesture (render.go writes it into the page).
var docTokenRE = regexp.MustCompile(`script-src 'nonce-([A-Za-z0-9_-]{16,})'`)

// docToken is the token of the preview document d ("" when it has none, as a
// presentation page has not: no gesture is accepted for it).
func docToken(d string) string {
	if m := docTokenRE.FindStringSubmatch(d); m != nil {
		return m[1]
	}
	return ""
}

// active says whether a render should carry the map: the design mode is on, in
// the overview, of the deck itself (not of a version shown for comparison).
func (c *CanvasVM) active() bool {
	return c.On.Get() && Mode(c.vm.Mode.Get()) == ModeOverview && c.vm.vers.previewing == nil
}

// unit is the unit sizes are written in.
func (c *CanvasVM) unit() string {
	i := c.Unit.Get()
	if i < 0 || i >= len(DesignUnits) {
		return DesignUnits[0]
	}
	return DesignUnits[i]
}

// Map is the map of the images of the last render (nil: none), for a test harness.
func (c *CanvasVM) Map() *DesignMap { return c.design }

// message is what the frame is told now.
func (c *CanvasVM) message() DesignMessage {
	return DesignMessage{On: c.active(), Unit: c.unit(), LockTip: T(KDesignLockTip), Map: c.design}
}

// post tells the frame, when the host can (Designer).
func (c *CanvasVM) post() {
	if d, ok := c.vm.host.(Designer); ok {
		d.PostDesign(c.message())
	}
}

// rendered takes the map of an answer to a render request: the text it was read
// from is the request's.
func (c *CanvasVM) rendered(r Response) {
	c.design, c.src = nil, ""
	if c.active() && r.Design != nil {
		c.design, c.src = r.Design, c.vm.last.Source
	}
	c.post()
}

// Gesture is the frame's report of a resize on release. Anything the frame sent
// is checked (Gesture.valid): a gesture the page cannot be sure of is refused
// as stale, and the frame is told to take its ghost back.
func (c *CanvasVM) Gesture(g Gesture) {
	vm := c.vm
	switch {
	case c.token == "" || g.Token != c.token:
		// not from the document the page rendered (a page the frame navigated to,
		// or an older document): nothing is edited, and nothing is said to it
		c.vm.Status.Set(designRefusal("bad-request"))
	case !g.valid():
		c.refuse("bad-request")
	case !c.active() || c.design == nil || vm.inFlight != 0 || vm.Source.Get() != c.src:
		// the text moved since the preview was drawn (or is being drawn again)
		c.refuse("stale")
	default:
		pg := g.plan(c.design.Digest)
		vm.next++
		c.gid, c.gesSrc = vm.next, c.src
		req := vm.last // the request the render was made of: Plan's digest covers all of it
		req.ID, req.Presenter, req.Design, req.Gesture = c.gid, false, false, &pg
		vm.transport.Send(req)
	}
}

// planned takes the answer to a gesture's request and makes the text change.
func (c *CanvasVM) planned(r Response) {
	if r.ID != c.gid {
		return // the answer to a gesture given up on
	}
	src := c.gesSrc
	c.gid, c.gesSrc = 0, ""
	if r.Error != "" || r.Plan == nil {
		c.vm.Status.Set("⚠ " + T(KDesignWorkerError, r.Error))
		c.post()
		return
	}
	p := *r.Plan
	switch {
	case p.Code != "":
		c.refuse(p.Code)
	case len(p.Edits) == 0:
		c.post() // nothing to change: the frame takes its ghost back
	case c.vm.Source.Get() != src:
		c.refuse("stale")
	default:
		ch, ok := changeOf(src, p.Edits)
		if !ok {
			c.refuse("stale")
			return
		}
		c.vm.notice(T(KStatusDesignResized))
		c.vm.Insert.apply(ch) // one change: one step of Undo
		c.post()
	}
}

// designRefusal says, in the page's language, why a gesture made no edit, by the
// code editor.Plan gives (and "bad-request" for what the page itself refuses).
func designRefusal(code string) string {
	switch code {
	case "stale":
		return T(KDesignStale)
	case "unsafe":
		return T(KDesignUnsafe)
	case "unsupported":
		return T(KDesignUnsupported)
	case "locked":
		return T(KDesignLocked)
	case "bad-size":
		return T(KDesignBadSize)
	case "no-target":
		return T(KDesignNoTarget)
	case "parse":
		return T(KDesignParse)
	default:
		return T(KDesignBadRequest)
	}
}

// refuse says why nothing was resized, and tells the frame to take its ghost back.
func (c *CanvasVM) refuse(code string) {
	c.vm.Status.Set(designRefusal(code))
	c.post()
}
