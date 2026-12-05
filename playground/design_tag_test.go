package playground

import (
	"testing"

	"github.com/go-slides/slides/deck"
	"github.com/go-slides/slides/editor"
)

func TestTagImagesWithoutAKeyOrPartsGivesTheMarkupBack(t *testing.T) {
	parts := []string{"<p><img src=x></p>"}
	got := tagImages("![a](x)", editor.Result{}, parts, "")
	if len(got) != 1 || got[0] != parts[0] {
		t.Fatalf("no key: %q", got)
	}
	if got := tagImages("![a](x)", editor.Result{}, nil, "k"); got != nil {
		t.Fatalf("no parts: %q", got)
	}
}

func TestAtoiReadsDigitsOnly(t *testing.T) {
	for _, s := range []string{"", "1234567890", "1a", "-1", "a", " 1"} {
		if n, ok := atoi(s); ok {
			t.Errorf("atoi(%q) = %d, true", s, n)
		}
	}
	if n, ok := atoi("123456789"); !ok || n != 123456789 {
		t.Errorf("atoi(123456789) = %d, %v", n, ok)
	}
	if n, ok := atoi("0"); !ok || n != 0 {
		t.Errorf("atoi(0) = %d, %v", n, ok)
	}
}

func TestIdsOfRenderedCountsMustAddUp(t *testing.T) {
	src := "text\n"
	span := [2]int{0, len(src)}
	if ids, ok := idsOfRendered(src, span, nil, 0); !ok || len(ids) != 0 {
		t.Fatalf("0 of 0: %v %v", ids, ok)
	}
	if _, ok := idsOfRendered(src, span, nil, 1); ok {
		t.Fatal("one <img> rendered, none in the text: named anyway")
	}
	src = "![a](x)\n"
	ims := []deck.Image{{ID: "i0", Alt: [2]int{2, 3}}}
	span = [2]int{0, len(src)}
	if ids, ok := idsOfRendered(src, span, ims, 1); !ok || len(ids) != 1 || ids[0] != "i0" {
		t.Fatalf("1 of 1: %v %v", ids, ok)
	}
	if _, ok := idsOfRendered(src, span, ims, 2); ok {
		t.Fatal("two <img> rendered, one in the text: named anyway")
	}
	if _, ok := idsOfRendered(src, span, ims, 0); ok {
		t.Fatal("none rendered, one in the text: named anyway")
	}
}

// Each of these parses to a well-formed "...)" if its guard is gone, so the
// guard's absence shows as an acceptance, not a crash. It runs before the
// table below, whose cases crash without the same guards.
func TestImageRangeGuardsHoldWithoutACrash(t *testing.T) {
	for _, src := range []string{
		"![a]x)",     // no paren after the bracket (the '(' check)
		"![a](<x\n)", // angle destination ended by a newline (the '>' check)
	} {
		if _, _, _, ok := imageRange(src, [2]int{2, 3}); ok {
			t.Errorf("%q accepted", src)
		}
	}
}

func TestImageRangeRefusesWhatIsNotAnInlineImage(t *testing.T) {
	bad := []struct {
		name string
		src  string
		alt  [2]int
	}{
		{"before the start", "a](x)", [2]int{0, 1}},
		{"alt ends the text", "![a", [2]int{2, 3}},
		{"no bang", "?[a](x)", [2]int{2, 3}},
		{"no closing bracket", "![a)(x)", [2]int{2, 3}},
		{"text ends after the bracket", "![a]", [2]int{2, 3}},
		{"a reference", "![a][r]", [2]int{2, 3}},
		{"angle destination never closed", "![a](<x", [2]int{2, 3}},
		{"angle destination broken by a newline", "![a](<x\ny>)", [2]int{2, 3}},
		{"title never closed", "![a](x \"t", [2]int{2, 3}},
		{"paren never closed", "![a](x", [2]int{2, 3}},
		{"junk after the destination", "![a](x y)", [2]int{2, 3}},
		{"title closed, paren not", "![a](x \"t\"", [2]int{2, 3}},
	}
	for _, c := range bad {
		if _, _, _, ok := imageRange(c.src, c.alt); ok {
			t.Errorf("%s: %q accepted", c.name, c.src)
		}
	}
	good := []struct {
		src, dest string
		to        int
	}{
		{"![a](x)", "x", 7},
		{"![a](<x y> \"t\")", "x y", 15},
		{"![a](x 't')", "x", 11},
	}
	for _, c := range good {
		from, to, dest, ok := imageRange(c.src, [2]int{2, 3})
		if !ok || from != 0 || to != c.to || dest != c.dest {
			t.Errorf("%q: %d %d %q %v", c.src, from, to, dest, ok)
		}
	}
}
