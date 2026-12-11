package sdk

var sectionKinds = []string{"hero", "shelf", "grid", "list", "info", "filter-bar", "playback-affordances"}

// SectionKinds returns the fixed Section vocabulary: compiled
// client primitives, parameterized by card style, artwork slot, label, source.
func SectionKinds() []string { return copySlice(sectionKinds) }

var gridProgressFilters = []string{"any", "not-started", "in-progress", "finished"}

// GridProgressFilters returns the playback progress filters a grid can select.
// "any" includes all progress states.
func GridProgressFilters() []string { return copySlice(gridProgressFilters) }

var gridSortKeys = []string{
	"title", "year", "added", "duration", "last-watched", "random",
	"rating", "release-date", "audience-score", "plays",
	"person-relation", "ordered-container-position", "recently-added", "recently-played",
}

// GridSortKeys returns the fixed sort keys a grid can declare.
func GridSortKeys() []string { return copySlice(gridSortKeys) }

var playbackAffordances = []string{"resume", "direct-play", "airplay"}

// PlaybackAffordances returns the fixed playback-affordances Section
// vocabulary. Clients derive the actual enabled/disabled state from
// playbackInfo.
func PlaybackAffordances() []string { return copySlice(playbackAffordances) }

var layoutRoles = []string{"browse", "detail"}

// LayoutRoles returns the fixed Layout role vocabulary, named by shape, never
// domain: "browse" is the home Layout plugin-bound Libraries open on (exactly
// one per bundle); "detail" Layouts render one entity's page (zero or more,
// each optionally bound to a declared Entity Kind so clients can pick the right
// detail Layout for an entity).
func LayoutRoles() []string { return copySlice(layoutRoles) }

var layoutArchetypes = []string{"item", "container", "ordered-children", "person", "collection"}

// LayoutArchetypes returns the fixed vocabulary of detail-Layout shapes
// (generalized off Film & TV's five detail Layouts, named by
// shape rather than domain): "item" (a single entity's own detail — info,
// extras, related siblings), "container" (an entity holding child entities —
// info plus the child list), "ordered-children" (a container's ordered child
// list itself, e.g. one container-level's episode/track list),
// "person" (a person's detail, e.g. filmography), and "collection" (an
// ordered grid of sibling entities). Clients ignore unknown entries
// (invariant 3); added rarely, in client releases.
func LayoutArchetypes() []string { return copySlice(layoutArchetypes) }

// LayoutSpec is one declarative Layout: an ordered set of Sections plus the
// role saying where clients render it (one of the fixed LayoutRoles).
type LayoutSpec struct {
	// ID is a stable lowercase slug, unique within the bundle — the handle
	// additional Layouts stay addressable by on the wire.
	ID string
	// Role is one of the fixed LayoutRoles ("browse", "detail").
	Role string
	// Archetype optionally names this "detail" Layout's fixed shape from
	// LayoutArchetypes, letting clients pick a compiled-in rendering for it.
	// Invalid on any other role. At most one detail Layout per bundle may
	// declare a given Archetype.
	Archetype string
	// EntityKind optionally binds a "detail" Layout to one declared Entity
	// Kind so clients can pick the right detail Layout for an entity.
	// Invalid on any other role.
	EntityKind string
	Sections   []SectionSpec
}

var cardStyles = []string{"poster", "landscape", "square", "compact", "banner"}

// CardStyles returns the fixed section and surface card-style vocabulary.
func CardStyles() []string { return copySlice(cardStyles) }

// SectionSpec is one Section: a fixed-kind client primitive parameterized by
// title, artwork slot, and Source.
type SectionSpec struct {
	ID   string
	Kind string
	// Title is a display string and therefore an optional locale map:
	// declare L("…") for English-only, a full map to ship
	// translations.
	Title LocaleString
	// Subtitle is an optional secondary display label for the Section header.
	Subtitle LocaleString `json:",omitempty"`
	// CardStyle selects an optional card style from CardStyles().
	CardStyle string `json:",omitempty"`
	// Limit bounds the number of rows rendered in the section window (0 = host default, otherwise 1..100).
	Limit int `json:",omitempty"`
	// HideWhenEmpty requests omitting the Section when its Source yields zero items.
	HideWhenEmpty bool `json:",omitempty"`
	ArtworkSlot   string
	Source        SourceSpec
	// ProgressFilter selects one of GridProgressFilters on a grid Section.
	// Empty and "any" both include all playback progress states.
	ProgressFilter string `json:",omitempty"`
	// ProgressFilterOptions lists the GridProgressFilters the listener can
	// select. When the list is nonempty, ProgressFilter must be empty.
	ProgressFilterOptions []string `json:",omitempty"`
	// DefaultProgressFilter must be one of ProgressFilterOptions when the
	// list is nonempty and must be empty otherwise.
	DefaultProgressFilter string `json:",omitempty"`
	// SortKey selects one of GridSortKeys on a grid Section.
	// "person-relation" uses the name of a related person with SortCreditRole.
	// "ordered-container-position" uses the resolved child position in a
	// container whose kind declares OrderedChildren.
	// Empty preserves the Source's default order.
	SortKey string `json:",omitempty"`
	// SortCreditRole names a Bundle.CreditRoles ID. Required for a
	// "person-relation" sort and empty for every other sort key.
	SortCreditRole string `json:",omitempty"`
	// SortKeyOptions lists the sorts the listener can select. When the list
	// is nonempty, SortKey and SortCreditRole must be empty.
	SortKeyOptions []SortKeySpec `json:",omitempty"`
	// DefaultSortKey must match one of SortKeyOptions by key and credit role
	// when the list is nonempty and must be nil otherwise.
	DefaultSortKey *SortKeySpec `json:",omitempty"`
	// FilterOptions declares a "filter-bar" Section's selectable filter
	// affordances: each option, when selected, narrows the adjacent
	// Section's Source by equality on one declared text Media field —
	// the same FieldFilters mechanism, chosen at view time instead of
	// declaration time. Valid only on filter-bar Sections; the values are
	// plugin data, never core vocabulary.
	FilterOptions []FilterOption
	// PlaybackAffordances declares which playbackInfo-derived controls a
	// playback-affordances Section renders.
	PlaybackAffordances []string
}

// SortKeySpec is a selectable grid sort. The key and role together identify
// the choice.
type SortKeySpec struct {
	// SortKey must be one of GridSortKeys.
	SortKey string
	// SortCreditRole must name a declared Bundle.CreditRoles ID for
	// "person-relation" and be empty for every other sort key.
	SortCreditRole string `json:",omitempty"`
}

// FilterOption is one filter-bar affordance: a declared text Media field,
// the required value, and the display label clients render for the chip
// (a locale map; an absent label falls back to the value).
type FilterOption struct {
	Field string
	Value string
	Label LocaleString
}

const (
	// MaxHomeRows bounds the Home row candidates one bundle may declare.
	MaxHomeRows = 8
	// MaxSuggestedHomeRows bounds how many of a bundle's Home rows may be
	// Suggested.
	MaxSuggestedHomeRows = 2
)

var homeRowKinds = []string{"shelf", "grid", "list"}

// HomeRowKinds returns the Section kinds a Home row may use: the subset of
// SectionKinds that renders as one row of items.
func HomeRowKinds() []string { return copySlice(homeRowKinds) }

// HomeRowSpec is one Home row candidate (ADR-0251 §3.4): an existing
// SectionSpec restricted to the HomeRowKinds, plus a Suggested flag. It adds
// no Section kind, Source kind or card style. The host keys the row as
// "plugin.<pluginID>.<ID>" and scopes its Source to the plugin's own Library
// kind; a row never reads another plugin's content or another Library. Only
// the Suggested rows of first-party plugins join the default Home; every other
// row appears in the row catalog until a user or Manager adds it. A plugin
// update that drops a row ID behaves like an uninstalled source.
type HomeRowSpec struct {
	SectionSpec
	// Suggested asks the host to place this row on the default Home. It takes
	// effect only for first-party plugins.
	Suggested bool `json:",omitempty"`
}
