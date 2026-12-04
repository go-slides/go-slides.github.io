// Copyright (c) the go-slides authors.
// SPDX-License-Identifier: BSD-3-Clause

//go:build js && wasm

package main

import (
	"syscall/js"

	playground "github.com/go-slides/go-slides.github.io/playground"
)

// PostDesign tells the preview frame the state of the design mode: whether it
// is on, the unit, the lock badge's text and the map of the images the render
// holds (see playground's designScript). The frame's origin is opaque, hence
// "*"; the message is data the frame already shows, and the frame reads it from
// its parent only.
func (host) PostDesign(m playground.DesignMessage) {
	if !previewFrame.Truthy() {
		return
	}
	msg := map[string]any{"on": m.On, "unit": m.Unit, "lockTip": m.LockTip}
	if m.Map != nil {
		blocks := make([]any, len(m.Map.Blocks))
		for i, b := range m.Map.Blocks {
			ids := make([]any, len(b.Images))
			for j, id := range b.Images {
				ids[j] = id
			}
			blocks[i] = map[string]any{"slide": b.Slide, "line": b.Line, "images": ids}
		}
		locked := make([]any, len(m.Map.Locked))
		for i, s := range m.Map.Locked {
			locked[i] = s
		}
		msg["map"] = map[string]any{"digest": m.Map.Digest, "blocks": blocks, "locked": locked}
	}
	if w := previewFrame.Get("contentWindow"); w.Truthy() {
		w.Call("postMessage", map[string]any{"goSlidesDesign": msg}, "*")
	}
}

// gestureOf reads the gesture the frame reported. Nothing is trusted: a field of
// another type is left out, and playground.Gesture.valid refuses what is left.
func gestureOf(v js.Value) playground.Gesture {
	var g playground.Gesture
	if s := v.Get("id"); s.Type() == js.TypeString {
		g.ID = s.String()
	}
	if s := v.Get("unit"); s.Type() == js.TypeString {
		g.Unit = s.String()
	}
	num := func(k string) *float64 {
		if n := v.Get(k); n.Type() == js.TypeNumber {
			f := n.Float()
			return &f
		}
		return nil
	}
	g.Width, g.Height = num("width"), num("height")
	return g
}

// designState is what a test harness reads of the design mode.
func designState(vm *playground.ViewModel) map[string]any {
	c := vm.Canvas
	out := map[string]any{"on": c.On.Get(), "unit": c.Unit.Get()}
	if m := c.Map(); m != nil {
		ids := []any{}
		for _, b := range m.Blocks {
			for _, id := range b.Images {
				ids = append(ids, id)
			}
		}
		out["digest"], out["images"], out["locked"] = m.Digest, ids, len(m.Locked)
	}
	return out
}
