package sdk

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
)

// PlayerSpecSchemaVersion is the newest Player Spec schema this SDK
// validates (ADR-0246). A spec that declares a newer schemaVersion is ignored
// with a warning rather than rejected, so an older host never misrenders it.
const PlayerSpecSchemaVersion = 1

// PlayerSpec is one plugin-declared player presentation (ADR-0246) in the
// declared form of the core-owned contract
// contracts/player-spec/v1/schema.json. Only SchemaVersion and ID are
// required; every other field is optional and an absent field inherits from
// the preset named by Extends (or from the stream-shape preset when Extends
// is empty). Pointer and nil-slice fields distinguish "absent, inherit" from
// an explicit value: a non-nil empty slice is declared as [] and replaces the
// inherited list.
//
// Every value is a closed shape-named vocabulary: see PlayerSpecControls,
// PlayerSpecTabs and the other PlayerSpec* accessors. ValidateBundle rejects
// a bundle whose specs break the contract with a *PlayerSpecError.
//
// A PlayerSpec decoded from JSON that its typed fields cannot represent
// exactly (an unknown key, a mistyped value, a newer schemaVersion) keeps the
// declared bytes, so validation reports what was declared and a newer spec
// round-trips unchanged. Changing the typed fields of such a value does not
// change its JSON; build a new PlayerSpec instead.
type PlayerSpec struct {
	SchemaVersion int    `json:"schemaVersion,omitempty"`
	ID            string `json:"id,omitempty"`
	// AppliesTo selects the plays the spec presents, by the plugin's own
	// EntityKinds names and MediaClasses. Absent selects every play.
	AppliesTo *PlayerSpecAppliesTo `json:"appliesTo,omitempty"`
	// Extends names the preset this spec inherits (PlayerSpecPresets).
	Extends string `json:"extends,omitempty"`
	// RequiredCapabilities lists PlayerSpecCapabilityIDs a client must render
	// to play at all; each must be used by the spec.
	RequiredCapabilities []string                   `json:"requiredCapabilities,omitzero"`
	Stage                string                     `json:"stage,omitempty"`
	AudioStage           *PlayerSpecAudioStage      `json:"audioStage,omitempty"`
	Transport            *PlayerSpecTransport       `json:"transport,omitempty"`
	Skip                 *PlayerSpecSkip            `json:"skip,omitempty"`
	Inputs               *PlayerSpecInputs          `json:"inputs,omitempty"`
	Sheet                *PlayerSpecSheet           `json:"sheet,omitempty"`
	PlaybackOptions      *PlayerSpecPlaybackOptions `json:"playbackOptions,omitempty"`
	Queue                *PlayerSpecQueue           `json:"queue,omitempty"`
	Markers              *PlayerSpecMarkers         `json:"markers,omitempty"`
	// More lists overflow-menu entries: PlayerSpecHostMoreActions, or
	// "action:<id>" naming one of the bundle's own Actions (at most 4).
	More []string `json:"more,omitzero"`

	// declared holds the decoded bytes when the typed fields above cannot
	// represent them exactly; nil otherwise.
	declared json.RawMessage
}

// PlayerSpecAppliesTo is a spec's selector.
type PlayerSpecAppliesTo struct {
	EntityKinds  []string `json:"entityKinds,omitzero"`
	MediaClasses []string `json:"mediaClasses,omitzero"`
}

// PlayerSpecAudioStage configures the audio-only stage.
type PlayerSpecAudioStage struct {
	ArtworkSlot  string `json:"artworkSlot,omitempty"`
	SubtitleLine string `json:"subtitleLine,omitempty"`
}

// PlayerSpecTransport holds the ordered transport control rows. The host
// adds play-pause to the primary row when it is missing.
type PlayerSpecTransport struct {
	Primary   []string `json:"primary,omitzero"`
	Secondary []string `json:"secondary,omitzero"`
}

// PlayerSpecSkip holds skip intervals in whole seconds.
type PlayerSpecSkip struct {
	Back    *int `json:"back,omitempty"`
	Forward *int `json:"forward,omitempty"`
}

// PlayerSpecInputs maps directional, next/previous and system-skip input.
type PlayerSpecInputs struct {
	Horizontal   string `json:"horizontal,omitempty"`
	NextPrevious string `json:"nextPrevious,omitempty"`
	Vertical     string `json:"vertical,omitempty"`
	SystemSkip   string `json:"systemSkip,omitempty"`
}

// PlayerSpecSheet lists the info sheet's tabs in order.
type PlayerSpecSheet struct {
	Tabs []PlayerSpecSheetTab `json:"tabs,omitzero"`
}

// PlayerSpecSheetTab is one info sheet tab. An empty When means "always".
type PlayerSpecSheetTab struct {
	Tab  string `json:"tab"`
	When string `json:"when,omitempty"`
}

// PlayerSpecPlaybackOptions declares which playback options the player offers.
type PlayerSpecPlaybackOptions struct {
	Speed       *PlayerSpecSpeedOption      `json:"speed,omitempty"`
	SleepTimer  *PlayerSpecSleepTimerOption `json:"sleep-timer,omitempty"`
	TrimSilence *PlayerSpecOption           `json:"trim-silence,omitempty"`
	KeyTempo    *PlayerSpecOption           `json:"key-tempo,omitempty"`
	Quality     *PlayerSpecConditionalOffer `json:"quality,omitempty"`
	Version     *PlayerSpecConditionalOffer `json:"version,omitempty"`
}

// PlayerSpecSpeedOption configures playback speed.
type PlayerSpecSpeedOption struct {
	Offered  *bool     `json:"offered,omitempty"`
	Steps    []float64 `json:"steps,omitzero"`
	Default  *float64  `json:"default,omitempty"`
	Remember string    `json:"remember,omitempty"`
}

// PlayerSpecSleepTimerOption configures the sleep timer.
type PlayerSpecSleepTimerOption struct {
	Offered        *bool `json:"offered,omitempty"`
	PresetsMinutes []int `json:"presetsMinutes,omitzero"`
	EndOfItem      *bool `json:"endOfItem,omitempty"`
	EndOfChapter   *bool `json:"endOfChapter,omitempty"`
}

// PlayerSpecOption is an option with only an offered flag.
type PlayerSpecOption struct {
	Offered *bool `json:"offered,omitempty"`
}

// PlayerSpecConditionalOffer is an option the host offers only when a
// stream fact holds: quality takes PlayerSpecOfferWhenVideo and version
// PlayerSpecOfferWhenMultiple. Neither may be offered unconditionally.
type PlayerSpecConditionalOffer struct {
	Offered *PlayerSpecOfferCondition `json:"offered,omitempty"`
}

// PlayerSpecOfferCondition is a conditional offer. The zero value,
// PlayerSpecOfferNever, serializes as false.
type PlayerSpecOfferCondition string

// Conditional offer values.
const (
	PlayerSpecOfferNever        PlayerSpecOfferCondition = ""
	PlayerSpecOfferWhenVideo    PlayerSpecOfferCondition = "when-video"
	PlayerSpecOfferWhenMultiple PlayerSpecOfferCondition = "when-multiple"
)

var errPlayerSpecOffer = errors.New("player spec conditional offer must be a string or false")

// MarshalJSON encodes PlayerSpecOfferNever as false and any other value as
// its string.
func (c PlayerSpecOfferCondition) MarshalJSON() ([]byte, error) {
	if c == PlayerSpecOfferNever {
		return []byte("false"), nil
	}
	return json.Marshal(string(c))
}

// UnmarshalJSON accepts false or a string.
func (c *PlayerSpecOfferCondition) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*c = PlayerSpecOfferCondition(s)
		return nil
	}
	var b bool
	if err := json.Unmarshal(data, &b); err == nil && !b {
		*c = PlayerSpecOfferNever
		return nil
	}
	return errPlayerSpecOffer
}

// PlayerSpecQueue configures up-next and post-play.
type PlayerSpecQueue struct {
	UpNext           string `json:"upNext,omitempty"`
	AutoplayNext     *bool  `json:"autoplayNext,omitempty"`
	PostPlay         string `json:"postPlay,omitempty"`
	CountdownSeconds *int   `json:"countdownSeconds,omitempty"`
}

// PlayerSpecMarkers gives the affordance for each Marker segment kind.
type PlayerSpecMarkers struct {
	Intro   string `json:"intro,omitempty"`
	Recap   string `json:"recap,omitempty"`
	Credits string `json:"credits,omitempty"`
	Ad      string `json:"ad,omitempty"`
}

// playerSpecFields is PlayerSpec without its methods, for the codec.
type playerSpecFields PlayerSpec

// MarshalJSON encodes the declared form. A value decoded from JSON its typed
// fields cannot represent re-encodes the declared bytes unchanged.
func (s PlayerSpec) MarshalJSON() ([]byte, error) {
	if s.declared != nil {
		return slices.Clone(s.declared), nil
	}
	return json.Marshal(playerSpecFields(s))
}

// UnmarshalJSON decodes the declared form. It never fails on contract
// violations: those are ValidateBundle's to report, by name. It fails only
// on malformed JSON.
func (s *PlayerSpec) UnmarshalJSON(data []byte) error {
	if !json.Valid(data) {
		return errors.New("player spec: invalid JSON")
	}
	var fields playerSpecFields
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&fields); err != nil || !sameJSON(data, fields) {
		*s = PlayerSpec{declared: slices.Clone(data)}
		var known struct {
			SchemaVersion json.RawMessage `json:"schemaVersion"`
			ID            json.RawMessage `json:"id"`
		}
		if json.Unmarshal(data, &known) == nil {
			_ = json.Unmarshal(known.SchemaVersion, &s.SchemaVersion)
			_ = json.Unmarshal(known.ID, &s.ID)
		}
		return nil
	}
	*s = PlayerSpec(fields)
	return nil
}

// sameJSON reports whether re-encoding fields yields the same JSON value as
// data, so a lossy typed decode (an empty string, a missing required key,
// null) keeps the declared bytes for validation.
func sameJSON(data []byte, fields playerSpecFields) bool {
	encoded, err := json.Marshal(fields)
	if err != nil {
		return false
	}
	var want, got any
	if json.Unmarshal(data, &want) != nil || json.Unmarshal(encoded, &got) != nil {
		return false
	}
	return reflect.DeepEqual(want, got)
}

const (
	playerSpecNone         = "none"
	playerSpecActionPrefix = "action:"
	playerSpecPlayPause    = "play-pause"
)

var (
	playerSpecStages   = []string{"video", "audio", "auto"}
	playerSpecControls = []string{
		"play-pause", "skip-back", "skip-forward", "previous-item", "next-item",
		"previous-chapter", "next-chapter", "restart", "live-edge", "speed",
		"sleep-timer", "chapters", "up-next", "lyrics", "visualizer",
		"favorite", "audio-subtitles", "key-tempo", "info", "more",
	}
	playerSpecHorizontal   = []string{"scrub", "skip-interval", "skip-interval-scrubber", "item", "chapter", playerSpecNone}
	playerSpecNextPrevious = []string{"item", "chapter", "skip-interval"}
	playerSpecVertical     = []string{"default", "queue", playerSpecNone}
	playerSpecSystemSkip   = []string{"interval", "track"}
	playerSpecTabs         = []string{"info", "tech", "chapters", "items", "audio", "subtitles", "playback", "lyrics", "queue"}
	playerSpecWhens        = []string{
		"always", "has-chapters", "has-items", "has-video", "has-multiple-audio",
		"has-subtitles", "has-lyrics", "has-multiple-versions",
	}
	playerSpecOptions          = []string{"speed", "sleep-timer", "trim-silence", "key-tempo", "quality", "version"}
	playerSpecSubtitleLines    = []string{"container", "artist", playerSpecNone}
	playerSpecUpNext           = []string{"container-order", "queue", playerSpecNone}
	playerSpecPostPlay         = []string{"next-card", "countdown", "return", playerSpecNone}
	playerSpecMarkerBehaviours = []string{"offer-skip", "auto-skip", "offer-next", playerSpecNone}
	playerSpecSegmentKinds     = []string{"intro", "recap", "credits", "ad"}
	playerSpecHostMore         = []string{"mark-played", "go-to-container", "share", "add-to-playlist", "download"}
	playerSpecSpeedRemember    = []string{playerSpecNone, "per-item", "per-container", "global"}
	playerSpecPresets          = []string{"video", "audio-track", "audio-long-form", "live"}
	// Guaranteed surfaces every client renders; they never need a capability.
	playerSpecGuaranteedControls = []string{"play-pause", "audio-subtitles"}
	playerSpecGuaranteedTabs     = []string{"info", "audio", "subtitles"}
)

// PlayerSpecStages returns the stage vocabulary: video, audio, auto.
func PlayerSpecStages() []string { return copySlice(playerSpecStages) }

// PlayerSpecControls returns the transport control vocabulary.
func PlayerSpecControls() []string { return copySlice(playerSpecControls) }

// PlayerSpecHorizontalInputs returns the inputs.horizontal vocabulary.
func PlayerSpecHorizontalInputs() []string { return copySlice(playerSpecHorizontal) }

// PlayerSpecNextPreviousInputs returns the inputs.nextPrevious vocabulary.
func PlayerSpecNextPreviousInputs() []string { return copySlice(playerSpecNextPrevious) }

// PlayerSpecVerticalInputs returns the inputs.vertical vocabulary.
func PlayerSpecVerticalInputs() []string { return copySlice(playerSpecVertical) }

// PlayerSpecSystemSkipInputs returns the inputs.systemSkip vocabulary.
func PlayerSpecSystemSkipInputs() []string { return copySlice(playerSpecSystemSkip) }

// PlayerSpecTabs returns the info sheet tab vocabulary.
func PlayerSpecTabs() []string { return copySlice(playerSpecTabs) }

// PlayerSpecTabConditions returns the sheet tab "when" vocabulary.
func PlayerSpecTabConditions() []string { return copySlice(playerSpecWhens) }

// PlayerSpecOptions returns the playbackOptions keys.
func PlayerSpecOptions() []string { return copySlice(playerSpecOptions) }

// PlayerSpecArtworkSlots returns the audioStage.artworkSlot vocabulary:
// ArtworkSlots plus "none".
func PlayerSpecArtworkSlots() []string { return append(ArtworkSlots(), playerSpecNone) }

// PlayerSpecSubtitleLines returns the audioStage.subtitleLine vocabulary.
func PlayerSpecSubtitleLines() []string { return copySlice(playerSpecSubtitleLines) }

// PlayerSpecUpNextModes returns the queue.upNext vocabulary.
func PlayerSpecUpNextModes() []string { return copySlice(playerSpecUpNext) }

// PlayerSpecPostPlayModes returns the queue.postPlay vocabulary.
func PlayerSpecPostPlayModes() []string { return copySlice(playerSpecPostPlay) }

// PlayerSpecMarkerBehaviours returns the markers.* vocabulary.
func PlayerSpecMarkerBehaviours() []string { return copySlice(playerSpecMarkerBehaviours) }

// PlayerSpecSegmentKinds returns the Marker segment kinds markers keys on.
func PlayerSpecSegmentKinds() []string { return copySlice(playerSpecSegmentKinds) }

// PlayerSpecHostMoreActions returns the host actions `more` may list. A
// plugin Action is listed as "action:<id>" instead.
func PlayerSpecHostMoreActions() []string { return copySlice(playerSpecHostMore) }

// PlayerSpecSpeedRemember returns the playbackOptions.speed.remember
// vocabulary.
func PlayerSpecSpeedRemember() []string { return copySlice(playerSpecSpeedRemember) }

// PlayerSpecPresets returns the host preset names Extends may name.
func PlayerSpecPresets() []string { return copySlice(playerSpecPresets) }
