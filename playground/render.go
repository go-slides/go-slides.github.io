package playground

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-slides/go-slides.github.io/playground/mediafiles"
	"github.com/go-slides/slides"
	"github.com/go-slides/slides/deck"
	"github.com/go-slides/slides/editor"
	"github.com/go-slides/slides/project"
	"github.com/go-slides/slides/vfs"
	"github.com/go-slides/slides/viewer"
)

// MaxSource bounds the deck the playground renders: a slide deck typed in a
// browser is a few kilobytes (media dropped into it go into the project's
// media/, not its text), and the bound keeps a pasted ten megabytes from
// holding the worker.
const MaxSource = 1 << 20

// Request asks the worker for a preview.
type Request struct {
	ID     int    `json:"id"`
	Source string `json:"source"`
	Mode   Mode   `json:"mode"`
	// Presenter asks for the presenter view's page too: the presenter
	// window is open.
	Presenter bool `json:"presenter,omitempty"`
	// Files are the project's text files beside the deck (slides.yaml,
	// themes, kinds, data), by path; Dirs its folders. Media are not sent:
	// the renderer leaves their paths as they are (see media.go).
	Files map[string]string `json:"files,omitempty"`
	Dirs  []string          `json:"dirs,omitempty"`
	// Videos are the project's video files (.mp4, .m4v, .webm), by path in
	// the project (media/clip.mp4): go-slides reads their bytes when it builds
	// (the poster frame is decoded from them), so they are in the build's
	// files, unlike the other media. They are large: see Video.
	Videos map[string]Video `json:"videos,omitempty"`
	// Design asks for the DesignMap of the render (the design mode is on).
	Design bool `json:"design,omitempty"`
	// DesignKey is the view-model's unguessable name for the images of a design
	// render: the worker writes it in the data-gs attribute it gives each
	// editable image (tagImages).
	DesignKey string `json:"designKey,omitempty"`
	// Gesture, when set, asks for the text edit of a gesture made on the preview
	// instead of a render: the request is the one the render was made of, and the
	// answer is Response.Plan (see design.go).
	Gesture *editor.Gesture `json:"gesture,omitempty"`
}

// Video is a video file of a Request. The worker keeps the bytes of the
// versions it was sent, and the page leaves Data out of a request for a
// version the worker already holds (a keystroke must not carry 64 MiB):
// (Stamp, Size) names a version. A Stamp below zero is a version that is
// never kept (a snapshot in the preview), so its Data is always sent.
type Video struct {
	Stamp int64  `json:"stamp"`
	Size  int    `json:"size"`
	Data  []byte `json:"data,omitempty"`
}

// VideoVersion names a version of a video file: what a worker holds.
type VideoVersion struct {
	Stamp int64
	Size  int
}

// WithoutHeldVideos is r as it is posted to a worker that holds the video
// versions held: the bytes of those are left out. It returns that request and
// what the worker holds after it (the versions r names; a version with a
// negative Stamp is never held).
func WithoutHeldVideos(r Request, held map[string]VideoVersion) (Request, map[string]VideoVersion) {
	if len(r.Videos) == 0 {
		return r, nil
	}
	now := make(map[string]VideoVersion, len(r.Videos))
	out := make(map[string]Video, len(r.Videos))
	for k, v := range r.Videos {
		if v.Stamp >= 0 {
			ver := VideoVersion{v.Stamp, v.Size}
			if h, ok := held[k]; ok && h == ver {
				v.Data = nil
			}
			now[k] = ver
		}
		out[k] = v
	}
	r.Videos = out
	return r, now
}

// ErrVideoNotHeld is what a worker answers when a request names a video
// version it was never sent.
var ErrVideoNotHeld = errors.New("the renderer does not hold a video the project names")

// videoKept is the videos a worker holds, the versions it was last sent.
var videoKept = struct {
	sync.Mutex
	m map[string]Video
}{m: map[string]Video{}}

// resolveVideos checks the videos of a request, keeps the ones it carries and
// gives them (the held ones for the others) by their path beside the deck,
// as the files the build reads. Videos the request no longer names are
// dropped.
func resolveVideos(in map[string]Video) (map[string]string, error) {
	videoKept.Lock()
	defer videoKept.Unlock()
	out := map[string]string{}
	next := map[string]Video{}
	check := map[string][]byte{}
	for k, v := range in {
		have, held := videoKept.m[k]
		switch {
		case v.Data != nil || v.Size == 0:
			check[k] = v.Data
			out[path.Join(projectRoot, k)] = string(v.Data)
		case held && v.Stamp >= 0 && have.Stamp == v.Stamp && have.Size == v.Size && have.Data != nil:
			check[k] = have.Data
			out[path.Join(projectRoot, k)] = string(have.Data)
		default:
			return nil, ErrVideoNotHeld
		}
		if v.Stamp >= 0 {
			next[k] = Video{Stamp: v.Stamp, Size: len(check[k]), Data: check[k]}
		}
	}
	if err := mediafiles.CheckVideos(check); err != nil {
		return nil, err
	}
	videoKept.m = next
	return out, nil
}

// Response is the worker's answer.
type Response struct {
	ID int `json:"id"`
	// Doc is the slideshow's page. An overview comes as Head and Parts
	// instead (editor.Result's), which the page assembles into a document
	// (overviewPage) or a patch of the slides that changed. Parts is nil
	// for no overview, and empty for an overview with no slide.
	Doc   string   `json:"doc,omitempty"`
	Head  string   `json:"head,omitempty"`
	Parts []string `json:"parts"`
	// PresenterDoc is the presenter view's page, when the request asked.
	PresenterDoc string              `json:"presenterDoc,omitempty"`
	Slides       int                 `json:"slides"`
	Diagnostics  []editor.Diagnostic `json:"diagnostics,omitempty"`
	Millis       int64               `json:"millis"`
	Error        string              `json:"error,omitempty"`
	// Design is the map of the render's images, when the request asked (design
	// mode); Plan is the answer to a request that carried a Gesture.
	Design *DesignMap         `json:"design,omitempty"`
	Plan   *editor.PlanResult `json:"plan,omitempty"`
}

// Page is the preview's document: the slideshow's, or the overview
// assembled from its parts ("" for neither: a render that failed).
func (r Response) Page() string { return r.PageAt(SlideTop{I: -1}) }

// PageAt is Page, an overview starting scrolled to top.
func (r Response) PageAt(top SlideTop) string {
	if r.Parts == nil || r.Doc != "" { // a slideshow carries its slides for the thumbnails only
		return r.Doc
	}
	return overviewPage(r.Head+strings.Join(r.Parts, "")+"</div>", top)
}

// Serve renders a request; the worker runs it. The document it returns is
// the preview iframe's: a complete page with its own Content Security
// Policy, shown sandboxed (no same origin) by the host page.
func Serve(req Request) Response {
	start := time.Now()
	res := Response{ID: req.ID}
	if len(req.Source) > MaxSource {
		res.Error = fmt.Sprintf("the deck is %d KiB; the playground renders decks up to %d KiB — use the slides command for larger ones", len(req.Source)>>10, MaxSource>>10)
		return res
	}
	files, dirs, err := projectInput(req.Files, req.Dirs)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	videos, err := resolveVideos(req.Videos)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	if len(videos) > 0 {
		// the build reads a video's bytes: they are files of the build, beside
		// the text ones (the text bound is checked without them)
		files = maps.Clone(files)
		if files == nil {
			files = map[string]string{}
		}
		maps.Copy(files, videos)
	}
	if req.Gesture != nil {
		// the same request the render was made of: the digest binds the ids to it
		p := editor.Plan(editor.Request{Path: DeckPath, Source: req.Source, Files: files, Dirs: dirs}, *req.Gesture)
		res.Plan = &p
		res.Millis = time.Since(start).Milliseconds()
		return res
	}
	r := editor.Render(editor.Request{Path: DeckPath, Source: req.Source, Files: files, Dirs: dirs})
	res.Diagnostics, res.Slides = r.Diagnostics, r.Slides
	if req.Design && r.HTML != "" {
		res.Design = buildDesign(req.Source, r, req.DesignKey)
	}
	switch {
	case r.HTML == "":
		// An error: the previous preview stays, the problems say why.
	case req.Mode == ModeSlideshow:
		// Both pages sync through the playground page, which relays
		// between the preview and the presenter window: a sandboxed page
		// has no localStorage (see viewer.SyncParent).
		page, err := presentation(req.Source, files, viewer.Bespoke{OSC: true, Transition: true, Presenter: true, Sync: viewer.SyncParent})
		if err != nil {
			res.Error = err.Error()
			break
		}
		res.Doc = sandboxPage(page)
		// The thumbnail column shows the slides in this mode too: it comes back
		// from a reload in the slideshow with nothing else to draw it from.
		res.Head, res.Parts = r.Head, r.SlideHTML
		if res.Parts == nil {
			res.Parts = []string{}
		}
		if req.Presenter {
			pv, err := presentation(req.Source, files, viewer.Bespoke{Presenter: true, View: "presenter", Sync: viewer.SyncParent})
			if err != nil {
				res.Error = err.Error()
				break
			}
			res.PresenterDoc = sandboxPage(pv)
		}
	default:
		res.Head, res.Parts = r.Head, r.SlideHTML
		if res.Parts == nil {
			res.Parts = []string{}
		}
		if res.Design != nil {
			res.Parts = tagImages(req.Source, r, res.Parts, req.DesignKey)
		}
	}
	res.Millis = time.Since(start).Milliseconds()
	return res
}

// Presentation builds the deck as the slides command would: one HTML page,
// with the keyboard, transitions and the presenter view. Raw HTML follows
// Marp's allowlist.
func Presentation(src string) (string, error) {
	return presentation(src, nil, viewer.DefaultBespoke())
}

// ProjectPresentation is Presentation of a deck with its project's text
// files and folders (Request's Files and Dirs).
func ProjectPresentation(src string, files map[string]string, dirs []string) (string, error) {
	fs, _, err := projectInput(files, dirs)
	if err != nil {
		return "", err
	}
	return presentation(src, fs, viewer.DefaultBespoke())
}

// projectInput checks the project files a request carries, and gives them
// and the folders as the editor package takes them. Only paths under the
// deck's folder are read: the request comes from the page, but the worker
// takes nothing for granted.
func projectInput(files map[string]string, dirs []string) (map[string]string, map[string][]string, error) {
	listed, err := mediafiles.Check(DeckPath, files, dirs, nil)
	if err != nil {
		return nil, nil, err
	}
	return files, listed, nil
}

// presentation is Presentation with the project's files and the presenting
// page's options.
func presentation(src string, files map[string]string, b viewer.Bespoke) (string, error) {
	if len(src) > MaxSource {
		return "", errors.New("the deck is too large for the playground")
	}
	m := map[string][]byte{DeckPath: []byte(src)}
	for k, v := range files {
		m[k] = []byte(v)
	}
	fs := vfs.NewMap(m)
	// the project's slides.yaml is read, as the slides command reads it
	cfg, err := project.Load(DeckPath, project.Options{FS: fs, NoConfig: len(files) == 0})
	if err != nil {
		return "", err
	}
	cfg.HTML = deck.HTMLAllowlist
	cfg.Bespoke = &b
	page, _, err := slides.HTML([]byte(src), cfg)
	return page, err
}

// csp is the preview's Content Security Policy: no network but images,
// media, style sheets and fonts (a deck links them); scripts only those the
// page itself carries, named by hash or nonce; no form, no frame, no base.
// blob: is what the frame makes of the project's media (mediaScript): a
// blob: URL loads only in the origin that made it, the frame's own opaque
// one.
func csp(scripts string) string {
	return "default-src 'none'; img-src https: http: data: blob:; media-src https: data: blob:; " +
		"style-src 'unsafe-inline' https:; font-src https: data: blob:; script-src " + scripts +
		"; base-uri 'none'; form-action 'none'; frame-src 'none'"
}

// overviewScript scrolls the overview to the editor's caret, and tells the
// editor which line a click in the preview landed on. Messages come only
// from the parent page, and go only to it.
//
// It also applies a patch (a PreviewPatch posted by the page as
// {goSlidesPatch: …}): each changed slide's markup is parsed into an inert
// <template> and put in place of the slide at its index, and slides past
// the count are removed. Parsing into a template runs nothing (scripts in
// one are inert, and the page's CSP allows only its own nonce), so a patch
// is markup exactly as the document it replaces would be, never code. The
// fitted headings are measured again when a changed slide has one.
const overviewScript = `(function(){
var parentWin=window.parent;
function lineOf(el){while(el&&el!==document.body){if(el.classList&&el.classList.contains("code-line"))return +el.getAttribute("data-line");el=el.parentElement}return -1}
window.addEventListener("message",function(e){
if(e.source!==parentWin||!e.data||typeof e.data.line!=="number")return;
var best=null,els=document.querySelectorAll("svg.code-line,.code-line");
for(var i=0;i<els.length;i++){var l=+els[i].getAttribute("data-line");if(l<=e.data.line&&(!best||l>=+best.getAttribute("data-line")))best=els[i]}
if(best)best.scrollIntoView({block:"nearest",behavior:"smooth"});
});
document.addEventListener("click",function(e){var l=lineOf(e.target);if(l>=0)parentWin.postMessage({goSlidesLine:l},"*")});
window.addEventListener("message",function(e){
if(e.source!==parentWin||!e.data||!e.data.goSlidesPatch)return;
var p=e.data.goSlidesPatch,box=document.getElementById("go-slides-preview");
if(!box||typeof p.count!=="number"||!Array.isArray(p.changed))return;
var fit=false;
for(var i=0;i<p.changed.length;i++){var c=p.changed[i];if(typeof c.i!=="number"||typeof c.html!=="string")continue;
var t=document.createElement("template");t.innerHTML=c.html;var n=t.content.firstElementChild;if(!n)continue;
if(c.html.indexOf("data-fit-content")>=0)fit=true;
var old=box.children[c.i];if(old)old.replaceWith(n);else box.appendChild(n)}
while(box.children.length>p.count)box.lastElementChild.remove();
box.setAttribute("data-slides",String(p.count));
if(fit)fitHeadings();
if(window.slidesCastInit)window.slidesCastInit();
parentWin.postMessage({goSlidesPatched:p.count},"*");
});
var topFrame=0;
function reportTop(){topFrame=0;var box=document.getElementById("go-slides-preview");if(!box)return;
for(var i=0;i<box.children.length;i++){var r=box.children[i].getBoundingClientRect();
if(r.bottom>0){parentWin.postMessage({goSlidesTop:{i:i,f:r.height>0?Math.max(0,-r.top)/r.height:0}},"*");return}}}
window.addEventListener("scroll",function(){if(!topFrame)topFrame=requestAnimationFrame(reportTop)},{passive:true});
})();
function startAt(i,f){var box=document.getElementById("go-slides-preview"),s=box&&box.children[i];
if(s){var r=s.getBoundingClientRect();window.scrollTo(0,window.scrollY+r.top+f*r.height)}}`

// SlideTop is where the overview is scrolled: the top-most visible slide,
// and how far down it the view starts (0 to 1). The frame reports it as it
// scrolls; a new document starts there, so a replaced document keeps the
// slide in view whatever its new height. I < 0 is none.
type SlideTop struct {
	I int
	F float64
}

// overviewPage wraps the editor package's preview markup in a page of its
// own, with the fitting-heading script and the scroll sync, scrolled to top.
func overviewPage(markup string, top SlideTop) string {
	nonce := newNonce()
	var b strings.Builder
	b.WriteString(`<!doctype html><html><head><meta charset="utf-8">`)
	b.WriteString(`<meta http-equiv="Content-Security-Policy" content="` + csp("'nonce-"+nonce+"'") + `">`)
	b.WriteString(`<style>html,body{margin:0;background:#e9ebef}body{padding:14px}` +
		`@media (prefers-color-scheme:dark){html,body{background:#0d1117}}</style>`)
	// the project's media, before the slides: elements are fixed as they come
	b.WriteString(`<script nonce="` + nonce + `">` + mediaScript + `</script>`)
	b.WriteString(`</head><body>`)
	b.WriteString(markup)
	// A recording's player (viewer.CastJS) is one of the page's own scripts, by
	// the nonce, and replays what the slides carry as data: it fetches nothing,
	// evaluates nothing and makes no markup. It runs again after a patch
	// (slidesCastInit) for the recordings the patch brought.
	if viewer.UsesCast(markup) {
		b.WriteString(`<style>` + viewer.CastCSS + `</style>`)
		b.WriteString(`<script nonce="` + nonce + `">` + viewer.CastJS + `</script>`)
	}
	// fitHeadings is deck.FitScript, kept to run again after a patch.
	b.WriteString(`<script nonce="` + nonce + `">function fitHeadings(){` + deck.FitScript + "}\n" + overviewScript + "\nfitHeadings();")
	if top.I >= 0 {
		// numbers only: the place cannot carry markup or code
		f := min(max(top.F, 0), 1)
		b.WriteString("startAt(" + strconv.Itoa(top.I) + "," + strconv.FormatFloat(f, 'f', 4, 64) + ");")
	}
	b.WriteString("</script>")
	// the design mode's overlay (design.go): inert until the page posts to it
	b.WriteString(`<script nonce="` + nonce + `">var gsToken="` + nonce + `";` + designScript + `</script>`)
	b.WriteString(`</body></html>`)
	return b.String()
}

var scriptRE = regexp.MustCompile(`(?s)<script>(.*?)</script>`)

// sandboxShim runs before the presentation's own script. In a sandboxed
// iframe (an opaque origin, about:srcdoc) the history API throws on a URL
// change and localStorage throws on access; the presentation uses the first
// for the slide number in the URL and the second to talk to its presenter
// view. The shim makes the first a no-op and gives the second an in-memory
// store, so the slideshow works in the preview; the presenter view syncs
// through the parent page instead (viewer.SyncParent).
const sandboxShim = `(function(){try{var h=history;["replaceState","pushState"].forEach(function(n){var f=h[n].bind(h);h[n]=function(){try{return f.apply(null,arguments)}catch(e){}}})}catch(e){}
try{window.localStorage}catch(e){var m={};try{Object.defineProperty(window,"localStorage",{configurable:true,value:{getItem:function(k){return k in m?m[k]:null},setItem:function(k,v){m[k]=String(v)},removeItem:function(k){delete m[k]},clear:function(){m={}},key:function(i){return Object.keys(m)[i]||null},get length(){return Object.keys(m).length}}})}catch(e){}}})();`

// sandboxPage puts a Content Security Policy in a presentation page that
// allows its own scripts, by hash, and nothing else, and runs sandboxShim
// first.
func sandboxPage(page string) string {
	if i := strings.Index(page, "<head>"); i >= 0 {
		i += len("<head>")
		page = page[:i] + "<script>" + sandboxShim + "</script><script>" + mediaScript + "</script>" + page[i:]
	}
	var hashes []string
	for _, m := range scriptRE.FindAllStringSubmatch(page, -1) {
		sum := sha256.Sum256([]byte(m[1]))
		hashes = append(hashes, "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'")
	}
	scripts := "'none'"
	if len(hashes) > 0 {
		scripts = strings.Join(hashes, " ")
	}
	meta := `<meta http-equiv="Content-Security-Policy" content="` + csp(scripts) + `">`
	if i := strings.Index(page, "<head>"); i >= 0 {
		return page[:i+len("<head>")] + meta + page[i+len("<head>"):]
	}
	return meta + page
}

func newNonce() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}
