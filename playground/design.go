package playground

import (
	"regexp"
	"strings"

	sedit "github.com/go-slides/slides/edit"
	"github.com/go-slides/slides/editor"
)

// The design mode (canvasvm.go) lets the person select an image on the overview
// and resize it with the pointer. The Markdown text stays the only state: the
// frame shows handles and a ghost while the pointer is down, and on release
// the page asks the worker for editor.Plan, whose text edits go through the
// editor as one undo step.
//
// What the frame needs to know which rendered <img> is which Image id of the
// editor package is a DesignMap, built by the worker beside the render.

// DesignMap says, for the render a Response carries, how to find the editor's
// image ids in the preview's markup. The renderer writes each top-level block
// with its source line (class code-line, data-line), so a block is found by
// (slide, line), and the images of a paragraph are in source order.
type DesignMap struct {
	// Digest is editor.Result.Digest of the render: a gesture is planned against
	// it, and refused (stale) when the text moved.
	Digest string `json:"digest"`
	// Key is the prefix of the data-gs name of every editable <img> (tagImages):
	// an image is selectable only when it carries Key-<id> for an id of the map.
	Key string `json:"key"`
	// HasW and HasH are the ids of the images the deck gives a w: or a h: size: a
	// drag then writes both sizes, so that the result is what the preview showed.
	HasW []string `json:"hasW,omitempty"`
	HasH []string `json:"hasH,omitempty"`
	// Blocks are the blocks that hold images the person can resize.
	Blocks []DesignBlock `json:"blocks"`
	// Locked are the slides with a block a template made: its images are shown
	// as locked, not edited.
	Locked []int `json:"locked,omitempty"`
}

// DesignBlock is a block with images: the slide it is in (0-based), its 0-based
// line in the deck file, and the ids of its images, background ones left out
// (they are drawn as slide backgrounds, not as <img>), in order.
type DesignBlock struct {
	Slide  int      `json:"slide"`
	Line   int      `json:"line"`
	Images []string `json:"images"`
}

// buildDesign is the DesignMap of a render of src.
func buildDesign(src string, r editor.Result, key string) *DesignMap {
	d := &DesignMap{Digest: r.Digest, Key: key, Blocks: []DesignBlock{}}
	byElem := map[string][]string{}
	for _, im := range r.Images {
		if !im.Background {
			byElem[im.Element] = append(byElem[im.Element], im.ID)
			if im.Width != "" {
				d.HasW = append(d.HasW, im.ID)
			}
			if im.Height != "" {
				d.HasH = append(d.HasH, im.ID)
			}
		}
	}
	lockedSlide := map[int]bool{}
	for _, el := range r.Elements {
		if el.Lock != "" {
			if !lockedSlide[el.Slide] {
				lockedSlide[el.Slide] = true
				d.Locked = append(d.Locked, el.Slide)
			}
			continue
		}
		ids := byElem[el.ID]
		if len(ids) == 0 || el.Span[0] < 0 || el.Span[0] > len(src) {
			continue
		}
		d.Blocks = append(d.Blocks, DesignBlock{Slide: el.Slide, Line: strings.Count(src[:el.Span[0]], "\n"), Images: ids})
	}
	return d
}

// DesignMessage is what the preview frame is told, as plain data: whether the
// design mode is on, the map of the render, the unit of the sizes, and the text
// of the lock badge, in the page's language.
type DesignMessage struct {
	On      bool       `json:"on"`
	Unit    string     `json:"unit"`
	LockTip string     `json:"lockTip"`
	Map     *DesignMap `json:"map,omitempty"`
}

// Designer is what a host that can talk to the preview frame offers the
// design mode: PostDesign sends the message into the frame (see designScript).
type Designer interface {
	PostDesign(DesignMessage)
}

// imageIDRE is the form of an image id (editor: "<element>.i<k>").
var imageIDRE = regexp.MustCompile(`^s\d{1,6}\.b\d{1,6}\.i\d{1,6}$`)

// maxDesignSize bounds a size the frame reports: pixels of a slide.
const maxDesignSize = 100000

// Gesture is a resize the frame reports on release: the image, and the new
// width and height in Unit (nil: the axis is left alone).
type Gesture struct {
	// Token is the nonce of the document that reported it (Canvas.token).
	Token  string
	ID     string
	Width  *float64
	Height *float64
	Unit   string
}

// valid says whether a gesture reported by the frame is well formed: the frame
// is sandboxed but its content is the deck's, so nothing it sends is trusted.
func (g Gesture) valid() bool {
	if !imageIDRE.MatchString(g.ID) || g.Unit != "px" {
		return false
	}
	if g.Width == nil && g.Height == nil {
		return false
	}
	for _, v := range []*float64{g.Width, g.Height} {
		if v != nil && !(*v > 0 && *v <= maxDesignSize) { // also false for NaN
			return false
		}
	}
	return true
}

// plan is the editor's gesture for g, against the digest of the render.
func (g Gesture) plan(digest string) editor.Gesture {
	out := editor.Gesture{Op: "resize", ID: g.ID, Digest: digest}
	if g.Width != nil {
		out.Width = &editor.Size{Value: *g.Width, Unit: g.Unit}
	}
	if g.Height != nil {
		out.Height = &editor.Size{Value: *g.Height, Unit: g.Unit}
	}
	return out
}

// changeOf is the one Change that the edits of a plan make of src: the span
// from the first edit's start to the last edit's end, rewritten (the text
// between the edits kept). The editor applies it as it applies a keystroke, so
// the gesture is one undo step. ok is false when an edit does not fit src.
func changeOf(src string, edits []sedit.TextEdit) (Change, bool) {
	if len(edits) == 0 {
		return Change{}, false
	}
	var b strings.Builder
	from, to := edits[0].Start, edits[len(edits)-1].End
	if from < 0 || to > len(src) {
		return Change{}, false
	}
	at := from
	for _, e := range edits {
		// starts never go back, ends never precede their start: the ends are
		// non-decreasing, so the last one (checked above) bounds them all
		if e.Start < at || e.End < e.Start {
			return Change{}, false
		}
		b.WriteString(src[at:e.Start])
		b.WriteString(e.Text)
		at = e.End
	}
	text := b.String()
	c := Change{From: posOf(src, from), To: posOf(src, to), Text: text}
	c.Caret = advance(c.From, text)
	return c, true
}

// posOf is the position (line, rune column) of a byte offset of src, moved back
// to a rune boundary.
func posOf(src string, off int) Pos {
	off = min(max(off, 0), len(src))
	for off > 0 && off < len(src) && !isRuneStart(src[off]) {
		off--
	}
	line := strings.Count(src[:off], "\n")
	start := strings.LastIndex(src[:off], "\n") + 1
	return Pos{Line: line, Col: len([]rune(src[start:off]))}
}

func isRuneStart(b byte) bool { return b&0xC0 != 0x80 }
