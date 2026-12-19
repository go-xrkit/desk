// Copyright (c) the go-xrkit authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause

package desk

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/go-macos/hotkey"
	"github.com/go-macos/hotkey/shortcuts"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/gohcl"
	"github.com/hashicorp/hcl/v2/hclparse"
)

// ErrConfig says a settings file could not be used.
var ErrConfig = errors.New("desk: unusable settings")

// EnvConfig names the environment variable that overrides which file the
// settings are read from. It exists so a test, or a person trying something
// out, can point at a scratch file without touching the real one.
const EnvConfig = "XRDESK_CONFIG"

// ConfigPath reports the file the settings are read from.
//
// That is $XRDESK_CONFIG when it is set, and otherwise desk.hcl under the
// platform's own configuration directory, beside the glasses catalogue:
//
//	~/Library/Application Support/go-xrkit/desk.hcl   (macOS)
//	~/.config/go-xrkit/desk.hcl                       (Linux, or $XDG_CONFIG_HOME)
//	%AppData%\go-xrkit\desk.hcl                       (Windows)
//
// It fails only when the platform cannot say where a person's configuration
// lives, which on a Unix means HOME is unset.
func ConfigPath() (string, error) {
	if path := os.Getenv(EnvConfig); path != "" {
		return path, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("%w: cannot locate the settings: %w", ErrConfig, err)
	}
	return filepath.Join(dir, "go-xrkit", "desk.hcl"), nil
}

// Config is everything a person may set without a Go toolchain.
//
// HCL rather than JSON, for the two reasons a person gives when asked: it takes
// comments, so a file can say WHY a shortcut was moved, and it has a schema, so
// a typo is a diagnostic pointing at a line rather than a field silently left
// at its zero value.
type Config struct {
	// Shortcuts are the system-wide combinations, by action name.
	Shortcuts []ConfigShortcut `hcl:"shortcut,block"`

	// Fallback is what to add, in order, when a combination is already taken.
	// Nil means [DefaultLadder]; an explicitly empty list means do not fall
	// back at all, and report the refusal instead.
	Fallback *[]string `hcl:"fallback"`

	Ribbon  *ConfigRibbon  `hcl:"ribbon,block"`
	Glasses *ConfigGlasses `hcl:"glasses,block"`

	// Places are the applications to put on the band at start-up.
	Places []ConfigPlace `hcl:"place,block"`
}

// ConfigPlace is one `place "Safari" { screen = 2 }` block.
type ConfigPlace struct {
	App    string `hcl:"app,label"`
	Screen int    `hcl:"screen"`
}

// ConfigShortcut is one `shortcut "next" { keys = "..." }` block.
type ConfigShortcut struct {
	Action string `hcl:"action,label"`
	Keys   string `hcl:"keys"`
}

// ConfigRibbon is the `ribbon { }` block.
type ConfigRibbon struct {
	// Screens is how many virtual screens to put on the band. Zero asks for
	// [DefaultScreens].
	Screens *int `hcl:"screens"`

	// Splay is the angle between one screen and the next, in degrees. Nil means
	// [DefaultSplayDeg]; zero is the flat band. See [Plan.SplayDeg].
	Splay *float64 `hcl:"splay"`

	// Wide asks for ONE screen that many pixels across, instead of a ribbon of
	// panel-sized ones. Nil or zero is the ribbon.
	//
	// ⭐ IT EXISTS BECAUSE A SPREADSHEET IS ONE WINDOW. Asked for in those
	// words -- "en deplacement on peut avoir besoin de traiter des fichiers
	// excel tres large" -- and a ribbon does not help: a window lives on ONE
	// display, so six screens of 1920 are six places to put six windows, not
	// one place to put a wide sheet.
	//
	// The band already shows it correctly. Distance is the pixel scale of the
	// band, so at one a 6400-pixel screen occupies 6400 pixels of band of which
	// the view shows 1920 -- ONE SOURCE PIXEL PER PANEL PIXEL, readable, and
	// panned by turning the head. Nothing here scales it down.
	//
	// ⚠ PARTICULAR WIDTHS ARE REFUSED by the window server, on every machine
	// measured: 3840, 4096 and 7680 at every height tried, while 5120 and 6400
	// open. See widthsToTry. A refused width falls back a pixel either side,
	// which is enough for most of them and is said out loud when it happens.
	Wide *int `hcl:"wide"`

	// Curve is the radius a WIDE screen is curved at, as a multiple of the
	// viewing distance: 1 puts every pixel the same distance from the eye, which
	// is what a physical curved monitor does. Nil or zero is flat.
	//
	// ⛔ It touches only screens wider than the panel. See [Plan.Curve].
	Bend *float64 `hcl:"bend"`

	// Distance is how far the band sits from the viewer, as a multiple of the
	// distance at which one screen fills the view. Nil, or anything below one,
	// means one. See [Plan.Distance].
	//
	// It is here as well as on the keyboard because it is a PREFERENCE, not a
	// gesture: somebody who works with three screens in view wants three screens
	// in view every session, and setting it twelve times a day with a shortcut is
	// not a setting, it is a chore.
	Distance *float64 `hcl:"distance"`

	// BadgeSeconds is how long the screen's number stays up after the band
	// moves. Nil means [DefaultBadgeSeconds]; zero turns it off.
	BadgeSeconds *float64 `hcl:"badge_seconds"`

	// Mirror reserves the FIRST ribbon position for this Mac's own screen, and
	// makes one virtual display fewer. Nil means true.
	//
	// Somebody wearing the glasses still has a Mac in front of them, with a menu
	// bar, a Dock and whatever was already open on it. Reaching it should not
	// mean taking the glasses off, and it should not mean knowing a key: it is
	// screen 1, where the band starts.
	Mirror *bool `hcl:"mirror"`

	// Immersive covers the glasses display's own menu bar and Dock. Nil means
	// true.
	//
	// macOS draws a menu bar on EVERY display when Spaces are separate, so the
	// glasses carry one of their own — and being drawn at a level above an
	// ordinary window, it sits on top of the picture. Covering it is the whole
	// point: the desktop being shown has a menu bar of its own already, and two
	// of them was the first thing anyone noticed wearing this.
	//
	// Turn it off if the glasses are the MAIN display, where that bar and the
	// Dock are the real ones rather than a copy on a screen nobody is using.
	Immersive *bool `hcl:"immersive"`

	// FacesMe turns each screen towards the viewer as they look at it, instead
	// of leaving the desk where it is. Nil means true, which is what the desk
	// has always done.
	//
	// ⛔⛔ NO ARRANGEMENT HAS BOTH HALVES OF THIS. Turning the screen you look at
	// square on means MOVING the desk -- the placement before and after are a
	// rotation and a translation apart, a viewer's rotation absorbs the
	// rotation, and nothing absorbs the translation. So the desk steps sideways,
	// 1.3° of view in one frame, each time the gaze crosses a half-way point:
	// "c'est deroutant quand on tourne la tete d'avoir les ecrans qui se replace
	// face a soit d'un coup". Turn it off and the motion is smooth, at the price
	// of seeing the screens off to the side obliquely, as the far monitors of a
	// real desk are. See [Anchoring]; there are two menu rows for it as well.
	FacesMe *bool `hcl:"faces_me"`

	// Dim turns the Mac's own panel OFF while the band is showing a copy of it.
	// Nil means true.
	//
	// It is worth having because of what mirroring is for: screen 1 shows this
	// Mac's desktop, so the desktop is in front of the person twice -- once on
	// the panel they are not looking at and once in the glasses. Turning the
	// panel off saves its backlight and stops a bright rectangle in the corner
	// of the room from competing with what they are wearing.
	//
	// ⚠ AND IT IS A REAL PANEL BEING TURNED OFF. Somebody sharing a room, or
	// working with the glasses pushed up on their forehead, or showing what
	// they are doing to a person beside them, wants the screen to stay lit --
	// and finding out that a program turned their laptop off is the kind of
	// surprise that is worth an option rather than a flag. So it is a setting,
	// in the window, beside the other things the desk does to the machine.
	Dim *bool `hcl:"dim"`
}

// ConfigGlasses is the `glasses { }` block.
type ConfigGlasses struct {
	// Model names which headset to use when several are attached, as the
	// catalogue names it.
	Model *string `hcl:"model"`
}

// DefaultLadder is what is added to a taken combination, in order.
//
// Control before Shift, deliberately. ⌥⌘Space is the Finder's search window on
// a stock macOS, so the gallery always falls back — and ⌃⌥⌘Space is both freer
// on a typical machine and easier to hold than ⌥⇧⌘Space, which puts three
// modifiers under one hand.
//
// The one the library ships, [shortcuts.DefaultLadder], so that every
// application built on go-macos/hotkey falls back the same way.
var DefaultLadder = shortcuts.DefaultLadder()

// LoadConfig reads [ConfigPath]. A file that is not there is not an error: it
// means every default stands.
func LoadConfig() (Config, error) {
	path, err := ConfigPath()
	if err != nil {
		return Config{}, err
	}
	c, err := LoadConfigFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Config{}, nil
	}
	return c, err
}

// LoadConfigFile reads one settings file.
func LoadConfigFile(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var c Config
	p := hclparse.NewParser()
	f, diags := p.ParseHCL(data, path)
	if !diags.HasErrors() {
		diags = append(diags, gohcl.DecodeBody(f.Body, nil, &c)...)
	}
	if diags.HasErrors() {
		return Config{}, fmt.Errorf("%w: %s", ErrConfig, diagnostics(p, diags))
	}
	if err := c.check(); err != nil {
		return Config{}, err
	}
	return c, nil
}

// check refuses a file that parses and still cannot be used.
func (c Config) check() error {
	seen := map[string]bool{}
	for _, s := range c.Shortcuts {
		if _, ok := actionByName(s.Action); !ok {
			return fmt.Errorf("%w: %q is not an action; the ones there are: %s",
				ErrConfig, s.Action, actionNames())
		}
		if seen[s.Action] {
			return fmt.Errorf("%w: %q is given twice", ErrConfig, s.Action)
		}
		seen[s.Action] = true
		if _, err := hotkey.ParseCombo(s.Keys); err != nil {
			return fmt.Errorf("%w: shortcut %q: %w", ErrConfig, s.Action, err)
		}
	}
	if c.Fallback != nil {
		for _, m := range *c.Fallback {
			if _, err := hotkey.ParseModifier(m); err != nil {
				return fmt.Errorf("%w: fallback: %w", ErrConfig, err)
			}
		}
	}
	if c.Ribbon != nil && c.Ribbon.Splay != nil && *c.Ribbon.Splay > MaxSplayDeg {
		return fmt.Errorf("%w: ribbon splay = %g, and %g is the widest angle between "+
			"neighbours", ErrConfig, *c.Ribbon.Splay, MaxSplayDeg)
	}
	if c.Ribbon != nil && c.Ribbon.Distance != nil && *c.Ribbon.Distance > MaxDistance {
		// Named, not clamped, for the same reason the screen count is: a person
		// who wrote a number expects it to mean something, and quietly running at
		// four because they asked for forty is worse than saying so.
		return fmt.Errorf("%w: ribbon distance = %g, and %g is the furthest a band goes",
			ErrConfig, *c.Ribbon.Distance, MaxDistance)
	}
	if c.Ribbon != nil && c.Ribbon.BadgeSeconds != nil && *c.Ribbon.BadgeSeconds < 0 {
		return fmt.Errorf("%w: badge_seconds = %g", ErrConfig, *c.Ribbon.BadgeSeconds)
	}
	if c.Ribbon != nil && c.Ribbon.Screens != nil && *c.Ribbon.Screens < 0 {
		return fmt.Errorf("%w: ribbon screens = %d", ErrConfig, *c.Ribbon.Screens)
	}
	// Named, not clamped. A person who wrote a number in this file expects it to
	// mean something, and silently running six screens because they asked for
	// sixty is worse than saying so -- the ceiling is arbitrary, so it has to be
	// stated wherever it bites.
	if c.Ribbon != nil && c.Ribbon.Screens != nil && *c.Ribbon.Screens > MaxScreens {
		return fmt.Errorf("%w: ribbon screens = %d, and %d is the most a desk carries",
			ErrConfig, *c.Ribbon.Screens, MaxScreens)
	}
	for _, p := range c.Places {
		if strings.TrimSpace(p.App) == "" {
			return fmt.Errorf("%w: a place with no application to put there", ErrConfig)
		}
		if p.Screen < 1 {
			return fmt.Errorf("%w: place %q on screen %d; screens are counted from 1",
				ErrConfig, p.App, p.Screen)
		}
	}
	return nil
}

// ShortcutsOr returns the configured shortcuts, falling back to base for any
// action the file does not mention.
//
// A settings file that names one shortcut must not silently drop the other
// two: a person moving the gallery key is not asking to lose the arrows.
func (c Config) ShortcutsOr(base []Shortcut) []Shortcut {
	out := append([]Shortcut(nil), base...)
	for _, s := range c.Shortcuts {
		a, _ := actionByName(s.Action)
		combo, _ := hotkey.ParseCombo(s.Keys) // check() has already refused a bad one
		replaced := false
		for i := range out {
			if out[i].Does == a {
				out[i].Want, replaced = combo, true
				break
			}
		}
		if !replaced {
			out = append(out, Shortcut{Want: combo, Does: a})
		}
	}
	return out
}

// Ladder returns the fallback ladder this configuration asks for.
//
// A file with no `fallback` gets [DefaultLadder]. A file with `fallback = []`
// gets no fallback at all, which is a real thing to want: it says "give me the
// combination I asked for or tell me you could not".
func (c Config) Ladder() []hotkey.Modifier {
	if c.Fallback == nil {
		return DefaultLadder
	}
	out := make([]hotkey.Modifier, 0, len(*c.Fallback))
	for _, s := range *c.Fallback {
		m, _ := hotkey.ParseModifier(s) // check() has already refused a bad one
		out = append(out, m)
	}
	return out
}

// HotkeyOptions is what [ClaimGlobal] should be given for this configuration.
//
// ⛔ OnThisKeyboard, ALWAYS. A key name in a settings file is the LEGEND a
// person reads off the key in front of them, and a hotkey.Key is a virtual key
// code -- a POSITION, named after the ANSI legend for that position. On a
// French Mac the position called Equal prints "-", and "=" is over on the
// position called Slash. So `shortcut "fit" { keys = "ctrl+alt+cmd+Equal" }`
// claimed the key printed "-": the shortcut was granted, it fired, and pressing
// the key printed "=" reached nothing at all. Every check said it was granted,
// because it was. "le raccourci du fit ne fonctionne pas."
//
// A desk shortcut is always the legend and never the position: there is no
// shape-under-the-hand here, only keys a person is told about in a menu.
func (c Config) HotkeyOptions() *hotkey.Options {
	return &hotkey.Options{Ladder: c.Ladder(), OnThisKeyboard: true}
}

// Screens is how many screens to put on the ribbon, or 0 for as many as fit.
func (c Config) Screens() int {
	if c.Ribbon == nil || c.Ribbon.Screens == nil {
		return 0
	}
	return *c.Ribbon.Screens
}

// Distance is how far the band sits from the viewer, or 1 when the settings do
// not say. See [Plan.Distance].
func (c Config) Distance() float64 {
	if c.Ribbon == nil || c.Ribbon.Distance == nil || *c.Ribbon.Distance < 1 {
		return 1
	}
	return *c.Ribbon.Distance
}

// SplayDeg is the angle between one screen and the next, in the convention
// [NewPlan] reads: NEGATIVE is the flat band, ZERO is nobody saying, and
// anything else is the angle asked for. See [Plan.SplayDeg].
//
// ⛔⛔ THE TWO CONVENTIONS USED TO COLLIDE ON THE SAME NUMBER. This returned zero
// for "the file says flat" while NewPlan reads zero as "nobody said", so the
// caller translated one into the other by hand. And it returned DefaultSplayDeg
// for the absence, which meant the plan was handed a number and never got to
// derive one -- so a desk whose settings said nothing about curvature got twenty
// degrees, at which the neighbouring screens miss facing the viewer by 28.3°.
// Measured, and then LOOKED AT, on a synthetic render: the fold between two
// screens came out lopsided instead of a symmetric V. See [Plan.FacingSplayDeg].
//
// A zero in the file is still honoured as the flat band -- a real choice, not an
// absence -- it simply comes back as -1, which is what flat is called on the
// other side of the seam.
func (c Config) SplayDeg() float64 {
	if c.Ribbon == nil || c.Ribbon.Splay == nil {
		return 0 // nobody said; the plan derives it from its own optics
	}
	if *c.Ribbon.Splay <= 0 {
		return -1 // the file asked for the flat band
	}
	return *c.Ribbon.Splay
}

// Model is the headset this configuration prefers when several are attached,
// or "" when it does not care.
func (c Config) Model() string {
	if c.Glasses == nil || c.Glasses.Model == nil {
		return ""
	}
	return *c.Glasses.Model
}

// actionNames lists the action names a settings file may use.
func actionNames() string {
	out := make([]string, 0, len(configActions))
	for name := range configActions {
		out = append(out, name)
	}
	sort.Strings(out)
	return strings.Join(out, " ")
}

// configActions are the actions a shortcut may be bound to.
//
// The rule is: anything the desk CLAIMS SYSTEM-WIDE can be moved. A key taken
// from the whole machine is a key taken from whatever the person was using, so
// whoever it inconveniences must be able to put it somewhere else — and the
// default layout is a choice, not a law.
//
// Two are deliberately not here. Fullscreen is a key in the window rather than
// a global one. Quit stays where it is because it is the way OUT: the desk
// covers a display entirely, and a combination rebound to something
// unreachable would be a room with the handle moved. The menu bar still has
// it, but a person wearing glasses cannot see the menu bar.
var configActions = map[string]Action{
	"previous":      ActionPrev,
	"next":          ActionNext,
	"gallery":       ActionGallery,
	"gallery-open":  ActionGalleryOpen,
	"gallery-close": ActionGalleryClose,
	"choose":        ActionChoose,
	"cycle":         ActionCycle,
	// ⭐ MOVABLE BECAUSE IT IS CLAIMED SYSTEM-WIDE. A shortcut that cannot be
	// remapped is one somebody is stuck with when it collides, and they cannot
	// even see the menu bar to find out why -- which is what the test that
	// caught this omission exists to say.
	"recentre": ActionRecenter,
	// A picture of what the glasses are showing, at a moment the wearer chooses.
	"capture": ActionCapture,
	// And the other picture: the room, through the headset's own camera. Two
	// names because they are two instruments, which is the whole reason the two
	// menu rows were renamed.
	"photo": ActionPhoto,
	// The 2D/3D switch. One name, like the one key: it toggles.
	"3d": ActionStereo3D,
	// What the desk shows, and how far away.
	"apps":      ActionApps,
	"apps-open": ActionAppsOpen,
	"further":   ActionFurther,
	"closer":    ActionCloser,
	"fit":       ActionFit,
	// The headset's own settings. Named after what they do to the glasses and
	// not after the keys they sit on, because a settings file that says "f1"
	// would be a file nobody could move.
	"dimmer":   ActionDimmer,
	"brighter": ActionBrighter,
	"mute":     ActionMute,
	"quieter":  ActionQuieter,
	"louder":   ActionLouder,
	// The glasses down and back up, on one name because it is one switch.
	"glasses": ActionPause,
	// The microphone in use, not the headset's: see [ActionMic].
	"mic": ActionMic,
	// The room on a ribbon screen: see [ActionPassthrough].
	"room":    ActionPassthrough,
	"flatter": ActionFlatter,
	"rounder": ActionRounder,
	"point":   ActionPoint,
	// And the way back out. Named rather than folded into "point" with a
	// direction, because a settings file names GESTURES and "bring the pointer
	// here" and "put it back where I can see it" are two of them.
	"point-home": ActionPointHome,
	// Following the viewer's own head, which is this Mac's camera rather than
	// the headset's tracking: the three "anchor" names below are the glasses.
	"follow-head": ActionFollowHead,
	"spread":      ActionSpread,
	"remove":      ActionRemove,
	"settings":    ActionSettings,
	// One name per screen, so a settings file can move them. Nine, because
	// MaxScreens is nine.
	"screen-1": ActionScreen1,
	"screen-2": ActionScreen2,
	"screen-3": ActionScreen3,
	"screen-4": ActionScreen4,
	"screen-5": ActionScreen5,
	"screen-6": ActionScreen6,
	"screen-7": ActionScreen7,
	"screen-8": ActionScreen8,
	"screen-9": ActionScreen9,
}

func actionByName(name string) (Action, bool) {
	a, ok := configActions[name]
	return a, ok
}

// diagnostics renders HCL's own complaint, which names the file and the line.
func diagnostics(p *hclparse.Parser, diags hcl.Diagnostics) string {
	var b strings.Builder
	w := hcl.NewDiagnosticTextWriter(&b, p.Files(), 78, false)
	_ = w.WriteDiagnostics(diags)
	return strings.TrimSpace(b.String())
}

// Placements are the applications to put on the band, in the order written.
func (c Config) Placements() []Placement {
	if len(c.Places) == 0 {
		return nil
	}
	out := make([]Placement, len(c.Places))
	for i, p := range c.Places {
		out[i] = Placement{App: p.App, Pos: p.Screen}
	}
	return out
}

// Immersive reports whether to cover the glasses display's own menu bar and
// Dock. A file that does not say asks for it.
func (c Config) Immersive() bool {
	if c.Ribbon == nil || c.Ribbon.Immersive == nil {
		return true
	}
	return *c.Ribbon.Immersive
}

// Dim reports whether the Mac's own panel is turned off while the band shows a
// copy of it. A file that does not say asks for true, which is what the desk
// did before it could be said.
func (c Config) Dim() bool {
	if c.Ribbon == nil || c.Ribbon.Dim == nil {
		return true
	}
	return *c.Ribbon.Dim
}

// BadgeSeconds is how long the screen's number stays up after the band moves.
// A file that does not say asks for [DefaultBadgeSeconds]; zero turns it off.
func (c Config) BadgeSeconds() float64 {
	if c.Ribbon == nil || c.Ribbon.BadgeSeconds == nil {
		return DefaultBadgeSeconds
	}
	return *c.Ribbon.BadgeSeconds
}

// Mirror says whether the first ribbon position shows this Mac's own screen.
// A file that does not say asks for it.
func (c Config) Mirror() bool {
	if c.Ribbon == nil || c.Ribbon.Mirror == nil {
		return true
	}
	return *c.Ribbon.Mirror
}

// Anchoring says what the chain should do when the gaze moves. Nothing said
// leaves it as it has always been: each screen turns towards the viewer.
func (c Config) Anchoring() Anchoring {
	if c.Ribbon == nil || c.Ribbon.FacesMe == nil || *c.Ribbon.FacesMe {
		return AnchorOnGaze
	}
	return AnchorFixed
}

// Wide is how many pixels across the single wide screen should be, or 0 for
// the ordinary ribbon.
//
// ⛔ A NEGATIVE WIDTH IS THE RIBBON, not an error and not an absolute value.
// This is read from a file a person edits by hand, and the settings that came
// before it all answer a nonsense value with the default rather than refusing
// to start a desk over a typo.
func (c Config) Wide() int {
	if c.Ribbon == nil || c.Ribbon.Wide == nil || *c.Ribbon.Wide <= 0 {
		return 0
	}
	return *c.Ribbon.Wide
}

// WidePlan is the plan with its single wide screen applied, or the plan
// unchanged when no width was asked for.
//
// ⚠ IT WIDENS SCREEN ZERO AND COUNTS NOTHING. Asking for ONE screen is the
// caller's job, and the command does it -- a spreadsheet is one window and a
// window lives on one display, so a wide screen beside a ribbon of ordinary
// ones is not what was asked for. Enforcing it here was tempting and wrong: a
// plan's count is fixed when it is built, so this could only have SILENTLY
// ignored a caller that wanted both, which is worse than letting it happen.
//
// ⚠ It does not second-guess the WINDOW SERVER. That one refuses particular
// widths whatever they are (3840, 4096 and 7680 on every machine measured), and
// Provide answers a refusal by trying a pixel either side and saying so. A
// ceiling invented here would refuse sizes that machine would have granted.
//
// ⛔⛔ BUT IT DOES HOLD THE NUMBER TO THE BAND'S OWN SHAPE, because the
// alternative turned out to be losing it in silence. [Plan.WithScreenWidth]
// refuses a width outside the aspect range and a refusal there means "no width
// of its own" -- so `-wide 9000` on a 1080-high band came back as an ORDINARY
// 1920 screen, and the bend went with it, since [Plan.Bend] is flat unless the
// screen is wider than the band. Measured, ScreenH 1080, ceiling 8640: 8192 gave
// 111 facets and 9000 gave 1. The person had asked for a wide curved screen and
// got a plain one, with nothing said.
//
// ⭐ CLAMPED, NOT REFUSED, which is the choice [NewPlan] already makes for
// MaxScreens: the nearest shape the band can hold beats both the silent
// discard and an outright error, and [Plan.WidthLimits] lets whoever read the
// number say so to the person who typed it.
// ⭐ AND IT WIDENS EVERY SCREEN ON THE BAND, not just the first. It used to do
// one, because wide mode was one screen -- a decision taken on "en mode ecran
// large on ne veux que un ecran, la j'en vois plusieurs", where the screen in
// excess was the Mac's MIRROR beside the wide one rather than a second wide one.
// Asked for since, once the keyboard and the head had each found their job:
// "moi je verrais bien 3 ecrans large qu'on peut faire defiler".
//
// ⚠ Which is not a reversal of that report. A mirror beside a wide screen is a
// band again, and a band is what wide mode exists to stop being; three wide
// screens are a desk of wide screens. The mirror stays off either way -- see
// where it is read.
func WidePlan(p Plan, wide int) Plan {
	if wide <= 0 {
		return p
	}
	lo, hi := p.WidthLimits()
	if wide < lo {
		wide = lo
	}
	if wide > hi {
		wide = hi
	}
	for i := range p.Count() {
		p = p.WithScreenWidth(i, wide)
	}
	return p
}

// Curve is the radius a wide screen is curved at, or [FlatBend].
func (c Config) Bend() float64 {
	if c.Ribbon == nil || c.Ribbon.Bend == nil || *c.Ribbon.Bend <= FlatBend {
		return FlatBend
	}
	return *c.Ribbon.Bend
}

// BendChosen is the radius a wide screen is curved at and whether anybody chose
// it, so that "nobody said" can be told from "flat was asked for".
//
// ⛔⛔ [Config.Bend] CANNOT TELL THEM APART, and [FlatBend]'s own doc says why
// that matters: it is a NAME rather than a magic zero because "a person reading
// `curve = 0` in a settings file has no way to tell flat from unset". The
// function underneath answers FlatBend for both, so the command could not
// default a wide screen to anything.
//
// ⭐ AND THE DEFAULT WAS WRONG, reported from inside the glasses: "l'ecran plat
// de 6400 sans courbure n'est franchement pas utilisable aux bors, c'est trop
// loin". The geometry agrees exactly. A flat plane keeps its edges further from
// the eye than its middle, and a rectilinear projection then draws them smaller:
//
//	screen            edge distance   seen at   scale at the edge
//	1920, 1 view              1.11x       26°                 81%
//	3840, 2 views             1.39x       44°                 52%
//	6400, 3.33 views          1.90x       58°                 28%
//	8640, 4.5 views           2.39x       65°                 17%
//
// Which is why "the desk's screens are flat" was right for its own case and
// wrong for this one. At one view the penalty is 81% and nobody notices -- that
// is the judgement made on 2026-08-26, and it stands. At 3.33 views the edge is
// nearly twice as far away and drawn at 28%, and a person cannot read it.
//
// ⚠ IT STILL ONLY REACHES A WIDE SCREEN. [Plan.Bend] is flat unless a screen is
// wider than the band, so handing the plan [DefaultBend] curves the spreadsheet
// and leaves every ordinary screen exactly as it was. The doctrine is untouched:
// a screen the size of the view is still flat, and `-bend 0` still asks for a
// flat wide one.
//
// ⭐ AND THE GATE IS PER SCREEN, which is what keeps this out of the trap the
// head-tracking notice fell into: the plan's bend can be set before any capture
// has arrived, because the decision of whether it APPLIES is taken later, from
// each screen's own width.
func (c Config) BendChosen() (float64, bool) {
	if c.Ribbon == nil || c.Ribbon.Bend == nil {
		return 0, false
	}
	if *c.Ribbon.Bend <= FlatBend {
		return FlatBend, true
	}
	return *c.Ribbon.Bend, true
}
