package sdk

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/beamfall/plugin-sdk/filetemplate"
)

func validateFileManagementSpec(bundle Bundle) error {
	fm := bundle.FileManagement
	if fm == nil {
		return nil
	}
	if fm.FolderUnitMode != "" && !slices.Contains(FolderUnitModes(), fm.FolderUnitMode) {
		return fmt.Errorf("plugin %s: fileManagement folderUnitMode %q is not in {%s}",
			bundle.ID, fm.FolderUnitMode, strings.Join(FolderUnitModes(), ", "))
	}

	mediaFields := bundle.MediaFieldTypes()
	if err := validateNamingPresets(bundle, fm.Presets, mediaFields); err != nil {
		return err
	}
	if err := validateCompanionSidecars(bundle.ID, fm.CompanionSidecars); err != nil {
		return err
	}
	if err := validateTagWriteback(bundle, fm.TagWriteback, mediaFields); err != nil {
		return err
	}
	return validateDiskHygiene(bundle.ID, fm.HygieneRules)
}

func validateNamingPresets(bundle Bundle, presets []NamingPresetSpec, mediaFields map[string]string) error {
	if len(presets) > MaxNamingPresets {
		return fmt.Errorf("plugin %s: fileManagement declares %d presets, maximum is %d",
			bundle.ID, len(presets), MaxNamingPresets)
	}
	seenIDs := make(map[string]bool, len(presets))
	defaultCount := 0
	for i, preset := range presets {
		if !bundleSlugPattern.MatchString(preset.ID) {
			return fmt.Errorf("plugin %s: fileManagement preset %d ID %q must be a lowercase slug",
				bundle.ID, i, preset.ID)
		}
		if seenIDs[preset.ID] {
			return fmt.Errorf("plugin %s: fileManagement duplicate preset ID %q", bundle.ID, preset.ID)
		}
		seenIDs[preset.ID] = true

		if strings.TrimSpace(preset.DisplayName.Resolve("")) == "" {
			return fmt.Errorf("plugin %s: fileManagement preset %q displayName is required", bundle.ID, preset.ID)
		}
		if err := validateLocaleString(preset.DisplayName); err != nil {
			return fmt.Errorf("plugin %s: fileManagement preset %q displayName: %w", bundle.ID, preset.ID, err)
		}
		if preset.FamilyScope != "" && !bundle.FamilyScopeValid(preset.FamilyScope) {
			return fmt.Errorf("plugin %s: fileManagement preset %q familyScope %q is not a declared family scope",
				bundle.ID, preset.ID, preset.FamilyScope)
		}
		if preset.MediaClass != "" && !slices.Contains(bundle.MediaClasses, preset.MediaClass) {
			return fmt.Errorf("plugin %s: fileManagement preset %q mediaClass %q is not in declared mediaClasses",
				bundle.ID, preset.ID, preset.MediaClass)
		}
		if preset.Default {
			defaultCount++
			if defaultCount > 1 {
				return fmt.Errorf("plugin %s: fileManagement marks more than one default preset", bundle.ID)
			}
		}

		tmpl, err := filetemplate.Parse(preset.Template)
		if err != nil {
			return fmt.Errorf("plugin %s: fileManagement preset %q template: %w", bundle.ID, preset.ID, err)
		}
		for _, tok := range tmpl.Tokens() {
			if err := validateTemplateToken(bundle, tok, mediaFields); err != nil {
				return fmt.Errorf("plugin %s: fileManagement preset %q template: %w", bundle.ID, preset.ID, err)
			}
		}
		for name := range preset.AppliesWhen {
			if _, ok := mediaFields[name]; !ok {
				return fmt.Errorf("plugin %s: fileManagement preset %q appliesWhen: undeclared media field %q",
					bundle.ID, preset.ID, name)
			}
		}
	}
	return validatePresetAlternatives(bundle.ID, presets)
}

// validatePresetAlternatives rejects alternatives that name no preset of the
// spec, repeat one, or lead back to a preset that lists them.
func validatePresetAlternatives(pluginID ID, presets []NamingPresetSpec) error {
	byID := presetsByID(presets)
	for _, preset := range presets {
		listed := make(map[string]bool, len(preset.Alternatives))
		for _, id := range preset.Alternatives {
			if _, ok := byID[id]; !ok {
				return fmt.Errorf("plugin %s: fileManagement preset %q alternative %q is not a declared preset",
					pluginID, preset.ID, id)
			}
			if listed[id] {
				return fmt.Errorf("plugin %s: fileManagement preset %q repeats alternative %q", pluginID, preset.ID, id)
			}
			listed[id] = true
		}
		if _, err := presetOrder(byID, preset.ID); err != nil {
			return fmt.Errorf("plugin %s: fileManagement preset %q: %w", pluginID, preset.ID, err)
		}
	}
	return nil
}

func validateTemplateToken(bundle Bundle, tok filetemplate.Token, mediaFields map[string]string) error {
	switch tok.Kind {
	case filetemplate.TokenBuiltin, filetemplate.TokenTags, filetemplate.TokenTagFirst:
		return nil
	case filetemplate.TokenMediaField:
		if _, ok := mediaFields[tok.Name]; !ok {
			return fmt.Errorf("undeclared media field %q", tok.Name)
		}
		return nil
	case filetemplate.TokenRelation:
		return validateRelationToken(bundle.EntityKinds, tok)
	default:
		return fmt.Errorf("unknown token kind %q", tok.Kind)
	}
}

func validateRelationToken(kinds []EntityKind, tok filetemplate.Token) error {
	var firstHopKinds []EntityKind
	var matchedRels []RelationSpec
	for _, k := range kinds {
		for _, r := range k.Relations {
			if r.Name == tok.Rel && r.ToKind == MediaKindName {
				firstHopKinds = append(firstHopKinds, k)
				matchedRels = append(matchedRels, r)
			}
		}
	}
	if len(firstHopKinds) == 0 {
		return fmt.Errorf("undeclared media-targeted relation %q", tok.Rel)
	}

	if tok.Attr != "" {
		for _, r := range matchedRels {
			if slices.Contains(r.Attributes, tok.Attr) {
				return nil
			}
			for _, ta := range r.TypedAttributes {
				if ta.Name == tok.Attr {
					return nil
				}
			}
		}
		return fmt.Errorf("relation %q does not declare attribute %q", tok.Rel, tok.Attr)
	}

	if tok.Rel2 != "" {
		for _, k1 := range firstHopKinds {
			for _, r := range k1.Relations {
				if r.Name == tok.Rel2 && r.ToKind != MediaKindName {
					return nil
				}
			}
			for _, k2 := range kinds {
				for _, r := range k2.Relations {
					if r.Name == tok.Rel2 && r.ToKind == k1.Name {
						return nil
					}
				}
			}
		}
		return fmt.Errorf("relation %q has no declared 2nd-hop relation %q", tok.Rel, tok.Rel2)
	}

	if tok.Field == "title" {
		return nil
	}
	for _, k1 := range firstHopKinds {
		for _, f := range k1.Fields {
			if f.Name == tok.Field {
				return nil
			}
		}
	}
	return fmt.Errorf("relation %q target entity kind does not declare field %q", tok.Rel, tok.Field)
}

func validateCompanionSidecars(pluginID ID, sidecars []CompanionSidecarSpec) error {
	for i, s := range sidecars {
		if !slices.Contains(CompanionSidecarKinds(), s.Kind) {
			return fmt.Errorf("plugin %s: fileManagement companionSidecar[%d] kind %q is not in {%s}",
				pluginID, i, s.Kind, strings.Join(CompanionSidecarKinds(), ", "))
		}
		if !slices.Contains(CompanionMatchModes(), s.MatchMode) {
			return fmt.Errorf("plugin %s: fileManagement companionSidecar[%d] matchMode %q is not in {%s}",
				pluginID, i, s.MatchMode, strings.Join(CompanionMatchModes(), ", "))
		}
		if err := validatePlainPathElements(s.Suffixes, "suffix"); err != nil {
			return fmt.Errorf("plugin %s: fileManagement companionSidecar[%d]: %w", pluginID, i, err)
		}
		if err := validatePlainPathElements(s.FixedNames, "fixedName"); err != nil {
			return fmt.Errorf("plugin %s: fileManagement companionSidecar[%d]: %w", pluginID, i, err)
		}
		if err := validateSidecarExtensions(s.Extensions); err != nil {
			return fmt.Errorf("plugin %s: fileManagement companionSidecar[%d]: %w", pluginID, i, err)
		}
		if s.MatchMode == "folder-fixed" && len(s.FixedNames) == 0 {
			return fmt.Errorf("plugin %s: fileManagement companionSidecar[%d] matchMode %q requires fixedNames",
				pluginID, i, s.MatchMode)
		}
		if s.MatchMode == "stem-suffix" && len(s.Suffixes) == 0 {
			return fmt.Errorf("plugin %s: fileManagement companionSidecar[%d] matchMode %q requires suffixes",
				pluginID, i, s.MatchMode)
		}
	}
	return nil
}

func validatePlainPathElements(items []string, label string) error {
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		if strings.TrimSpace(item) == "" {
			return fmt.Errorf("%s entries must be non-blank", label)
		}
		if item == "." || item == ".." || strings.ContainsAny(item, `/\`) {
			return fmt.Errorf("%s %q must be a plain path element without separators", label, item)
		}
		if seen[item] {
			return fmt.Errorf("duplicate %s %q", label, item)
		}
		seen[item] = true
	}
	return nil
}

func validateSidecarExtensions(exts []string) error {
	seen := make(map[string]bool, len(exts))
	for _, ext := range exts {
		if !sidecarExtPattern.MatchString(ext) {
			return fmt.Errorf("extension %q must be a lowercase extension with no dot", ext)
		}
		if seen[ext] {
			return fmt.Errorf("duplicate extension %q", ext)
		}
		seen[ext] = true
	}
	return nil
}

func validateTagWriteback(bundle Bundle, tw *TagWritebackSpec, mediaFields map[string]string) error {
	if tw == nil {
		return nil
	}
	if len(tw.Formats) == 0 {
		return fmt.Errorf("plugin %s: fileManagement tagWriteback requires at least one format", bundle.ID)
	}
	declaredFormats := make(map[string]bool, len(tw.Formats))
	for _, f := range tw.Formats {
		if !slices.Contains(TagWritebackFormats(), f) {
			return fmt.Errorf("plugin %s: fileManagement tagWriteback format %q is not in {%s}",
				bundle.ID, f, strings.Join(TagWritebackFormats(), ", "))
		}
		if declaredFormats[f] {
			return fmt.Errorf("plugin %s: fileManagement tagWriteback duplicate format %q", bundle.ID, f)
		}
		declaredFormats[f] = true
	}
	if tw.EmbedArtworkSlot != "" && !slices.Contains(ArtworkSlots(), tw.EmbedArtworkSlot) {
		return fmt.Errorf("plugin %s: fileManagement tagWriteback embedArtworkSlot %q is not in {%s}",
			bundle.ID, tw.EmbedArtworkSlot, strings.Join(ArtworkSlots(), ", "))
	}

	for i, m := range tw.FieldMappings {
		if strings.TrimSpace(m.Source) == "" {
			return fmt.Errorf("plugin %s: fileManagement tagWriteback fieldMappings[%d] source is required", bundle.ID, i)
		}
		if strings.ContainsAny(m.Source, "{}[]|?") {
			return fmt.Errorf("plugin %s: fileManagement tagWriteback fieldMappings[%d] source %q must be a bare token name",
				bundle.ID, i, m.Source)
		}
		tmpl, err := filetemplate.Parse("{" + m.Source + "}")
		if err != nil {
			return fmt.Errorf("plugin %s: fileManagement tagWriteback fieldMappings[%d] source %q: %w",
				bundle.ID, i, m.Source, err)
		}
		for _, tok := range tmpl.Tokens() {
			if err := validateTemplateToken(bundle, tok, mediaFields); err != nil {
				return fmt.Errorf("plugin %s: fileManagement tagWriteback fieldMappings[%d] source %q: %w",
					bundle.ID, i, m.Source, err)
			}
		}
		if len(m.FormatKeys) == 0 {
			return fmt.Errorf("plugin %s: fileManagement tagWriteback fieldMappings[%d] requires at least one formatKey",
				bundle.ID, i)
		}
		for format, key := range m.FormatKeys {
			if !declaredFormats[format] {
				return fmt.Errorf("plugin %s: fileManagement tagWriteback fieldMappings[%d] formatKey %q is not in declared formats",
					bundle.ID, i, format)
			}
			if strings.TrimSpace(key) == "" {
				return fmt.Errorf("plugin %s: fileManagement tagWriteback fieldMappings[%d] formatKey %q value must be non-blank",
					bundle.ID, i, format)
			}
		}
		if m.MultiValue != "" && !slices.Contains(TagMultiValueModes(), m.MultiValue) {
			return fmt.Errorf("plugin %s: fileManagement tagWriteback fieldMappings[%d] multiValue %q is not in {%s}",
				bundle.ID, i, m.MultiValue, strings.Join(TagMultiValueModes(), ", "))
		}
	}
	return nil
}

func validateDiskHygiene(pluginID ID, hygiene *DiskHygieneSpec) error {
	if hygiene == nil {
		return nil
	}
	seen := make(map[string]bool, len(hygiene.JunkGlobs))
	for _, glob := range hygiene.JunkGlobs {
		if strings.TrimSpace(glob) == "" {
			return fmt.Errorf("plugin %s: fileManagement hygieneRules junkGlobs must be non-blank", pluginID)
		}
		if strings.Contains(glob, "..") {
			return fmt.Errorf("plugin %s: fileManagement hygieneRules junkGlob %q must not contain '..'", pluginID, glob)
		}
		if _, err := path.Match(glob, "sample"); err != nil {
			return fmt.Errorf("plugin %s: fileManagement hygieneRules junkGlob %q: %w", pluginID, glob, err)
		}
		if seen[glob] {
			return fmt.Errorf("plugin %s: fileManagement hygieneRules duplicate junkGlob %q", pluginID, glob)
		}
		seen[glob] = true
	}
	return nil
}
