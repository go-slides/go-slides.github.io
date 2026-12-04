// Copyright (c) the go-slides authors.
// SPDX-License-Identifier: BSD-3-Clause

//go:build js && wasm

// Command playground-wasm is the browser shell of the go-slides playground.
// The same module runs twice:
//
//   - in the page, it is the editor: a go-widgets canvas application (package
//     playground) handed to go-widgets/webcanvas, plus the sandboxed iframe
//     that shows the preview over the canvas;
//   - in a Web Worker (worker.js), it renders: each request is a deck, each
//     answer a preview page, so typing never waits for go-slides.
//
// The page compiles the module once and hands the compiled module to the
// worker, so it is downloaded and compiled one time. The shell holds no
// logic: everything is in the tagless playground package.
package main

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"syscall/js"
	"time"

	playground "github.com/go-slides/go-slides.github.io/playground"
	"github.com/go-slides/go-slides.github.io/playground/store"
	"github.com/go-widgets/toolkit"
	"github.com/go-widgets/webcanvas"
)

const canvasID = "slides-canvas"

// renderTimeout is how long a render may take before the worker is stopped
// and replaced: go-slides cannot be interrupted, the worker can.
const renderTimeout = 5 * time.Second

func main() {
	if js.Global().Get("document").IsUndefined() {
		worker()
		return
	}
	page()
}

// worker answers render requests, one JSON message in, one out: a preview
// (playground.Request), or the deck rendered for an export (docRequest).
func worker() {
	// A video in a deck is read by the video worker (video-worker.wasm), which
	// the page loads when a render first asks: this module links no video
	// reader (it is built with slides_novideo).
	theVideo.register()
	// The formulas' font is fetched the first time a render has one (see
	// lazyfetch.go): this module links none (it is built with slides_nomathfont).
	setupMathFont()
	// and the emoji graphics, one file, the same way
	setupEmoji()
	// A render may wait for the video worker, so it cannot run inside the
	// message handler (a handler that blocks stops the event loop, and with it
	// the answer it waits for): the handler queues, one goroutine renders, in
	// order.
	jobs := make(chan []byte, 64)
	go func() {
		for data := range jobs {
			serveMessage(data)
		}
	}()
	js.Global().Set("onmessage", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		d := args[0].Get("data")
		if d.Type() == js.TypeObject && d.Get("videoPort").Type() != js.TypeUndefined {
			theVideo.setPort(d.Get("videoPort"), d.Get("error").String())
			return nil
		}
		if d.Type() != js.TypeString {
			return nil
		}
		jobs <- []byte(d.String())
		return nil
	}))
	js.Global().Call("postMessage", `{"ready":true}`)
	select {}
}

// serveMessage answers one render request.
func serveMessage(data []byte) {
	// an export's render request starts so (docRequest's first field):
	// a preview's is not parsed twice, keystroke after keystroke
	if bytes.HasPrefix(data, []byte(`{"exportDoc":true`)) {
		var dr docRequest
		if json.Unmarshal(data, &dr) == nil {
			js.Global().Call("postMessage", serveDoc(dr))
		}
		return
	}
	var req playground.Request
	if json.Unmarshal(data, &req) != nil {
		return
	}
	b, _ := json.Marshal(playground.Serve(req))
	js.Global().Call("postMessage", string(b))
}

// transport talks to the render worker, replacing it when it hangs.
type transport struct {
	vm     *playground.ViewModel
	w      js.Value
	ready  bool
	queued *playground.Request
	// sentVideos are the video versions the current worker holds
	sentVideos map[string]playground.VideoVersion
	// lastVideos are the videos of the request in flight (their bytes may have
	// been left out: only their names count)
	lastVideos map[string]playground.Video
	timer      js.Value
	sent       time.Time
	lastRTT    time.Duration
	onMsg      js.Func
	// onTimeout is created once: setTimeout is armed for every request.
	onTimeout js.Func
}

func (t *transport) spawn() {
	t.ready = false
	t.sentVideos = nil
	t.w = js.Global().Get("Worker").New(js.Global().Get("goSlidesWorkerURL"))
	t.w.Call("addEventListener", "message", t.onMsg)
	// The page compiled the module; the worker instantiates the same one.
	t.w.Call("postMessage", map[string]any{"module": js.Global().Get("goSlidesModule")})
}

func (t *transport) Send(r playground.Request) {
	t.queued = &r
	t.flush()
}

// encode is the request as the worker takes it. A video version this worker
// was already sent goes without its bytes (the worker keeps them): a
// keystroke does not carry 64 MiB. The worker is new after spawn, which
// forgets what was sent.
func (t *transport) encode(r playground.Request) []byte {
	r, t.sentVideos = playground.WithoutHeldVideos(r, t.sentVideos)
	b, _ := json.Marshal(r)
	return b
}

func (t *transport) flush() {
	if !t.ready || t.queued == nil {
		return
	}
	t.w.Call("postMessage", string(t.encode(*t.queued)))
	t.lastVideos = t.queued.Videos
	t.queued = nil
	t.sent = time.Now()
	to := renderTimeout
	if len(t.lastVideos) > 0 {
		to = videoRenderTimeout // the poster's decoding is in it
	}
	t.timer = js.Global().Call("setTimeout", t.onTimeout, to.Milliseconds())
}

// timeout stops a worker whose render took too long and starts another.
func (t *transport) timeout() {
	t.w.Call("terminate")
	t.spawn()
	t.vm.GiveUp("rendering took more than 5 s, so it was stopped: is a template looping?")
}

func (t *transport) message(data js.Value) {
	if data.Type() != js.TypeString {
		return
	}
	s := data.String()
	if s == `{"ready":true}` {
		t.ready = true
		t.flush()
		return
	}
	// a file the worker fetched on demand (the math font) has arrived, and the
	// render that asked for it wrote its formulas as source: once more. The
	// answer to this render does not ask for it again, so this cannot loop.
	if strings.HasPrefix(s, msgAssetReady) {
		t.vm.Rerender()
		return
	}
	// the render worker needs the video worker: the wait for its download is
	// not the render's, so the timer is paused and set again once linked
	w := t.w
	if theHub.handle(s, w, func(error) {
		if t.w.Equal(w) && t.timer.Truthy() {
			t.timer = js.Global().Call("setTimeout", t.onTimeout, videoRenderTimeout.Milliseconds())
		}
	}) {
		if s == msgNeedVideo && t.timer.Truthy() {
			js.Global().Call("clearTimeout", t.timer)
		}
		return
	}
	var r playground.Response
	if json.Unmarshal([]byte(s), &r) != nil {
		return
	}
	js.Global().Call("clearTimeout", t.timer)
	t.lastRTT = time.Since(t.sent)
	t.vm.Receive(r)
}

// host is what the page does for the view-model: the presenter window,
// the page's projects (IndexedDB) and the channel to its other tabs.
type host struct {
	hold bool // served by a slides-gitd front, or not known not to be (HoldStorage)
	p    *presenter
	st   *store.Store
	bc   js.Value
	ex   *exporter
}

// Export implements playground.Exporter: the export engine, loaded on the
// first export.
func (h host) Export(format, source string) { h.ex.Export(format, source) }

func (h host) OpenPresenter() { h.p.open() }

// previewFrame is the preview iframe, which PatchPreview posts to.
var previewFrame js.Value

// PatchPreview posts the slides that changed into the preview frame,
// whose own script puts them in place (see playground's overviewScript).
// The frame's origin is opaque, hence "*"; the content is slide markup,
// which the frame already shows.
func (host) PatchPreview(p playground.PreviewPatch) {
	if !previewFrame.Truthy() {
		return
	}
	changed := make([]any, len(p.Changed))
	for i, c := range p.Changed {
		changed[i] = map[string]any{"i": c.I, "html": c.HTML}
	}
	msg := map[string]any{"goSlidesPatch": map[string]any{"count": p.Count, "changed": changed}}
	previewFrame.Get("contentWindow").Call("postMessage", msg, "*")
	// The thumbnail frame holds the same slides and takes the same patch. One
	// that has not loaded would lose it: it is reloaded when it has (see page).
	if railFrame.Truthy() {
		if railLoaded {
			railFrame.Get("contentWindow").Call("postMessage", msg, "*")
		} else {
			railStale = true
		}
	}
}

// railFrame is the thumbnail frame (rail.go in package playground): the slides
// at card size, over the strip, transparent. railLoaded is whether it holds its
// document; railStale whether a patch came before it did.
//
// railMsg is the last message that placed the cards (a {goSlidesRail: …}): a
// document that loads after the canvas last drew — nothing repaints an idle
// page — is sent it as it loads, or its slides would sit where the stylesheet
// defaults put them, not on the cards.
var (
	railFrame             js.Value
	railLoaded, railStale bool
	railMsg               map[string]any
)

func (host) SetFragment(f string) {
	js.Global().Get("history").Call("replaceState", js.Null(), "", "#"+f)
}

func (host) Download(name, mime, data string) {
	blob := js.Global().Get("Blob").New([]any{data}, map[string]any{"type": mime})
	url := js.Global().Get("URL").Call("createObjectURL", blob)
	a := js.Global().Get("document").Call("createElement", "a")
	a.Set("href", url)
	a.Set("download", name)
	a.Call("click")
	js.Global().Get("URL").Call("revokeObjectURL", url)
}

func (host) Open(url string) {
	// noopener: the new window gets no reference to this page, and this page none
	// to it (the server's credential page, gitdvm.go, relies on it)
	js.Global().Call("open", url, "_blank", "noopener,noreferrer")
}

func (host) Clipboard(text string) {
	if c := js.Global().Get("navigator").Get("clipboard"); c.Truthy() {
		c.Call("writeText", text)
	}
}

// app is the scene, plus the preview iframe kept over its preview pane.
type app struct {
	*playground.Scene
	frame js.Value
	dpr   float64
	last  toolkit.Rect
	// placed is whether last has been set: a page that starts with the preview
	// closed must hide the frame too
	placed bool
	clip   string
	// rail is the thumbnail frame; railLast and railCards what was last told to
	// it, railClip its clip-path.
	rail      js.Value
	railLast  toolkit.Rect
	railCards string
	railClip  string
	// canvas shows the resize cursor over a divider (cursor is what it shows).
	canvas js.Value
	cursor string
}

// Click is a press: on a divider it also puts the iframes out of the pointer's
// way, because a frame under a dragged pointer takes the mouse events (and the
// release) away from the canvas, and the drag would stop at the preview's edge.
// Modifiers is webcanvas telling which modifier keys the event it is about to
// deliver had: the scene needs Shift for Shift+Tab and Shift+F6.
func (a *app) Modifiers(m webcanvas.Modifiers) { a.Scene.SetShift(m.Shift) }

func (a *app) Click(x, y int) bool {
	ok := a.Scene.Click(x, y)
	if a.Scene.Cursor(x, y) != "" {
		a.shield(true)
	}
	return ok
}

// Release ends a press and gives the iframes their pointer back.
func (a *app) Release(x, y int) bool {
	a.shield(false)
	return a.Scene.Release(x, y)
}

// shield makes the preview frame deaf to the pointer while a divider is dragged
// (the thumbnail frame always is).
func (a *app) shield(on bool) {
	v := ""
	if on {
		v = "none"
	}
	if a.frame.Truthy() {
		a.frame.Get("style").Set("pointerEvents", v)
	}
	if g := theGitFrame; g != nil && g.el.Truthy() {
		g.el.Get("style").Set("pointerEvents", v)
	}
}

// Move is the pointer moving: the scene hovers or drags, and the canvas wears the
// resize cursor over a divider (and for as long as one is held).
func (a *app) Move(x, y int) bool {
	ok := a.Scene.Move(x, y)
	if c := a.Scene.Cursor(x, y); c != a.cursor && a.canvas.Truthy() {
		a.cursor = c
		a.canvas.Get("style").Set("cursor", c) // "" gives the page's own back
	}
	return ok
}

// placeRail puts the thumbnail frame over the strip and tells it where the
// first card is, in CSS pixels, so the slides sit exactly on the cards the
// canvas draws; it is hidden while the thumbnails are off. Only what changed is
// written: a scroll of the strip is one message.
func (a *app) placeRail() {
	r, ok := a.ThumbsRect()
	st := a.rail.Get("style")
	if !ok {
		if a.railLast != (toolkit.Rect{}) {
			a.railLast = toolkit.Rect{}
			st.Set("display", "none")
		}
		return
	}
	px := func(v int) string { return strconv.FormatFloat(float64(v)/a.dpr, 'f', 2, 64) + "px" }
	if r != a.railLast {
		a.railLast = r
		st.Set("display", "block")
		st.Set("left", px(r.X))
		st.Set("top", px(r.Y))
		st.Set("width", px(r.W))
		st.Set("height", px(r.H))
	}
	// An open drop-down list lies over the canvas, and so over this frame: the
	// frame makes way for it, as the preview does.
	clip := "none"
	if pop, open := a.OpenPopover(); open {
		clip = playground.PreviewClip(r, pop, a.dpr)
	}
	if clip != a.railClip {
		a.railClip = clip
		st.Set("clipPath", clip)
	}
	c, gap := a.ThumbsCards()
	cards := strings.Join([]string{px(c.X), px(c.Y), px(c.W), px(c.H), px(gap)}, " ")
	if cards == a.railCards {
		return
	}
	a.railCards = cards
	f := func(v int) float64 { return float64(v) / a.dpr }
	railMsg = map[string]any{"goSlidesRail": map[string]any{
		"x": f(c.X), "y": f(c.Y), "w": f(c.W), "h": f(c.H), "gap": f(gap),
	}}
	if railLoaded {
		a.rail.Get("contentWindow").Call("postMessage", railMsg, "*")
	}
}

func (a *app) Draw(buf []byte) {
	a.Scene.Draw(buf)
	a.placeRail()
	if theGitFrame != nil {
		theGitFrame.place(a)
	}
	r := a.PreviewRect()
	// An open drop-down list is drawn on the canvas, under the iframe: the
	// iframe makes way for it.
	clip := "none"
	if pop, ok := a.OpenPopover(); ok {
		clip = playground.PreviewClip(r, pop, a.dpr)
	}
	if clip != a.clip {
		a.clip = clip
		a.frame.Get("style").Set("clipPath", clip)
	}
	if a.placed && r == a.last {
		return
	}
	a.placed, a.last = true, r
	st := a.frame.Get("style")
	// a preview pane that is closed (or squeezed to nothing) has no frame: its
	// border alone would still draw 2 px
	if r.W <= 0 || r.H <= 0 {
		st.Set("display", "none")
		return
	}
	st.Set("display", "")
	px := func(v int) string { return strconv.FormatFloat(float64(v)/a.dpr, 'f', 2, 64) + "px" }
	st.Set("left", px(r.X))
	st.Set("top", px(r.Y))
	st.Set("width", px(r.W))
	st.Set("height", px(r.H))
}

func page() {
	dpr := 1.0
	if r := js.Global().Get("devicePixelRatio"); r.Type() == js.TypeNumber && r.Float() > 0 {
		dpr = r.Float()
	}
	// The page's language (goSlidesLang, from its URL: /fr/playground/) and,
	// for Chinese, Japanese and Korean, the font it fetched for it
	// (goSlidesCJK, the TTF's bytes): both before anything is built.
	if l := js.Global().Get("goSlidesLang"); l.Type() == js.TypeString {
		playground.SetLocale(l.String())
	}
	if f := js.Global().Get("goSlidesCJK"); f.Truthy() {
		b := make([]byte, f.Get("length").Int())
		js.CopyBytesToGo(b, f)
		playground.SetCJKFont(b)
	}
	playground.SetupText(dpr)

	t := &transport{}
	t.onMsg = js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) > 0 {
			t.message(args[0].Get("data"))
		}
		return nil
	})
	t.onTimeout = js.FuncOf(func(js.Value, []js.Value) any { t.timeout(); return nil })
	fragment := js.Global().Get("location").Get("hash").String()
	pres := &presenter{}
	// the stored draft is read before the view-model starts (this blocks,
	// which the main goroutine may)
	theGitFrame = newGitFrame() // before the view-model: the Git pane asks whether it has a frame
	hst := host{p: pres, st: openStore(), bc: newChannel(), ex: newExporter(), hold: probeFront()}
	vm := playground.NewViewModel(t, hst, fragment)
	pres.vm = vm
	hst.ex.vm = vm
	keepDrafts(vm, hst.bc)
	t.vm = vm
	theHub.status = func(s string) { vm.Status.Set(s) }
	t.spawn()

	doc := js.Global().Get("document")
	canvas := doc.Call("getElementById", canvasID)
	w, h := 1200, 800
	if canvas.Truthy() {
		w, h = canvas.Get("clientWidth").Int(), canvas.Get("clientHeight").Int()
	}
	scene := playground.NewScene(vm, hst, max(int(float64(w)*dpr), 1), max(int(float64(h)*dpr), 1))
	files.vm, files.scene = vm, scene
	keepFiles(vm)
	// devicePx is a mouse event's place on the canvas, in device pixels.
	devicePx := func(e js.Value) (int, int) {
		r := canvas.Call("getBoundingClientRect")
		return int((e.Get("clientX").Float() - r.Get("left").Float()) * dpr),
			int((e.Get("clientY").Float() - r.Get("top").Float()) * dpr)
	}

	// The preview: an iframe with an opaque origin (sandbox without
	// allow-same-origin), so the deck's page can reach neither this page nor
	// its storage, and with its own CSP (see playground.Serve).
	frame := doc.Call("createElement", "iframe")
	frame.Set("id", "slides-preview")
	frame.Call("setAttribute", "sandbox", "allow-scripts")
	frame.Call("setAttribute", "referrerpolicy", "no-referrer")
	frame.Call("setAttribute", "allow", "fullscreen")
	frame.Call("setAttribute", "title", playground.T(playground.KFrameTitlePreview))
	frame.Get("style").Set("cssText", "position:absolute;border:1px solid var(--line);border-radius:8px;background:#fff")
	doc.Call("querySelector", ".stage").Call("appendChild", frame)
	previewFrame = frame

	// The thumbnails: the same slides at card size, in a frame of their own
	// laid over the strip the canvas draws (see playground/rail.go). Sandboxed
	// like the preview, transparent so the strip's numbers and selection show
	// around the cards, and deaf to the pointer, which the strip handles.
	rail := doc.Call("createElement", "iframe")
	rail.Set("id", "slides-rail")
	rail.Call("setAttribute", "sandbox", "allow-scripts")
	rail.Call("setAttribute", "referrerpolicy", "no-referrer")
	rail.Call("setAttribute", "title", playground.T(playground.KFrameTitleRail))
	rail.Call("setAttribute", "aria-hidden", "true")
	rail.Call("setAttribute", "tabindex", "-1")
	rail.Get("style").Set("cssText", "position:absolute;display:none;border:0;background:transparent;pointer-events:none;color-scheme:normal")
	doc.Call("querySelector", ".stage").Call("appendChild", rail)
	railFrame = rail
	rail.Call("addEventListener", "load", js.FuncOf(func(js.Value, []js.Value) any {
		railLoaded = true
		if railMsg != nil {
			rail.Get("contentWindow").Call("postMessage", railMsg, "*")
		}
		files.postMedia(rail.Get("contentWindow"))
		if railStale { // a patch came while it loaded: start it again from the current slides
			railStale = false
			railLoaded = false
			if d := vm.RailPage(); d != "" {
				rail.Set("srcdoc", d)
			}
		}
		return nil
	}))
	vm.RailDoc.Subscribe(func(d string) {
		railLoaded, railStale = false, false
		rail.Set("srcdoc", d)
	})
	if d := vm.RailPage(); d != "" {
		rail.Set("srcdoc", d)
	}
	var loaded, patched, mediaShown int
	var docSet time.Time
	var lastLoad time.Duration
	frame.Call("addEventListener", "load", js.FuncOf(func(js.Value, []js.Value) any {
		// A load that is not of a srcdoc this page set is the frame gone elsewhere
		// (a link the deck carried, were one followed): that document is told
		// nothing and its gestures are refused (the token, Canvas.Gesture).
		if !markPreview(srcdocPending) {
			return nil
		}
		srcdocPending = false
		loaded++
		lastLoad = time.Since(docSet)
		// A document that starts where the overview was needs no scroll to
		// the caret: that would undo the place it kept.
		if vm.PreviewPlace().I < 0 {
			frame.Get("contentWindow").Call("postMessage", map[string]any{"line": vm.CaretLine.Get()}, "*")
		}
		vm.PreviewLoaded()
		pres.restore(frame)
		files.postMedia(frame.Get("contentWindow")) // a new document has no media yet
		return nil
	}))
	vm.MediaVersion.Subscribe(func(int) {
		if previewOurs {
			files.postMedia(frame.Get("contentWindow"))
		}
		files.postMedia(rail.Get("contentWindow"))
		if pres.isOpen() {
			files.postMedia(pres.win)
		}
	})
	pres.audience = frame
	vm.PresenterDoc.Subscribe(pres.setDoc)
	vm.Doc.Subscribe(func(d string) {
		docSet = time.Now()
		srcdocPending, previewOurs = true, false
		frame.Set("srcdoc", d)
	})
	if d := vm.Doc.Get(); d != "" {
		srcdocPending, previewOurs = true, false
		frame.Set("srcdoc", d)
	}
	vm.CaretLine.Subscribe(func(l int) {
		if !previewOurs {
			return
		}
		frame.Get("contentWindow").Call("postMessage", map[string]any{"line": l}, "*")
	})
	// A click on a slide in the overview moves the editor to its line. Only
	// the preview iframe is listened to, and only for a number.
	js.Global().Call("addEventListener", "message", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) == 0 || !args[0].Get("source").Equal(frame.Get("contentWindow")) {
			return nil
		}
		data := args[0].Get("data")
		if !data.Truthy() || data.Type() != js.TypeObject {
			return nil
		}
		if l := data.Get("goSlidesLine"); l.Type() == js.TypeNumber {
			scene.GoToLine(l.Int())
		}
		if top := data.Get("goSlidesTop"); top.Type() == js.TypeObject &&
			top.Get("i").Type() == js.TypeNumber && top.Get("f").Type() == js.TypeNumber {
			vm.PreviewScrolled(playground.SlideTop{I: top.Get("i").Int(), F: top.Get("f").Float()})
		}
		if g := data.Get("goSlidesGesture"); g.Type() == js.TypeObject {
			vm.Canvas.Gesture(gestureOf(g))
		}
		if data.Get("goSlidesPatched").Type() == js.TypeNumber {
			patched++ // only counted, for the browser test's timings
		}
		if n := data.Get("goSlidesMediaShown"); n.Type() == js.TypeNumber {
			mediaShown = n.Int() // for the browser test
		}
		pres.fromAudience(data)
		return nil
	}))

	// The clipboard: the canvas leaves ⌘C/⌘V to the browser, whose events
	// carry the text.
	js.Global().Call("addEventListener", "paste", js.FuncOf(func(_ js.Value, args []js.Value) any {
		e := args[0]
		cd := e.Get("clipboardData")
		if cd.Truthy() && files.dropped(cd.Get("files"), 0, 0, false) {
			e.Call("preventDefault")
			return nil
		}
		if cd.Truthy() && scene.Paste(cd.Call("getData", "text/plain").String()) {
			e.Call("preventDefault")
		}
		return nil
	}))
	// Files dropped on the page go into the project: on the file panel, in
	// the folder under the pointer (outlined while they are dragged); on the
	// editor, media into media/ and their Markdown at the caret. The browser
	// never navigates to a dropped file.
	js.Global().Call("addEventListener", "dragover", js.FuncOf(func(_ js.Value, args []js.Value) any {
		args[0].Call("preventDefault")
		x, y := devicePx(args[0])
		scene.FileDragOver(x, y, true)
		return nil
	}))
	js.Global().Call("addEventListener", "dragleave", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if !args[0].Get("relatedTarget").Truthy() { // left the page
			scene.FileDragOver(0, 0, false)
		}
		return nil
	}))
	js.Global().Call("addEventListener", "drop", js.FuncOf(func(_ js.Value, args []js.Value) any {
		e := args[0]
		e.Call("preventDefault")
		x, y := devicePx(e)
		scene.FileDragOver(0, 0, false)
		if dt := e.Get("dataTransfer"); dt.Truthy() {
			files.dropped(dt.Get("files"), x, y, true)
		}
		return nil
	}))
	js.Global().Call("addEventListener", "copy", js.FuncOf(func(_ js.Value, args []js.Value) any {
		e := args[0]
		if s := scene.Copy(); s != "" && e.Get("clipboardData").Truthy() {
			e.Get("clipboardData").Call("setData", "text/plain", s)
			e.Call("preventDefault")
		}
		return nil
	}))

	js.Global().Set("goSlidesSetPalette", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) == 1 {
			p := playground.LightPalette
			for key, dst := range map[string]*toolkit.RGBA{
				"bg": &p.Background, "surface": &p.Surface, "ink": &p.Ink,
				"line": &p.Line, "border": &p.Border, "accent": &p.Accent,
			} {
				if c, ok := playground.ParseColor(args[0].Get(key).String()); ok {
					*dst = c
				}
			}
			scene.SetPalette(p)
		}
		return nil
	}))

	// goSlidesDebug() is what a test harness asserts on, in CSS pixels.
	// Its positions are the page's, so a harness clicks them as they are.
	origin := func() (float64, float64) {
		r := canvas.Call("getBoundingClientRect")
		return r.Get("left").Float(), r.Get("top").Float()
	}
	js.Global().Set("goSlidesDebug", js.FuncOf(func(js.Value, []js.Value) any {
		ox, oy := origin()
		rects := map[string]any{}
		for name, r := range scene.Rects() {
			rects[name] = []any{ox + float64(r.X)/dpr, oy + float64(r.Y)/dpr, float64(r.W) / dpr, float64(r.H) / dpr}
		}
		line, col := scene.EditorCursor()
		probs := []any{}
		for _, s := range scene.ProblemHighlights() {
			probs = append(probs, []any{s.StartLine, s.StartCol, s.EndCol})
		}
		firstCard, cards := scene.VisibleThumbCards()
		cardRects := []any{}
		for _, c := range cards {
			cardRects = append(cardRects, []any{ox + float64(c.X)/dpr, oy + float64(c.Y)/dpr, float64(c.W) / dpr, float64(c.H) / dpr})
		}
		return map[string]any{
			"thumbCards": map[string]any{"first": firstCard, "rects": cardRects},
			"rects":      rects, "source": vm.Source.Get(), "status": vm.Status.Get(),
			"problems": vm.Problems.Get(), "highlights": probs, "help": vm.Help.Get(),
			"caret": []any{line, col}, "busy": vm.Busy(), "docLength": len(vm.Doc.Get()),
			"docHasCSP": strings.Contains(vm.Doc.Get(), "Content-Security-Policy"), "pickerRequests": pickerRequests,
			"loads": loaded + patched, "fullLoads": loaded, "patches": patched, "lastRoundTripMs": t.lastRTT.Milliseconds(), "lastLoadMs": lastLoad.Milliseconds(),
			"mode": vm.Mode.Get(), "presenterOpen": vm.PresenterOpen.Get(),
			"theme": vm.Themes[vm.Theme.Get()], "themes": strings.Join(vm.Themes, ","),
			"top": vm.PreviewPlace().I, "draftItems": strings.Join(vm.DraftItems(), "|"), "media": mediaList(vm), "format": formatState(vm),
			"open": vm.Open.Get(), "fileText": vm.FileText.Get(), "usage": vm.Usage.Get(),
			"files": filePaths(vm), "mediaShown": mediaShown, "mediaVersion": vm.MediaVersion.Get(),
			"presenterDocLength": len(vm.PresenterDoc.Get()), "relayed": pres.relayed,
			"themeEditor": themeState(vm, scene),
			"design":      designState(vm),
			"git":         map[string]any{"mode": vm.GitMode.Get(), "user": vm.GitUser.Get(), "repos": vm.GitRepos.Get(), "repo": vm.GitRepo.Get(), "note": vm.GitNote.Get(), "link": vm.GitLink.Get(), "connected": vm.GitConnected.Get(), "credForge": vm.GitCredForge.Get()},
		}
	}))
	// goSlidesCaretPixel(line, col) is the CSS pixel of an editor position.
	js.Global().Set("goSlidesCaretPixel", js.FuncOf(func(_ js.Value, a []js.Value) any {
		x, y := scene.CaretPixel(a[0].Int(), a[1].Int())
		ox, oy := origin()
		return []any{ox + float64(x)/dpr, oy + float64(y)/dpr}
	}))
	// goSlidesOpenFile(path) opens a project file in the editor, as a click
	// on it in the file panel does.
	js.Global().Set("goSlidesOpenFile", js.FuncOf(func(_ js.Value, a []js.Value) any {
		if len(a) == 1 && a[0].Type() == js.TypeString {
			vm.OpenFile(a[0].String())
		}
		return nil
	}))
	// goSlidesSetSource(text) replaces the deck, as picking an example does,
	// so a harness can time a large one.
	js.Global().Set("goSlidesSetSource", js.FuncOf(func(_ js.Value, a []js.Value) any {
		if len(a) == 1 && a[0].Type() == js.TypeString {
			vm.Source.Set(a[0].String())
		}
		return nil
	}))
	// goSlidesSetDesign(on, unit) switches the design mode, as its ribbon toggle
	// and unit drop-down do, so a harness need not find them on the canvas.
	js.Global().Set("goSlidesSetDesign", js.FuncOf(func(_ js.Value, a []js.Value) any {
		if len(a) >= 2 && a[1].Type() == js.TypeNumber {
			vm.Canvas.Unit.Set(a[1].Int())
		}
		if len(a) >= 1 && a[0].Type() == js.TypeBoolean {
			vm.Canvas.On.Set(a[0].Bool())
		}
		return nil
	}))
	js.Global().Set("goSlidesReady", true)
	a := &app{Scene: scene, frame: frame, rail: rail, dpr: dpr, canvas: canvas}
	// a release outside the canvas (the pointer left the window) still ends the drag
	js.Global().Call("addEventListener", "mouseup", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) > 0 && args[0].Get("target").Equal(canvas) {
			return nil // the canvas's own listener has it
		}
		a.Release(0, 0)
		return nil
	}))
	// The Format tab's shortcuts: Ctrl (or Cmd) with B, I, U, E, K, Shift+X,
	// Ctrl+Alt+1..3, Ctrl+Shift+7, 8 and . while the editor has the keyboard. They
	// are taken here, in the capture phase and by physical key, because the canvas
	// host hands over the key but not the modifiers; every other Ctrl key stays
	// the browser's (copy, paste, find, reload...).
	js.Global().Call("addEventListener", "keydown", js.FuncOf(func(_ js.Value, args []js.Value) any {
		e := args[0]
		if !e.Get("ctrlKey").Bool() && !e.Get("metaKey").Bool() {
			return nil
		}
		if scene.Shortcut(e.Get("code").String(), e.Get("shiftKey").Bool(), e.Get("altKey").Bool()) {
			e.Call("preventDefault")
			e.Call("stopImmediatePropagation")
		}
		return nil
	}), true)
	webcanvas.Run(canvasID, a)
}
