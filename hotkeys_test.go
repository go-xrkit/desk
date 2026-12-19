// Copyright (c) the go-xrkit authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence that can be
// found in the LICENSE file.

package desk

import (
	"strings"
	"testing"

	"github.com/go-macos/hotkey"
)

// TestThereIsAlwaysAWayOut.
//
// The desk takes a whole display and puts a picture over it. The pointer that
// wanders onto that display is invisible -- the picture is a capture of somewhere
// else, so it does not show where the mouse is -- and the window does not hold
// the keyboard, on purpose, because the applications on the screens need it.
//
// Somebody in that position has nothing to click and nothing to press. It was
// measured on a pair of glasses, and the way out was UNPLUGGING THEM. So quitting
// is system-wide, and this is the test that says it must stay so.
func TestThereIsAlwaysAWayOut(t *testing.T) {
	want := map[Action]bool{ActionQuit: false, ActionSettings: false}
	keys := map[string]string{}
	for _, s := range DefaultShortcuts() {
		if _, ok := want[s.Does]; ok {
			want[s.Does] = true
		}
		// And no two of them are the same combination, which would leave one of
		// the pair unreachable however carefully it was chosen.
		k := s.Want.String()
		if was, seen := keys[k]; seen {
			t.Errorf("%s is claimed by both %s and %s", k, was, s.Does)
		}
		keys[k] = s.Does.String()
	}
	for a, found := range want {
		if !found {
			t.Errorf("no system-wide shortcut asks for %v, so a person whose "+
				"pointer is lost on the glasses cannot reach it", a)
		}
	}
}

// TestEveryShortcutIsAnActionTheDeskAnswers: a combination claimed for an action
// nothing acts on takes a key from the whole machine and gives nothing back.
func TestEveryShortcutIsAnActionTheDeskAnswers(t *testing.T) {
	for _, s := range DefaultShortcuts() {
		if s.Does == ActionNone || s.Does.String() == "none" {
			t.Errorf("%s is claimed for %v, which the desk does not answer",
				s.Want.String(), s.Does)
		}
	}
}

// TestTheWindowKeysAndTheGlobalOnesAgree.
//
// Every action the desk offers on a key in its own window is offered on a
// system-wide combination too, and the two use the SAME key where a key exists.
//
// It is not tidiness. The window deliberately does not hold the keyboard -- the
// applications on the screens need it -- so a shortcut that only works in the
// window works nowhere a person actually is. And a person who learns [ and ] in
// one place and finds them somewhere else has learnt nothing.
//
// The exceptions are named rather than skipped: the gallery's own arrows, and
// the actions that only mean something inside it.
func TestTheWindowKeysAndTheGlobalOnesAgree(t *testing.T) {
	// Which key, if any, the window offers for each action.
	window := map[Action]string{}
	for _, code := range []string{
		"Escape", "q", "ArrowLeft", "h", "ArrowRight", "l", " ", "f", "Tab", "c",
		"g", "Enter", "Return", "ArrowUp", "k", "ArrowDown", "j",
		"-", "_", "+", "=", "[", "{", "]", "}", "m", "M",
	} {
		if a := KeyAction(code); a != ActionNone {
			if _, seen := window[a]; !seen {
				window[a] = code
			}
		}
	}

	global := map[Action]hotkey.Combo{}
	for _, s := range DefaultShortcuts() {
		global[s.Does] = s.Want
	}

	// The ones the band needs while another application has the keyboard.
	// ActionGalleryClose is deliberately NOT here. Leaving is only ever wanted
	// while a gallery is up, and while one is up the desk holds the BARE
	// Escape -- see GalleryShortcuts -- so it is reachable system-wide without
	// spending a modifier combination on it. ⌃⌥⌘Space toggles from outside for
	// anyone who wants one.
	for _, a := range []Action{
		ActionPrev, ActionNext, ActionGalleryOpen, ActionAppsOpen,
		ActionChoose, ActionCloser, ActionFurther, ActionFlatter, ActionRounder,
		ActionPoint, ActionQuit,
	} {
		if _, ok := global[a]; !ok {
			t.Errorf("%v has no system-wide combination, so it cannot be used "+
				"while the applications have the keyboard", a)
		}
	}

	// And where both exist, the KEY is the same one -- with one named exception.
	//
	// The gallery TOGGLE is "g" in the window and Space system-wide, and that is
	// deliberate: Space is what a person reaches for blind, it was the first
	// choice before the Finder was found to own the plain combination, and the
	// toggle is not how the gallery is meant to be used from outside anyway --
	// open and leave have their own two keys, precisely because a system-wide
	// shortcut is pressed without seeing which state the gallery is in.
	exempt := map[Action]bool{ActionGallery: true}
	for a, code := range window {
		combo, ok := global[a]
		if !ok || exempt[a] {
			continue
		}
		if len([]rune(code)) != 1 {
			continue // a named key: Escape, Tab, the arrows
		}
		if got := combo.Key.Name(); !strings.EqualFold(got, code) &&
			!strings.EqualFold(got, keyWord(code)) {
			t.Errorf("%v is %q in the window and %q system-wide", a, code, got)
		}
	}
}

// keyWord is the spelled name of a one-character key, for the two the hotkey
// package spells rather than prints.
func keyWord(code string) string {
	switch code {
	case "-", "_":
		return "Minus"
	case "+", "=":
		return "Equal"
	case "[", "{":
		return "LeftBracket"
	case "]", "}":
		return "RightBracket"
	}
	return code
}

// TestTheGallerysKeysAreBareAndClaimNoNeighbour.
//
// Bare, because a person looking at a grid should not hold three modifiers to
// walk it. And with NO fallback ladder: a bare arrow that cannot be claimed
// must stay unclaimed rather than becoming ⇧←, which is a selection in every
// text field on the machine.
func TestTheGallerysKeysAreBareAndClaimNoNeighbour(t *testing.T) {
	want := map[hotkey.Key]Action{
		hotkey.KeyLeftArrow:  ActionPrev,
		hotkey.KeyRightArrow: ActionNext,
		hotkey.KeyUpArrow:    ActionUp,
		hotkey.KeyDownArrow:  ActionDown,
		hotkey.KeyReturn:     ActionChoose,
		hotkey.KeyEscape:     ActionGalleryClose,
		hotkey.KeyDelete:     ActionRemove,
	}
	got := GalleryShortcuts()
	if len(got) != len(want) {
		t.Fatalf("%d gallery keys, want %d", len(got), len(want))
	}
	for _, s := range got {
		if s.Want.Mods != 0 {
			t.Errorf("%v carries a modifier; the whole point is that it does not", s.Want)
		}
		if w, ok := want[s.Want.Key]; !ok || w != s.Does {
			t.Errorf("%v does %v, want %v", s.Want, s.Does, w)
		}
	}
}

// TestNoCombinationIsClaimedTwice, in either set.
//
// Asked from the glasses, and worth an answer that cannot rot: "tu sembles
// utiliser ctrl+option+command+flèche basse pour deux usages ?" It was one use,
// but the question is the right one — a table edited by hand over fourteen
// entries is exactly where two actions quietly end up on one key, and the
// second one would simply never fire.
//
// The two sets are checked separately because they are claimed at different
// times: the bare keys only while a gallery is up. Within each, a combination
// belongs to one action.
func TestNoCombinationIsClaimedTwice(t *testing.T) {
	for _, set := range []struct {
		name string
		of   []Shortcut
	}{
		{"the desk's own", DefaultShortcuts()},
		{"the gallery's bare keys", GalleryShortcuts()},
	} {
		seen := map[hotkey.Combo]Action{}
		for _, s := range set.of {
			if was, dup := seen[s.Want]; dup {
				t.Errorf("%s: %v is claimed for both %v and %v; the second would "+
					"never fire", set.name, s.Want, was, s.Does)
				continue
			}
			seen[s.Want] = s.Does
		}
	}

	// And no action has two combinations in the SAME set, which would be two
	// keys to teach for one thing.
	does := map[Action]hotkey.Combo{}
	for _, s := range GalleryShortcuts() {
		if was, dup := does[s.Does]; dup {
			t.Errorf("%v is on both %v and %v while a gallery is up", s.Does, was, s.Want)
		}
		does[s.Does] = s.Want
	}
}

// TestAskedForIsWhatTheMenuSaysBeforeThereIsASession.
//
// ⛔ THE ITEM OUTLIVES EVERY SESSION AND THE CLAIMS DO NOT. The menu bar item
// is built once for the whole process; the shortcuts are claimed only while a
// session runs. So waiting for a headset, sitting in the settings window, or
// with the glasses put down, the menu had NO key equivalents -- and a row with
// none draws exactly like a row whose action was never granted. Measured: "the
// menu draws 0 key equivalents" before this, 7 after.
func TestAskedForIsWhatTheMenuSaysBeforeThereIsASession(t *testing.T) {
	settings := hotkey.Combo{Key: hotkey.KeyS, Mods: hotkey.Command}
	first := hotkey.Combo{Key: hotkey.KeyM, Mods: hotkey.Command}
	second := hotkey.Combo{Key: hotkey.KeyN, Mods: hotkey.Command}

	got := AskedFor([]Shortcut{
		{settings, ActionSettings, ""},
		{first, ActionPoint, ""},
		// ⛔ THE FIRST WINS, like a claim: a list naming one action twice
		// claims the first and substitutes or refuses the second, so a menu
		// built from the second would name a key that does something else.
		{second, ActionPoint, ""},
	})
	if len(got) != 2 {
		t.Fatalf("AskedFor gave %d entries, want 2", len(got))
	}
	if got[ActionSettings] != settings {
		t.Errorf("the settings row names %v", got[ActionSettings])
	}
	if got[ActionPoint] != first {
		t.Errorf("the pointer row names %v, want the first of the two", got[ActionPoint])
	}
	if got := AskedFor(nil); len(got) != 0 {
		t.Errorf("an empty list gave %v", got)
	}
}

// TestTheDeskNamesItsGestures: the claiming of a group is the library's, and
// tested there; WHICH shortcuts are one gesture is the desk's, and is stated
// here so a table edit cannot quietly split a pair across two prefixes.
func TestTheDeskNamesItsGestures(t *testing.T) {
	in := map[string][]Action{}
	for _, s := range DefaultShortcuts() {
		if s.Group != "" {
			in[s.Group] = append(in[s.Group], s.Does)
		}
	}
	for _, g := range []string{GroupBand, GroupDistance, GroupScreens} {
		if len(in[g]) < 2 {
			t.Errorf("group %q has %d shortcut(s); a gesture of one is no gesture", g, len(in[g]))
		}
	}
	for g := range in {
		if g != GroupBand && g != GroupDistance && g != GroupScreens {
			t.Errorf("group %q is not one of the named gestures", g)
		}
	}
}

// TestTheWayOutIsBoundAndShowsGlyphs: the notice that offers the way out of a
// lost pointer names the GRANTED key (the library's Granted, tested there); the
// desk's part is that an action is bound to it at all, with a key that has
// something to show.
func TestTheWayOutIsBoundAndShowsGlyphs(t *testing.T) {
	got, ok := AskedFor(DefaultShortcuts())[ActionPointHome]
	if !ok {
		t.Fatal("no key is bound to bringing the pointer back to this Mac: the " +
			"notice that offers a way out would name nothing")
	}
	if got.Glyphs() == "" {
		t.Error("the way out's key has no glyphs to show")
	}
}

// TestClaimGlobalOnAnEmptyListIsUsable: nothing to claim is a set that answers,
// never a nil to trip over.
func TestClaimGlobalOnAnEmptyListIsUsable(t *testing.T) {
	h := ClaimGlobal(nil, nil)
	defer h.Close()
	if g := h.Granted(); len(g) != 0 {
		t.Errorf("granted %v from nothing", g)
	}
	if m := h.Moved(); m != "" {
		t.Errorf("moved %q from nothing", m)
	}
}

