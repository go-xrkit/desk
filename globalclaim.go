// Copyright (c) the go-xrkit authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence that can be
// found in the LICENSE file.

package desk

import (
	"github.com/go-macos/hotkey"
	"github.com/go-macos/hotkey/shortcuts"
)

// Shortcut is one system-wide combination and what pressing it does.
//
// System-wide is the whole point. A virtual desktop in glasses is used while
// something else has the keyboard: the viewer is reading in one screen and
// wants the next one, without first clicking on a window they cannot see. A
// shortcut that only works when xrdesk is frontmost would be a shortcut for
// nothing.
//
// Group ties a shortcut to the ones it is only meaningful beside: a group lands
// on one rung of the fallback ladder, so the two halves of a gesture never end
// up on different modifiers. See the Group constants. The claiming itself lives
// in go-macos/hotkey/shortcuts, shared with every other application; this type
// stays the desk's own so that its tables keep their plain composite literals.
type Shortcut struct {
	Want hotkey.Combo
	Does Action

	// Group ties this shortcut to the ones it is only meaningful beside.
	// Empty means it stands alone.
	Group string
}

// shared is the library's form of a desk shortcut list.
func shared(list []Shortcut) []shortcuts.Shortcut[Action] {
	out := make([]shortcuts.Shortcut[Action], len(list))
	for i, s := range list {
		out[i] = shortcuts.Shortcut[Action]{Want: s.Want, Does: s.Does, Group: s.Group}
	}
	return out
}

// Hotkeys is a set of claimed global shortcuts, feeding one channel of actions.
type Hotkeys = shortcuts.Set[Action]

// ClaimGlobal claims each shortcut, substituting when it has to.
//
// It returns a usable set even when nothing could be claimed: a platform with
// no global shortcuts, or a desktop where every candidate is spoken for, is a
// reason to run without them, not a reason not to run. What went unclaimed is
// in [Hotkeys.Describe], for the application to show.
//
// Nil options mean [shortcuts.DefaultOptions]: the ladder, because without one
// the gallery key is refused on every stock macOS, and OnThisKeyboard, because
// every shortcut here is a key a person is TOLD about.
func ClaimGlobal(list []Shortcut, opts *hotkey.Options) *Hotkeys {
	h := shortcuts.Claim(shared(list), opts)
	h.Hint = "the settings window lists them"
	return h
}

// claimGlobal is [ClaimGlobal], replaceable by a test that must see what a
// caller asks for without taking keys from the machine running it.
var claimGlobal = ClaimGlobal

// claimResume claims the resting wait's shortcut and returns what the wait needs
// of it: the presses, the description to log, and the way to give it back. A
// test replaces it to press the key itself, which a library-owned [Hotkeys]
// cannot be made to do.
var claimResume = func(list []Shortcut, opts *hotkey.Options) (<-chan Action, string, func()) {
	hk := ClaimGlobal(list, opts)
	return hk.C(), hk.Describe(), func() { _ = hk.Close() }
}

// AskedFor is the combinations a shortcut list NAMES, as a map by action.
//
// For a menu that has no session yet: it is built once for the process and
// outlives every session, while shortcuts are claimed only while one runs.
// Asked for is not granted -- the ladder substitutes when a combination is
// taken -- so it is a reminder until [Hotkeys.Granted] replaces it.
func AskedFor(all []Shortcut) map[Action]hotkey.Combo {
	return shortcuts.AskedFor(shared(all))
}
