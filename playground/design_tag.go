package playground

import (
	"regexp"
	"sort"
	"strings"

	"github.com/go-slides/slides/deck"
	"github.com/go-slides/slides/editor"
	"golang.org/x/net/html"
)

// The renderer writes every image the same way: a Markdown image, a raw HTML
// <img> and a bare <img> that follows an emoji are told apart by nothing in the
// markup, and a video or a recording is not an <img> at all. Binding the
// editor's image ids to the preview by order therefore picks the wrong image
// (![](clip.mp4) <img src="b.png">: the video's id lands on b.png).
//
// So the worker names each editable image where it is: tagImages gives the
// <img> a Markdown image renders as the attribute data-gs="<key>-<id>", and the
// overlay (design_script.go) selects an <img> by that attribute alone. The key
// is unguessable (the view-model draws it), and the HTML sanitizer already drops
// a data-gs a deck writes on a raw <img>, so a deck cannot name an image of its
// own. An <img> with no such attribute is not selectable. A block whose images
// cannot be accounted for one by one (a reference-style image, markup the scan
// does not read) gets no names: it is not edited.

// tagImages is parts with the editable images of the render named. It reads the
// deck's text (the image spans of r) and the slides' markup, and gives back the
// markup unchanged for a block whose <img> elements do not match its text.
func tagImages(src string, r editor.Result, parts []string, key string) []string {
	if key == "" || len(parts) == 0 {
		return parts
	}
	imgs := map[string][]deck.Image{}
	for _, im := range r.Images {
		if !im.Background {
			imgs[im.Element] = append(imgs[im.Element], im)
		}
	}
	type elem struct {
		line int
		ims  []deck.Image
		span [2]int
	}
	bySlide := map[int][]elem{}
	for _, el := range r.Elements {
		ims := imgs[el.ID]
		if el.Lock != "" || len(ims) == 0 || el.Span[0] < 0 || el.Span[1] > len(src) || el.Span[0] > el.Span[1] {
			continue
		}
		bySlide[el.Slide] = append(bySlide[el.Slide], elem{line: strings.Count(src[:el.Span[0]], "\n"), ims: ims, span: el.Span})
	}
	out := make([]string, len(parts))
	copy(out, parts)
	for s, els := range bySlide {
		if s < 0 || s >= len(parts) {
			continue
		}
		found := scanImgs(parts[s])
		var ins []insertion
		for _, e := range els {
			var rendered []imgAt
			for _, f := range found {
				if f.line == e.line && !f.emoji {
					rendered = append(rendered, f)
				}
			}
			ids, ok := idsOfRendered(src, e.span, e.ims, len(rendered))
			if !ok {
				continue
			}
			for k, id := range ids {
				if id != "" {
					ins = append(ins, insertion{off: rendered[k].off, id: id})
				}
			}
		}
		if len(ins) == 0 {
			continue
		}
		sort.Slice(ins, func(i, j int) bool { return ins[i].off < ins[j].off })
		var b strings.Builder
		at := 0
		for _, in := range ins {
			b.WriteString(parts[s][at:in.off])
			b.WriteString(` data-gs="` + key + `-` + in.id + `"`)
			at = in.off
		}
		b.WriteString(parts[s][at:])
		out[s] = b.String()
	}
	return out
}

type insertion struct {
	off int
	id  string
}

// imgAt is an <img> of a slide's markup: where its name ("<img" is 4 bytes, the
// attribute goes right after) is written, the source line of the block that
// holds it, and whether it is an emoji (the renderer writes those as images).
type imgAt struct {
	off   int
	line  int
	emoji bool
}

var voidTags = map[string]bool{"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true,
	"input": true, "link": true, "meta": true, "source": true, "track": true, "wbr": true}

// scanImgs lists the <img> of one slide's markup with the block each is in: the
// outermost element of class code-line (not the slide's <svg>) with a data-line.
func scanImgs(markup string) []imgAt {
	z := html.NewTokenizer(strings.NewReader(markup))
	var (
		out   []imgAt
		pos   int
		stack []string
		bline = -1
		bdep  = -1
	)
	for {
		tt := z.Next()
		n := len(z.Raw())
		start := pos
		pos += n
		switch tt {
		case html.ErrorToken:
			return out
		case html.StartTagToken, html.SelfClosingTagToken:
			name, has := z.TagName()
			tag := string(name)
			var class, dline string
			var twemoji bool
			for has {
				var k, v []byte
				k, v, has = z.TagAttr()
				switch string(k) {
				case "class":
					class = string(v)
				case "data-line":
					dline = string(v)
				case "data-marp-twemoji":
					twemoji = true
				}
			}
			if tag == "img" {
				out = append(out, imgAt{off: start + 4, line: bline, emoji: twemoji && hasWord(class, "emoji")})
				continue
			}
			if tt == html.SelfClosingTagToken || voidTags[tag] {
				continue
			}
			stack = append(stack, tag)
			if bline < 0 && tag != "svg" && hasWord(class, "code-line") && dline != "" {
				if l, ok := atoi(dline); ok {
					bline, bdep = l, len(stack)
				}
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			tag := string(name)
			for i := len(stack) - 1; i >= 0; i-- {
				if stack[i] == tag {
					stack = stack[:i]
					if bline >= 0 && len(stack) < bdep {
						bline, bdep = -1, -1
					}
					break
				}
			}
		}
	}
}

func hasWord(s, w string) bool {
	for _, f := range strings.Fields(s) {
		if f == w {
			return true
		}
	}
	return false
}

func atoi(s string) (int, bool) {
	if s == "" || len(s) > 9 {
		return 0, false
	}
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

var rawImgRE = regexp.MustCompile(`(?i)<img[\s/>]`)

type srcEvent struct {
	pos int
	id  string // "" for a raw <img>
	img bool   // renders as an <img>
}

// idsOfRendered says which id each of the n <img> a block renders (emoji left
// out) is: the ids of its Markdown images in source order, "" for a raw <img>.
// A video or a recording is a Markdown image that is no <img>. ok is false when
// the text cannot be accounted for one to one with n.
func idsOfRendered(src string, span [2]int, ims []deck.Image, n int) ([]string, bool) {
	var ev []srcEvent
	skip := [][2]int{}
	for _, im := range ims {
		a, e, dest, ok := imageRange(src, im.Alt)
		if !ok || a < span[0] || e > span[1] {
			return nil, false
		}
		skip = append(skip, [2]int{a, e})
		ev = append(ev, srcEvent{pos: a, id: im.ID, img: !deck.IsVideo(dest) && !deck.IsCast(dest)})
	}
	for _, c := range codeSpans(src[span[0]:span[1]], span[0]) {
		skip = append(skip, c)
	}
	for _, m := range rawImgRE.FindAllStringIndex(src[span[0]:span[1]], -1) {
		p := span[0] + m[0]
		inside := false
		for _, s := range skip {
			if p >= s[0] && p < s[1] {
				inside = true
				break
			}
		}
		if !inside {
			ev = append(ev, srcEvent{pos: p, img: true})
		}
	}
	sort.Slice(ev, func(i, j int) bool { return ev[i].pos < ev[j].pos })
	var ids []string
	for _, e := range ev {
		if e.img {
			ids = append(ids, e.id)
		}
	}
	if len(ids) != n {
		return nil, false
	}
	return ids, true
}

// imageRange is the byte range of the inline image whose alternative text is
// alt, and its destination as written: "![alt](dest "title")". ok is false for
// anything else (a reference-style image).
func imageRange(src string, alt [2]int) (from, to int, dest string, ok bool) {
	from = alt[0] - 2
	if from < 0 || alt[1] >= len(src) || src[from:from+2] != "![" || src[alt[1]] != ']' {
		return 0, 0, "", false
	}
	i := alt[1] + 1
	if i >= len(src) || src[i] != '(' {
		return 0, 0, "", false
	}
	i = skipSpace(src, i+1)
	d0 := i
	if i < len(src) && src[i] == '<' {
		j := strings.IndexAny(src[i:], ">\n")
		if j < 0 || src[i+j] != '>' {
			return 0, 0, "", false
		}
		dest = src[i+1 : i+j]
		i += j + 1
	} else {
		depth := 0
		for i < len(src) {
			c := src[i]
			if c == '\\' && i+1 < len(src) {
				i += 2
				continue
			}
			if c == ' ' || c == '\t' || c == '\n' || (c == ')' && depth == 0) {
				break
			}
			if c == '(' {
				depth++
			} else if c == ')' {
				depth--
			}
			i++
		}
		dest = src[d0:i]
	}
	i = skipSpace(src, i)
	if i < len(src) && (src[i] == '"' || src[i] == '\'' || src[i] == '(') {
		cl := src[i]
		if cl == '(' {
			cl = ')'
		}
		i++
		for i < len(src) && src[i] != cl {
			if src[i] == '\\' {
				i++
			}
			i++
		}
		// An unterminated title leaves i at or past the end; the closing
		// paren check below refuses it.
		i = skipSpace(src, i+1)
	}
	if i >= len(src) || src[i] != ')' {
		return 0, 0, "", false
	}
	return from, i + 1, dest, true
}

func skipSpace(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n') {
		i++
	}
	return i
}

// codeSpans are the byte ranges (offset by base) between matching backtick runs.
func codeSpans(s string, base int) [][2]int {
	var out [][2]int
	for i := 0; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		j := i
		for j < len(s) && s[j] == '`' {
			j++
		}
		run := s[i:j]
		if k := strings.Index(s[j:], run); k >= 0 {
			// the closing run must be exactly as long
			end := j + k + len(run)
			if end >= len(s) || s[end] != '`' {
				out = append(out, [2]int{base + i, base + end})
				i = end
				continue
			}
		}
		i = j
	}
	return out
}
