package text

import (
	"strings"
	"sync"
	"sync/atomic"
)

// familyFeatures are the OpenType features each family's text has unless
// its style sets them otherwise (SetFamilyFeatures), by lowercase family.
var familyFeatures sync.Map

// SetFamilyFeatures gives every text in family the OpenType features of
// list, as Style.Features takes them ("cv11, ss01"): an app's house
// alternates. A style's own features apply after them. Call it before
// text is laid out in the family: fonts already made keep what they had.
// Core Text only; elsewhere it changes nothing.
func SetFamilyFeatures(family, list string) {
	familyFeatures.Store(strings.ToLower(strings.TrimSpace(family)), list)
}

// familyFeaturesOf is what SetFamilyFeatures gave family, "" for none.
func familyFeaturesOf(family string) string {
	v, _ := familyFeatures.Load(strings.ToLower(strings.TrimSpace(family)))
	s, _ := v.(string)
	return s
}

// noSmoothing turns font smoothing off whatever the user's setting
// (SetSmoothing).
var noSmoothing atomic.Bool

// SetSmoothing turns font smoothing off for the app's text when on is
// false: glyphs draw at their outlines, thinner and lighter, as a browser's
// -webkit-font-smoothing: antialiased. True leaves it to the user's
// setting. Call it before text is drawn: fonts already made keep theirs.
// Core Text only; elsewhere it changes nothing.
func SetSmoothing(on bool) { noSmoothing.Store(!on) }
