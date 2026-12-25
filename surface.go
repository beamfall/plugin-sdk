package sdk

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxSurfaceWorkflows  = 16
	maxSurfaceJobDetails = 16
	maxSurfaceCopyRunes  = 4096
)

var (
	surfacePlacements = []string{
		"library-home",
		"entity-detail",
		"search",
		"plugin-manage",
		"setup",
		"workflow",
		"job-detail",
		"status-detail",
		"playback-companion",
	}
	surfaceBindingKinds = []string{
		"media-feed",
		"entity-feed",
		"copy",
		"status-rows",
		"action-list",
		"config-form",
		"cue-track",
	}
	surfaceDensities = []string{"comfortable", "compact", "spacious"}
	surfaceEmphases  = []string{"default", "subtle", "accent"}
	minorVerPattern  = regexp.MustCompile(`^([0-9]+)\.([0-9]+)$`)
)

// SurfacePlacements returns the closed vocabulary of placements a SurfaceSpec may target.
func SurfacePlacements() []string { return copySlice(surfacePlacements) }

// SurfaceBindingKinds returns the closed vocabulary of slot binding kinds.
func SurfaceBindingKinds() []string { return copySlice(surfaceBindingKinds) }

// SurfaceDensities returns the closed vocabulary of presentation density hints.
func SurfaceDensities() []string { return copySlice(surfaceDensities) }

// SurfaceEmphases returns the closed vocabulary of presentation emphasis hints.
func SurfaceEmphases() []string { return copySlice(surfaceEmphases) }

// SurfaceSlotSchema describes one named slot exposed by a built-in template version.
type SurfaceSlotSchema struct {
	Slot         string
	AllowedKinds []string
	Min          int
	Max          int
}

// SurfaceTemplateDef describes a Beamfall-owned declarative surface template
// and its allowed placements, supported major.minor versions, and named slots.
type SurfaceTemplateDef struct {
	ID                string
	Versions          []string
	AllowedPlacements []string
	Slots             []SurfaceSlotSchema
}

var builtInSurfaceTemplates = []SurfaceTemplateDef{
	{
		ID:                "catalog.browse",
		Versions:          []string{"1.0"},
		AllowedPlacements: []string{"library-home", "workflow"},
		Slots: []SurfaceSlotSchema{
			{Slot: "header", AllowedKinds: []string{"copy"}, Min: 0, Max: 1},
			{Slot: "content", AllowedKinds: []string{"media-feed", "entity-feed"}, Min: 1, Max: 24},
			{Slot: "actions", AllowedKinds: []string{"action-list"}, Min: 0, Max: 4},
		},
	},
	{
		ID:                "catalog.detail",
		Versions:          []string{"1.0"},
		AllowedPlacements: []string{"entity-detail"},
		Slots: []SurfaceSlotSchema{
			{Slot: "header", AllowedKinds: []string{"copy"}, Min: 0, Max: 1},
			{Slot: "content", AllowedKinds: []string{"media-feed", "entity-feed"}, Min: 0, Max: 16},
			{Slot: "actions", AllowedKinds: []string{"action-list"}, Min: 0, Max: 4},
			{Slot: "status", AllowedKinds: []string{"status-rows"}, Min: 0, Max: 2},
		},
	},
	{
		ID:                "catalog.search",
		Versions:          []string{"1.0"},
		AllowedPlacements: []string{"search", "workflow"},
		Slots: []SurfaceSlotSchema{
			{Slot: "header", AllowedKinds: []string{"copy"}, Min: 0, Max: 1},
			{Slot: "results", AllowedKinds: []string{"media-feed", "entity-feed"}, Min: 1, Max: 8},
		},
	},
	{
		ID:                "plugin.form",
		Versions:          []string{"1.0"},
		AllowedPlacements: []string{"plugin-manage", "setup", "workflow"},
		Slots: []SurfaceSlotSchema{
			{Slot: "header", AllowedKinds: []string{"copy"}, Min: 0, Max: 1},
			{Slot: "form", AllowedKinds: []string{"config-form"}, Min: 1, Max: 8},
			{Slot: "actions", AllowedKinds: []string{"action-list"}, Min: 0, Max: 4},
		},
	},
	{
		ID:                "plugin.wizard",
		Versions:          []string{"1.0"},
		AllowedPlacements: []string{"setup", "workflow"},
		Slots: []SurfaceSlotSchema{
			{Slot: "header", AllowedKinds: []string{"copy"}, Min: 1, Max: 1},
			{Slot: "steps", AllowedKinds: []string{"config-form", "copy"}, Min: 1, Max: 12},
			{Slot: "actions", AllowedKinds: []string{"action-list"}, Min: 1, Max: 4},
		},
	},
	{
		ID:                "plugin.status",
		Versions:          []string{"1.0"},
		AllowedPlacements: []string{"status-detail", "plugin-manage"},
		Slots: []SurfaceSlotSchema{
			{Slot: "header", AllowedKinds: []string{"copy"}, Min: 0, Max: 1},
			{Slot: "rows", AllowedKinds: []string{"status-rows"}, Min: 1, Max: 8},
			{Slot: "actions", AllowedKinds: []string{"action-list"}, Min: 0, Max: 4},
		},
	},
	{
		ID:                "plugin.job-detail",
		Versions:          []string{"1.0"},
		AllowedPlacements: []string{"job-detail"},
		Slots: []SurfaceSlotSchema{
			{Slot: "header", AllowedKinds: []string{"copy"}, Min: 0, Max: 1},
			{Slot: "progress", AllowedKinds: []string{"status-rows"}, Min: 1, Max: 4},
			{Slot: "actions", AllowedKinds: []string{"action-list"}, Min: 0, Max: 4},
		},
	},
	{
		ID:                "playback.companion",
		Versions:          []string{"1.0"},
		AllowedPlacements: []string{"playback-companion"},
		Slots: []SurfaceSlotSchema{
			{Slot: "header", AllowedKinds: []string{"copy"}, Min: 0, Max: 1},
			{Slot: "cues", AllowedKinds: []string{"cue-track", "copy"}, Min: 1, Max: 4},
			{Slot: "actions", AllowedKinds: []string{"action-list"}, Min: 0, Max: 4},
		},
	},
}

// SurfaceTemplateDefinitions returns copies of the Beamfall-owned built-in
// surface template definitions.
func SurfaceTemplateDefinitions() []SurfaceTemplateDef {
	out := make([]SurfaceTemplateDef, len(builtInSurfaceTemplates))
	for i, def := range builtInSurfaceTemplates {
		slots := make([]SurfaceSlotSchema, len(def.Slots))
		for j, slot := range def.Slots {
			slots[j] = SurfaceSlotSchema{
				Slot:         slot.Slot,
				AllowedKinds: copySlice(slot.AllowedKinds),
				Min:          slot.Min,
				Max:          slot.Max,
			}
		}
		out[i] = SurfaceTemplateDef{
			ID:                def.ID,
			Versions:          copySlice(def.Versions),
			AllowedPlacements: copySlice(def.AllowedPlacements),
			Slots:             slots,
		}
	}
	return out
}

// SurfaceSpec declares one host-rendered template surface inside a closed
// placement and fixed major.minor template range.
type SurfaceSpec struct {
	ID                 string               `json:"id"`
	Placement          string               `json:"placement"`
	TemplateID         string               `json:"templateID"`
	TemplateVersionMin string               `json:"templateVersionMin"`
	TemplateVersionMax string               `json:"templateVersionMax"`
	EntityKind         string               `json:"entityKind,omitempty"`
	Order              int                  `json:"order,omitempty"`
	Title              LocaleString         `json:"title,omitempty"`
	Slots              []SurfaceSlotBinding `json:"slots"`
	Presentation       *SurfacePresentation `json:"presentation,omitempty"`
}

// SurfaceSlotBinding binds typed plugin data to one named template slot.
type SurfaceSlotBinding struct {
	Slot        string       `json:"slot"`
	Kind        string       `json:"kind"`
	Title       LocaleString `json:"title,omitempty"`
	Copy        LocaleString `json:"copy,omitempty"`
	Source      *SourceSpec  `json:"source,omitempty"`
	ActionIDs   []string     `json:"actionIDs,omitempty"`
	ConfigGroup string       `json:"configGroup,omitempty"`
	Limit       int          `json:"limit,omitempty"`
}

// SurfacePresentation selects closed host presentation tokens for a surface.
type SurfacePresentation struct {
	Density     string `json:"density,omitempty"`
	CardStyle   string `json:"cardStyle,omitempty"`
	Emphasis    string `json:"emphasis,omitempty"`
	ArtworkSlot string `json:"artworkSlot,omitempty"`
	IconToken   string `json:"iconToken,omitempty"`
}

// ValidateSurfaceSpecs checks every SurfaceSpec declared on bundle against the
// Beamfall-owned template registry, placement cardinality bounds, declared
// bundle artifacts, and the anti-markup copy firewall.
func ValidateSurfaceSpecs(pluginID ID, bundle Bundle) error {
	if len(bundle.Surfaces) == 0 {
		return nil
	}
	templates := map[string]SurfaceTemplateDef{}
	for _, def := range SurfaceTemplateDefinitions() {
		templates[def.ID] = def
	}
	kindArchetypes := map[string]string{}
	for _, kind := range bundle.EntityKinds {
		kindArchetypes[kind.Name] = kind.Archetype
	}
	creditRoles := map[string]bool{}
	for _, role := range bundle.CreditRoles {
		creditRoles[role.ID] = true
	}
	mediaFields := map[string]string{}
	for _, field := range bundle.MediaFields {
		mediaFields[field.Name] = field.Type
	}
	actionIDs := map[string]bool{}
	for _, action := range bundle.Actions {
		actionIDs[action.ID] = true
	}
	configGroups := map[string]bool{}
	for _, field := range bundle.ConfigFields {
		if field.Group != "" {
			configGroups[field.Group] = true
		}
	}

	surfaceIDs := map[string]bool{}
	singletonPlacements := map[string]bool{}
	detailEntityKinds := map[string]bool{}
	workflowCount := 0
	jobDetailCount := 0

	for _, surface := range bundle.Surfaces {
		if !bundleSlugPattern.MatchString(surface.ID) {
			return fmt.Errorf("plugin %s: surface ID %q must be a lowercase slug", pluginID, surface.ID)
		}
		if surfaceIDs[surface.ID] {
			return fmt.Errorf("plugin %s: duplicate surface ID %q", pluginID, surface.ID)
		}
		surfaceIDs[surface.ID] = true

		if !slices.Contains(surfacePlacements, surface.Placement) {
			return fmt.Errorf("plugin %s: surface %q placement %q is not in {%s}", pluginID, surface.ID, surface.Placement, strings.Join(surfacePlacements, ", "))
		}
		def, ok := templates[surface.TemplateID]
		if !ok {
			return fmt.Errorf("plugin %s: surface %q uses unknown template %q", pluginID, surface.ID, surface.TemplateID)
		}
		if err := validateSurfaceTemplateRange(surface.TemplateVersionMin, surface.TemplateVersionMax, def.Versions); err != nil {
			return fmt.Errorf("plugin %s: surface %q template %q: %w", pluginID, surface.ID, surface.TemplateID, err)
		}
		if !slices.Contains(def.AllowedPlacements, surface.Placement) {
			return fmt.Errorf("plugin %s: surface %q template %q is not allowed on placement %q", pluginID, surface.ID, surface.TemplateID, surface.Placement)
		}
		if err := validateSurfacePlacementMultiplicity(pluginID, surface, kindArchetypes, singletonPlacements, detailEntityKinds, &workflowCount, &jobDetailCount); err != nil {
			return err
		}
		if surface.Order < 0 || surface.Order > 10000 {
			return fmt.Errorf("plugin %s: surface %q order %d must be in [0, 10000]", pluginID, surface.ID, surface.Order)
		}
		if err := validatePlainLocaleString(surface.Title); err != nil {
			return fmt.Errorf("plugin %s: surface %q title: %w", pluginID, surface.ID, err)
		}
		if err := validateSurfacePresentation(pluginID, surface.ID, surface.Presentation); err != nil {
			return err
		}
		if err := validateSurfaceSlots(pluginID, surface, def, kindArchetypes, creditRoles, mediaFields, actionIDs, configGroups); err != nil {
			return err
		}
	}
	return nil
}

func validateSurfacePlacementMultiplicity(
	pluginID ID,
	surface SurfaceSpec,
	kindArchetypes map[string]string,
	singletonPlacements map[string]bool,
	detailEntityKinds map[string]bool,
	workflowCount *int,
	jobDetailCount *int,
) error {
	switch surface.Placement {
	case "entity-detail":
		if surface.EntityKind == "" {
			return fmt.Errorf("plugin %s: entity-detail surface %q must name an entityKind", pluginID, surface.ID)
		}
		if kindArchetypes[surface.EntityKind] == "" {
			return fmt.Errorf("plugin %s: surface %q names undeclared entity kind %q", pluginID, surface.ID, surface.EntityKind)
		}
		if detailEntityKinds[surface.EntityKind] {
			return fmt.Errorf("plugin %s: entity-detail cardinality exceeded for entity kind %q", pluginID, surface.EntityKind)
		}
		detailEntityKinds[surface.EntityKind] = true
	case "workflow":
		if surface.EntityKind != "" {
			return fmt.Errorf("plugin %s: surface %q placement %q must not set entityKind", pluginID, surface.ID, surface.Placement)
		}
		*workflowCount++
		if *workflowCount > maxSurfaceWorkflows {
			return fmt.Errorf("plugin %s: workflow placement exceeds maximum %d surfaces", pluginID, maxSurfaceWorkflows)
		}
	case "job-detail":
		if surface.EntityKind != "" {
			return fmt.Errorf("plugin %s: surface %q placement %q must not set entityKind", pluginID, surface.ID, surface.Placement)
		}
		*jobDetailCount++
		if *jobDetailCount > maxSurfaceJobDetails {
			return fmt.Errorf("plugin %s: job-detail placement exceeds maximum %d surfaces", pluginID, maxSurfaceJobDetails)
		}
	default:
		if surface.EntityKind != "" {
			return fmt.Errorf("plugin %s: surface %q placement %q must not set entityKind", pluginID, surface.ID, surface.Placement)
		}
		if singletonPlacements[surface.Placement] {
			return fmt.Errorf("plugin %s: placement %q exceeds singleton cardinality for surface %q", pluginID, surface.Placement, surface.ID)
		}
		singletonPlacements[surface.Placement] = true
	}
	return nil
}

func validateSurfaceTemplateRange(minStr, maxStr string, supported []string) error {
	minMaj, minMin, err := parseMinorVersion(minStr)
	if err != nil {
		return fmt.Errorf("invalid templateVersionMin %q", minStr)
	}
	maxMaj, maxMin, err := parseMinorVersion(maxStr)
	if err != nil {
		return fmt.Errorf("invalid templateVersionMax %q", maxStr)
	}
	if minMaj != maxMaj {
		return fmt.Errorf("templateVersionMin %q and templateVersionMax %q must share one major version", minStr, maxStr)
	}
	if minMin > maxMin {
		return fmt.Errorf("templateVersionMin %q exceeds templateVersionMax %q", minStr, maxStr)
	}
	for _, cand := range supported {
		maj, minor, err := parseMinorVersion(cand)
		if err == nil && maj == minMaj && minor >= minMin && minor <= maxMin {
			return nil
		}
	}
	return fmt.Errorf("no supported template version in range [%s, %s]", minStr, maxStr)
}

func parseMinorVersion(raw string) (int, int, error) {
	m := minorVerPattern.FindStringSubmatch(raw)
	if len(m) != 3 {
		return 0, 0, fmt.Errorf("invalid major.minor version %q", raw)
	}
	maj, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, 0, err
	}
	minor, err := strconv.Atoi(m[2])
	if err != nil {
		return 0, 0, err
	}
	return maj, minor, nil
}

func validatePlainLocaleString(s LocaleString) error {
	if err := validateLocaleString(s); err != nil {
		return err
	}
	for tag, val := range s {
		if utf8.RuneCountInString(val) > maxSurfaceCopyRunes {
			return fmt.Errorf("locale %q exceeds %d runes", tag, maxSurfaceCopyRunes)
		}
		if containsUnsafeMarkup(val) {
			return fmt.Errorf("locale %q contains disallowed markup or script payload", tag)
		}
	}
	return nil
}

func containsUnsafeMarkup(s string) bool {
	if strings.ContainsRune(s, '<') {
		return true
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return true
		}
	}
	lower := strings.ToLower(s)
	for _, marker := range []string{"javascript:", "vbscript:", "data:text/html"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func validateSurfacePresentation(pluginID ID, surfaceID string, p *SurfacePresentation) error {
	if p == nil {
		return nil
	}
	if p.Density != "" && !slices.Contains(surfaceDensities, p.Density) {
		return fmt.Errorf("plugin %s: surface %q presentation density %q is not in {%s}", pluginID, surfaceID, p.Density, strings.Join(surfaceDensities, ", "))
	}
	if p.CardStyle != "" && !slices.Contains(cardStyles, p.CardStyle) {
		return fmt.Errorf("plugin %s: surface %q presentation cardStyle %q is not in {%s}", pluginID, surfaceID, p.CardStyle, strings.Join(cardStyles, ", "))
	}
	if p.Emphasis != "" && !slices.Contains(surfaceEmphases, p.Emphasis) {
		return fmt.Errorf("plugin %s: surface %q presentation emphasis %q is not in {%s}", pluginID, surfaceID, p.Emphasis, strings.Join(surfaceEmphases, ", "))
	}
	if p.ArtworkSlot != "" && !slices.Contains(ArtworkSlots(), p.ArtworkSlot) {
		return fmt.Errorf("plugin %s: surface %q presentation artworkSlot %q is unknown", pluginID, surfaceID, p.ArtworkSlot)
	}
	if p.IconToken != "" && !bundleSlugPattern.MatchString(p.IconToken) {
		return fmt.Errorf("plugin %s: surface %q presentation iconToken %q must be a lowercase slug", pluginID, surfaceID, p.IconToken)
	}
	return nil
}

func validateSurfaceSlots(
	pluginID ID,
	surface SurfaceSpec,
	def SurfaceTemplateDef,
	kindArchetypes map[string]string,
	creditRoles map[string]bool,
	mediaFields map[string]string,
	actionIDs map[string]bool,
	configGroups map[string]bool,
) error {
	schemas := map[string]SurfaceSlotSchema{}
	for _, s := range def.Slots {
		schemas[s.Slot] = s
	}
	counts := map[string]int{}
	for _, binding := range surface.Slots {
		schema, ok := schemas[binding.Slot]
		if !ok {
			return fmt.Errorf("plugin %s: surface %q references unknown slot %q on template %q", pluginID, surface.ID, binding.Slot, def.ID)
		}
		if !slices.Contains(surfaceBindingKinds, binding.Kind) {
			return fmt.Errorf("plugin %s: surface %q slot %q uses unknown binding kind %q", pluginID, surface.ID, binding.Slot, binding.Kind)
		}
		if !slices.Contains(schema.AllowedKinds, binding.Kind) {
			return fmt.Errorf("plugin %s: surface %q slot %q does not allow binding kind %q", pluginID, surface.ID, binding.Slot, binding.Kind)
		}
		counts[binding.Slot]++
		if err := validatePlainLocaleString(binding.Title); err != nil {
			return fmt.Errorf("plugin %s: surface %q slot %q title: %w", pluginID, surface.ID, binding.Slot, err)
		}
		if err := validatePlainLocaleString(binding.Copy); err != nil {
			return fmt.Errorf("plugin %s: surface %q slot %q copy: %w", pluginID, surface.ID, binding.Slot, err)
		}
		if binding.Limit < 0 || binding.Limit > 100 {
			return fmt.Errorf("plugin %s: surface %q slot %q limit %d must be in [0, 100]", pluginID, surface.ID, binding.Slot, binding.Limit)
		}
		if err := validateSurfaceBindingPayload(pluginID, surface.ID, binding, kindArchetypes, creditRoles, mediaFields, actionIDs, configGroups); err != nil {
			return err
		}
	}
	for _, schema := range def.Slots {
		count := counts[schema.Slot]
		if count < schema.Min {
			return fmt.Errorf("plugin %s: surface %q slot %q requires at least %d bindings, got %d", pluginID, surface.ID, schema.Slot, schema.Min, count)
		}
		if count > schema.Max {
			return fmt.Errorf("plugin %s: surface %q slot %q allows at most %d bindings, got %d", pluginID, surface.ID, schema.Slot, schema.Max, count)
		}
	}
	return nil
}

func validateSurfaceBindingAllowedFields(pluginID ID, surfaceID string, binding SurfaceSlotBinding) error {
	if binding.Kind != "copy" && len(binding.Copy) > 0 {
		return fmt.Errorf("plugin %s: surface %q slot %q kind %q must not set copy", pluginID, surfaceID, binding.Slot, binding.Kind)
	}
	if binding.Kind != "media-feed" && binding.Kind != "entity-feed" && binding.Source != nil {
		return fmt.Errorf("plugin %s: surface %q slot %q kind %q must not set source", pluginID, surfaceID, binding.Slot, binding.Kind)
	}
	if binding.Kind != "action-list" && len(binding.ActionIDs) > 0 {
		return fmt.Errorf("plugin %s: surface %q slot %q kind %q must not set actionIDs", pluginID, surfaceID, binding.Slot, binding.Kind)
	}
	if binding.Kind != "config-form" && binding.ConfigGroup != "" {
		return fmt.Errorf("plugin %s: surface %q slot %q kind %q must not set configGroup", pluginID, surfaceID, binding.Slot, binding.Kind)
	}
	switch binding.Kind {
	case "media-feed", "entity-feed", "status-rows", "cue-track":
		// Feed, row-list, and cue-track bindings accept optional Limit in [0, 100].
	default:
		if binding.Limit != 0 {
			return fmt.Errorf("plugin %s: surface %q slot %q kind %q must not set limit", pluginID, surfaceID, binding.Slot, binding.Kind)
		}
	}
	return nil
}

func validateSurfaceBindingPayload(
	pluginID ID,
	surfaceID string,
	binding SurfaceSlotBinding,
	kindArchetypes map[string]string,
	creditRoles map[string]bool,
	mediaFields map[string]string,
	actionIDs map[string]bool,
	configGroups map[string]bool,
) error {
	if err := validateSurfaceBindingAllowedFields(pluginID, surfaceID, binding); err != nil {
		return err
	}
	switch binding.Kind {
	case "media-feed", "entity-feed":
		if binding.Source == nil {
			return fmt.Errorf("plugin %s: surface %q slot %q kind %q requires source", pluginID, surfaceID, binding.Slot, binding.Kind)
		}
		if err := validateSource(*binding.Source); err != nil {
			return fmt.Errorf("plugin %s: surface %q slot %q: %w", pluginID, surfaceID, binding.Slot, err)
		}
		sourceArchetype := kindArchetypes[binding.Source.EntityKind]
		if binding.Source.EntityKind != "" && sourceArchetype == "" {
			return fmt.Errorf("plugin %s: surface %q slot %q lists undeclared entity kind %q", pluginID, surfaceID, binding.Slot, binding.Source.EntityKind)
		}
		if role := binding.Source.CreditRole; role != "" {
			if sourceArchetype != "person" {
				return fmt.Errorf("plugin %s: surface %q slot %q creditRole requires a person entity kind", pluginID, surfaceID, binding.Slot)
			}
			if !creditRoles[role] {
				return fmt.Errorf("plugin %s: surface %q slot %q filters undeclared credit role %q", pluginID, surfaceID, binding.Slot, role)
			}
		}
		for field, val := range binding.Source.FieldFilters {
			ft, ok := mediaFields[field]
			if !ok {
				return fmt.Errorf("plugin %s: surface %q slot %q filters undeclared media field %q", pluginID, surfaceID, binding.Slot, field)
			}
			if err := validateFieldFilterValue(ft, val); err != nil {
				return fmt.Errorf("plugin %s: surface %q slot %q filter %q: %w", pluginID, surfaceID, binding.Slot, field, err)
			}
		}
		if filter := binding.Source.EntityFilter; filter != nil && kindArchetypes[filter.Kind] == "" {
			return fmt.Errorf("plugin %s: surface %q slot %q entity filter names undeclared entity kind %q", pluginID, surfaceID, binding.Slot, filter.Kind)
		}
	case "copy":
		if len(binding.Copy) == 0 {
			return fmt.Errorf("plugin %s: surface %q slot %q kind copy requires copy text", pluginID, surfaceID, binding.Slot)
		}
	case "action-list":
		if len(binding.ActionIDs) == 0 {
			return fmt.Errorf("plugin %s: surface %q slot %q kind action-list requires actionIDs", pluginID, surfaceID, binding.Slot)
		}
		seenActions := map[string]bool{}
		for _, id := range binding.ActionIDs {
			if !actionIDs[id] {
				return fmt.Errorf("plugin %s: surface %q slot %q references undeclared action %q", pluginID, surfaceID, binding.Slot, id)
			}
			if seenActions[id] {
				return fmt.Errorf("plugin %s: surface %q slot %q duplicates action %q", pluginID, surfaceID, binding.Slot, id)
			}
			seenActions[id] = true
		}
	case "config-form":
		if binding.ConfigGroup != "" {
			if !bundleSlugPattern.MatchString(binding.ConfigGroup) {
				return fmt.Errorf("plugin %s: surface %q slot %q configGroup %q must be a lowercase slug", pluginID, surfaceID, binding.Slot, binding.ConfigGroup)
			}
			if !configGroups[binding.ConfigGroup] {
				return fmt.Errorf("plugin %s: surface %q slot %q references undeclared config group %q", pluginID, surfaceID, binding.Slot, binding.ConfigGroup)
			}
		}
	case "status-rows", "cue-track":
		// Host-populated status rows and timed cue tracks accept optional Title
		// and Limit, with cross-kind fields rejected above.
	default:
		return fmt.Errorf("plugin %s: surface %q slot %q uses unknown binding kind %q", pluginID, surfaceID, binding.Slot, binding.Kind)
	}
	return nil
}
