// Copyright (c) the go-xrkit authors. All rights reserved.
// Use of this source code is governed by a BSD-3-Clause licence that can be
// found in the LICENSE file.

package desk

import (
	"github.com/go-macos/hotkey"
)

// The groups, which are the gestures a person thinks in rather than the keys
// they are made of. Each one lands whole on a single rung of the ladder or not
// at all -- see [Shortcut.Group].
const (
	// GroupBand turns the ribbon. ← and → are the same gesture in two
	// directions: whichever one a machine leaves free, both take.
	GroupBand = "the band"
	// GroupDistance pushes the band away, brings it back, and fits it. Pushing
	// away while being unable to bring back is worse than neither: it leaves
	// the desk somewhere the person did not want it with no way home.
	GroupDistance = "the distance"
	// GroupScreens is the numbered screens. Nine keys in a row where two carry
	// an extra modifier is not a row anybody can use without looking it up.
	GroupScreens = "the screens"
)

// DefaultShortcuts are what the ribbon needs from the whole machine.
//
// ONE prefix for all of them: Control+Option+Command. It was not so at first —
// the band was on ⌥⌘← and ⌥⌘→ while everything added later took the third
// modifier — and a person who had learnt the desk pressed ⌃⌥⌘← for the band and
// got nothing at all. A set of shortcuts with two prefixes is a set nobody can
// remember, and the one that gives way is the one with fewer keys on it.
//
// ⌥⌘← and ⌥⌘→ were also Safari's tab navigation, which the desk was quietly
// taking for the length of a session.
//
// There is no TOGGLE here any more, and that is the point of the set: every one
// of these is pressed BLIND, so each says what it does. ⌃⌥⌘↑ shows the screens,
// ⌃⌥⌘↓ shows what is running on them, and leaving is the bare Escape the gallery
// holds while it is up. ⌥⌘Space used to toggle the screen gallery, which meant
// "open" or "close" depending on something the person could not see -- and it
// was the Finder's search window on a stock macOS, so it never got the keys it
// asked for either. The toggle remains on `g` INSIDE the window, where the state
// is in front of you, and a settings file can still put it back.
//
// See [DefaultLadder], and [Hotkeys.Describe] for what was actually granted.
func DefaultShortcuts() []Shortcut {
	const mods = hotkey.Option | hotkey.Command
	return []Shortcut{
		{hotkey.Combo{Key: hotkey.KeyLeftArrow, Mods: mods | hotkey.Control}, ActionPrev, GroupBand},
		{hotkey.Combo{Key: hotkey.KeyRightArrow, Mods: mods | hotkey.Control}, ActionNext, GroupBand},
		// OPEN ALWAYS MEANS OPEN, and the two galleries are two keys.
		//
		// A system-wide shortcut is pressed BLIND: the viewer cannot see whether
		// the gallery is open before deciding, so one key meaning "open" from
		// outside and "close" from inside does the wrong thing every time they
		// have lost track. Leaving is not here at all -- while a gallery is up
		// the desk holds the bare Escape, which is the key somebody reaches for
		// anyway.
		//
		// ⛔ F3 AND F4, AND THIS COMMENT SAID ARROWS FOR LONGER THAN THEY WERE
		// BOUND. Three claims in it had to go: "up goes in and down comes out",
		// "↑ shows the SCREENS, ↓ shows what is RUNNING on them", and
		// "⌃⌥⌘Space toggles from outside" -- Space is in traykey.go's
		// translation table and bound to no action at all. The README repeated
		// the first two, so the drift reached a reader.
		{hotkey.Combo{Key: hotkey.KeyF3, Mods: mods | hotkey.Control}, ActionGalleryOpen, ""},
		// The screens on one key, what is RUNNING on them on the next.
		//
		// ⭐ WHY NOT A LETTER: the applications were on ⌃⌥⌘A and it did nothing
		// at all on the machine this was written for -- granted without
		// complaint and never delivered, which is the third way a shortcut can
		// be taken and the one nothing can detect, because an application's own
		// menu key is invisible to everything.
		//
		// ⭐ AND WHY NOT AN ARROW, WHICH IS WHERE THEY WENT FIRST: ← and → turn
		// the band, and ↑/↓ are the pair a settings file most often takes for
		// the distance -- the README's own example of moving a key is
		// `shortcut "further" { keys = "ctrl+alt+cmd+Up" }`, and the machine
		// this was written for has exactly that in its desk.hcl. A function key
		// collides with neither.
		//
		// ⚠ THE LADDER COULD NOT HAVE DONE THAT, and I said it had: DefaultLadder
		// is a list of MODIFIERS, so a group that cannot be granted climbs to
		// ⌃⇧ and keeps its keys. A session showing ⌃⌥⌘↑ for "further" has been
		// CONFIGURED, not reassigned -- measured by loading that file.
		//
		// ⚠ AND MOVING THEM HERE COST THE MENU ROWS, silently: a tray row bound
		// to F3 drew nothing, in exactly the way a row nothing was granted for
		// does. See traykey.go, which now translates the function keys.
		{hotkey.Combo{Key: hotkey.KeyF4, Mods: mods | hotkey.Control}, ActionAppsOpen, ""},
		// And choosing, system-wide with the rest.
		//
		// Enter alone is a key in the window, which is no use to somebody who
		// opened the gallery from another application: they could move the
		// selection with the global arrows and then have nothing to confirm it
		// with, because Enter would go wherever the keyboard was pointing.
		{hotkey.Combo{Key: hotkey.KeyReturn, Mods: mods | hotkey.Control}, ActionChoose, ""},
		// Nearer and further, system-wide with the rest.
		//
		// On the two keys a keyboard puts smaller and larger on, which is the one
		// pair a person does not have to be told. Registered by CODE, so they are
		// the same two positions on a French keyboard whatever is printed there.
		{hotkey.Combo{Key: hotkey.KeyMinus, Mods: mods | hotkey.Control}, ActionFurther, GroupDistance},
		{hotkey.Combo{Key: hotkey.KeyEqual, Mods: mods | hotkey.Control}, ActionCloser, GroupDistance},
		// And a way OUT, system-wide.
		//
		// This one is not a convenience. The desk takes a whole display and puts a
		// picture over it, and the pointer that wanders onto that display is
		// invisible -- the picture is a capture of somewhere else, so it does not
		// show where the mouse is. Somebody in that position, with the desk's own
		// window not holding the keyboard, has nothing to click and nothing to
		// press: it was measured, and the way out was UNPLUGGING THE GLASSES.
		//
		// Escape rather than a letter because it is the key everybody already
		// tries, and with three modifiers it is not one anybody hits by accident.
		{hotkey.Combo{Key: hotkey.KeyEscape, Mods: mods | hotkey.Control}, ActionQuit, ""},
		// And the pointer, which has to be system-wide or it is nothing: the whole
		// point of it is to be pressed while another application has the keyboard.
		{hotkey.Combo{Key: hotkey.KeyM, Mods: mods | hotkey.Control}, ActionPoint, ""},
		// And the way back, which has to be system-wide MORE than that one does:
		// it is pressed when the pointer is on a screen only the glasses show and
		// the glasses are on the table, so nothing this program owns is in front
		// of the person pressing it.
		{hotkey.Combo{Key: hotkey.KeyH, Mods: mods | hotkey.Control}, ActionPointHome, ""},
		// Following a head, on the initial of follow.
		//
		// ⛔ IT HAD NO KEY AT ALL and only a menu row -- "ca serait bien d'avoir
		// un raccourci pour activer le suivi de la tete". System-wide like the
		// rest: it is pressed while another application has the keyboard, which
		// is the whole of what these shortcuts are for. The bare f in the desk's
		// own window still means fullscreen; that table answers only while this
		// program's window is in front, and this one has to answer when it is
		// not.
		{hotkey.Combo{Key: hotkey.KeyF, Mods: mods | hotkey.Control}, ActionFollowHead, ""},
		// The angle between the screens, on the same two keys the window uses.
		//
		// System-wide because a window-only shortcut is no use to a surface that
		// does not hold the keyboard, which this one deliberately does not -- and
		// on the SAME keys, because a person who learns [ and ] in one place and
		// finds them somewhere else has learnt nothing. It needed KeyLeftBracket
		// upstream (go-macos/hotkey v0.5.0), which is why the angle was the one
		// setting that could only be given on the command line for an evening.
		{hotkey.Combo{Key: hotkey.KeyLeftBracket, Mods: mods | hotkey.Control}, ActionFlatter, ""},
		{hotkey.Combo{Key: hotkey.KeyRightBracket, Mods: mods | hotkey.Control}, ActionRounder, ""},
		// The settings, for the same reason: the tray menu is the other way, and it
		// needs a pointer.
		{hotkey.Combo{Key: hotkey.KeyS, Mods: mods | hotkey.Control}, ActionSettings, ""},
		// The applications, on their own initial, and the spread beside it.
		//
		// These two matter more system-wide than most: choosing which application
		// goes on which screen is the one thing a person does while looking AT
		// the screens, so the keys have to work while the keyboard belongs to
		// whatever is running on them.
		// And the initial as well, for a keyboard where it does arrive.
		{hotkey.Combo{Key: hotkey.KeyA, Mods: mods | hotkey.Control}, ActionApps, ""},
		{hotkey.Combo{Key: hotkey.KeyX, Mods: mods | hotkey.Control}, ActionSpread, ""},
		// What a screen SHOWS, system-wide.
		//
		// The desk already offers the machine's own display as a source beside
		// its virtual ones -- so a ribbon position can MIRROR the Mac's screen,
		// which is what somebody with one screen in the glasses wants to see.
		// It was reachable only from the desk's own window, which deliberately
		// never has the keyboard: a capability nobody could reach.
		//
		// NOT on Tab, though that is what every switcher on every system uses
		// for "the next one of these". MEASURED: a whole session with the
		// glasses on logged arrows, the gallery and the menu bar, and not one
		// cycle -- because macOS keeps Command-Tab for its own application
		// switcher whatever else is held down with it. The registration
		// SUCCEEDS and the key never arrives, which is the third kind of
		// conflict: undetectable from here.
		//
		// On C, which is what the desk's own window already uses for it.
		{hotkey.Combo{Key: hotkey.KeyC, Mods: mods | hotkey.Control}, ActionCycle, ""},
		// And taking one away, on the key that deletes.
		{hotkey.Combo{Key: hotkey.KeyDelete, Mods: mods | hotkey.Control}, ActionRemove, ""},
		// Straight to a screen, without turning past the ones between or
		// opening the gallery to point at it.
		//
		// Nine, because [MaxScreens] is nine: a digit for every screen a desk
		// can carry and none spare. All nine are claimed whatever the desk
		// carries TODAY -- the count changes while the session runs, and
		// re-registering system-wide keys on every grow would be a great deal
		// of machinery to save a message that already says how many there are.
		//
		// Registered by CODE like the rest, so they are the same nine positions
		// on a French keyboard whatever is printed on them.
		{hotkey.Combo{Key: hotkey.KeyN1, Mods: mods | hotkey.Control}, ActionScreen1, GroupScreens},
		{hotkey.Combo{Key: hotkey.KeyN2, Mods: mods | hotkey.Control}, ActionScreen2, GroupScreens},
		{hotkey.Combo{Key: hotkey.KeyN3, Mods: mods | hotkey.Control}, ActionScreen3, GroupScreens},
		{hotkey.Combo{Key: hotkey.KeyN4, Mods: mods | hotkey.Control}, ActionScreen4, GroupScreens},
		{hotkey.Combo{Key: hotkey.KeyN5, Mods: mods | hotkey.Control}, ActionScreen5, GroupScreens},
		{hotkey.Combo{Key: hotkey.KeyN6, Mods: mods | hotkey.Control}, ActionScreen6, GroupScreens},
		{hotkey.Combo{Key: hotkey.KeyN7, Mods: mods | hotkey.Control}, ActionScreen7, GroupScreens},
		{hotkey.Combo{Key: hotkey.KeyN8, Mods: mods | hotkey.Control}, ActionScreen8, GroupScreens},
		{hotkey.Combo{Key: hotkey.KeyN9, Mods: mods | hotkey.Control}, ActionScreen9, GroupScreens},
		// And back to ONE screen, as large as these glasses can show it.
		//
		// On zero, where it sits after the nine: the digits say "this screen",
		// and the one that is not a screen number says "the screen, whole". It
		// is not on Equal because Equal is closer-by-a-step in this layout --
		// a settings file that moves the distance keys onto the arrows frees
		// it, and `shortcut "fit" { keys = "ctrl+alt+cmd+=" }` is then the
		// obvious place for it.
		{hotkey.Combo{Key: hotkey.KeyN0, Mods: mods | hotkey.Control}, ActionFit, GroupDistance},

		// ⭐ THE HEADSET'S OWN SETTINGS, ON THE KEYS A MAC ALREADY USES FOR THEM.
		// F1 and F2 dim and brighten a Mac's screen; F10 to F12 are its sound.
		// With three modifiers they are the same gesture aimed at what is in
		// front of the person's eyes instead, which is a mapping nobody has to
		// be taught.
		//
		// ⚠ A FUNCTION KEY NEEDS THE FUNCTION FLAG, and that is a fact about
		// testing rather than about using: measured here, a synthetic ⌃⌥⌘F1
		// without NSEventModifierFlagFunction does not fire and the same event
		// with it does. A real keyboard sends it; a probe that forgets it
		// reports a working shortcut as broken, which is what happened once.
		{hotkey.Combo{Key: hotkey.KeyF1, Mods: mods | hotkey.Control}, ActionDimmer, ""},
		{hotkey.Combo{Key: hotkey.KeyF2, Mods: mods | hotkey.Control}, ActionBrighter, ""},
		{hotkey.Combo{Key: hotkey.KeyF10, Mods: mods | hotkey.Control}, ActionMute, ""},
		{hotkey.Combo{Key: hotkey.KeyF11, Mods: mods | hotkey.Control}, ActionQuieter, ""},
		{hotkey.Combo{Key: hotkey.KeyF12, Mods: mods | hotkey.Control}, ActionLouder, ""},
		// Putting the glasses down, and picking them back up.
		//
		// ⭐ ON F6, WITH THE OTHER GLASSES KEYS, asked for after ⌃⌥⌘@ was
		// tried: F1 and F2 are the headset's brightness and F10 to F12 its
		// sound, so the key that puts the whole headset down belongs on the
		// same row of the keyboard rather than off on a punctuation key.
		//
		// ⛔ AND IT IS THE ONE SHORTCUT HELD WHILE THE GLASSES ARE DOWN. Every
		// other combination goes back to the rest of the machine then, which
		// is most of what putting them down means; this one stays, because a
		// key that can only put down and never pick up is half a switch.
		{hotkey.Combo{Key: hotkey.KeyF6, Mods: mods | hotkey.Control}, ActionPause, ""},
		// The room, beside the camera keys it belongs with.
		{hotkey.Combo{Key: hotkey.KeyF7, Mods: mods | hotkey.Control}, ActionPassthrough, ""},
		// The microphone, on the key beside the one that puts the glasses down.
		//
		// ⛔ WHAT IS ACTUALLY BEING SPOKEN INTO. Asked for as the VITURE
		// microphone, and the VITURE microphone refuses: measured, it publishes
		// no mute switch and no capture level, while every other input on the
		// machine publishes at least one. So the key silences the input in use
		// and NAMES it on the picture, because muting a different microphone
		// than the one somebody meant is worse than saying you cannot.
		{hotkey.Combo{Key: hotkey.KeyF5, Mods: mods | hotkey.Control}, ActionMic, ""},
		// Recentring, wanted with the glasses on and the hands nowhere near a
		// menu. Following the head drifts about a degree per journey, so the
		// remedy has to be reachable blind -- asked for in those words by the
		// person who first wore it.
		//
		// ⛔ AND LAST, NOT IN THE MIDDLE. The ladder hands out fallbacks in
		// order, so an entry placed higher CONSUMES CANDIDATES the ones below it
		// were going to be given -- put here first, it moved the gallery off its
		// key, and a test said so. A shortcut added today does not get to
		// displace one somebody already has.
		{hotkey.Combo{Key: hotkey.KeyR, Mods: mods | hotkey.Control}, ActionRecenter, ""},
		// A picture of what the glasses are showing, on P.
		//
		// ⛔ AND LAST FOR THE SAME REASON AS RECENTRING: the ladder hands out
		// fallbacks in order, so anything placed above CONSUMES CANDIDATES the
		// entries below were going to be given. A shortcut added today does not
		// get to displace one somebody already has.
		{hotkey.Combo{Key: hotkey.KeyP, Mods: mods | hotkey.Control}, ActionCapture, ""},
		// The 2D/3D switch, on the initial of the dimension it adds. One key for
		// both directions, because a key is pressed BLIND: a shortcut meaning
		// "on" from outside and "off" from inside does the wrong thing every
		// time somebody has lost track of which they are in. The menu row is the
		// opposite case and carries a tick.
		{hotkey.Combo{Key: hotkey.KeyD, Mods: mods | hotkey.Control}, ActionStereo3D, ""},
		// The camera, on the initial of its LENS -- because every word that
		// describes this row is already spoken for. P is the OTHER picture, the
		// one saved from the glasses; R recentres, C cycles a screen, F follows
		// a head. A letter nobody can derive is better than one that means
		// something else two rows away.
		{hotkey.Combo{Key: hotkey.KeyL, Mods: mods | hotkey.Control}, ActionPhoto, ""},
	}
}

// GalleryShortcuts are the BARE keys a gallery claims for as long as it is up.
//
// A person looking at a grid of screens or of applications should not have to
// hold three modifiers to walk it -- "in the gallery, moving with just the
// arrows ought to be enough", which is exactly right. So while a
// gallery covers the view, the arrows, Return and Escape mean what they look
// like they mean.
//
// They are claimed system-wide, because the desk's window deliberately does not
// take the keyboard. That is a serious thing to do to a machine — a bare arrow
// claimed for ever would break typing everywhere — so it is done only while a
// gallery is up and undone the moment it closes. go-macos/hotkey v0.6.0 asks a
// caller to say so with Options.BareKey rather than allowing it by accident.
//
// Nobody is typing into anything while a gallery covers their view.
func GalleryShortcuts() []Shortcut {
	return []Shortcut{
		{hotkey.Combo{Key: hotkey.KeyLeftArrow}, ActionPrev, GroupBand},
		{hotkey.Combo{Key: hotkey.KeyRightArrow}, ActionNext, GroupBand},
		{hotkey.Combo{Key: hotkey.KeyUpArrow}, ActionUp, ""},
		{hotkey.Combo{Key: hotkey.KeyDownArrow}, ActionDown, ""},
		{hotkey.Combo{Key: hotkey.KeyReturn}, ActionChoose, ""},
		{hotkey.Combo{Key: hotkey.KeyEscape}, ActionGalleryClose, ""},
		{hotkey.Combo{Key: hotkey.KeyDelete}, ActionRemove, ""},
	}
}

// ClaimGallery claims [GalleryShortcuts] with no fallback ladder.
//
// No ladder on purpose: a bare arrow that could not be claimed must stay
// unclaimed rather than becoming ⇧← , which is a selection in every text field
// on the machine.
func ClaimGallery() *Hotkeys {
	return ClaimGlobal(GalleryShortcuts(), &hotkey.Options{
		BareKey: true,
		Ladder:  []hotkey.Modifier{}, // deliberately empty: no neighbour is acceptable
	})
}

// ResumeOnly is the shortcut a resting wait should hold: the one that puts the
// glasses down, which is the one that takes them back up.
//
// ⛔ FROM THE SAME LIST THE SESSION USES, never a second copy. A settings file
// that moves this shortcut has to move both ends of it, and two lists would be
// two answers to one question -- the shape of defect that had a menu row saying
// a key the session had substituted away from.
func ResumeOnly(all []Shortcut) []Shortcut {
	for _, s := range all {
		if s.Does == ActionPause {
			return []Shortcut{s}
		}
	}
	// Nothing bound to it: the menu row is the only way back, and that is a
	// working answer rather than a reason to refuse.
	return nil
}
