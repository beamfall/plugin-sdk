package sdk

import (
	"fmt"
	"maps"
	"slices"

	"github.com/beamfall/plugin-sdk/filetemplate"
)

// PresetRenderer names a Media item with one preset and the presets its
// Alternatives reach. Hosts and sdktest share it so both pick the same name.
type PresetRenderer struct {
	candidates []presetCandidate
}

type presetCandidate struct {
	appliesWhen map[string]string
	template    *filetemplate.Template
}

// PresetRenderer compiles the preset with the given ID. Candidates are tried in
// order: each alternative, its own alternatives first, then the preset itself.
func (f *FileManagementSpec) PresetRenderer(id string) (*PresetRenderer, error) {
	if f == nil {
		return nil, fmt.Errorf("fileManagement: no spec")
	}
	byID := presetsByID(f.Presets)
	order, err := presetOrder(byID, id)
	if err != nil {
		return nil, fmt.Errorf("fileManagement: %w", err)
	}
	r := &PresetRenderer{candidates: make([]presetCandidate, 0, len(order))}
	for _, preset := range order {
		tmpl, err := filetemplate.Parse(preset.Template)
		if err != nil {
			return nil, fmt.Errorf("fileManagement: preset %q template: %w", preset.ID, err)
		}
		r.candidates = append(r.candidates, presetCandidate{appliesWhen: preset.AppliesWhen, template: tmpl})
	}
	return r, nil
}

// Selects reports whether the preset declares alternatives or conditions, so
// that an item can be left without a name.
func (r *PresetRenderer) Selects() bool {
	return len(r.candidates) > 1 || len(r.candidates) == 1 && len(r.candidates[0].appliesWhen) > 0
}

// Tokens returns the tokens of every candidate's template. A host that loads
// only what rendering needs must also load ConditionFields.
func (r *PresetRenderer) Tokens() []filetemplate.Token {
	var out []filetemplate.Token
	for _, c := range r.candidates {
		out = append(out, c.template.Tokens()...)
	}
	return out
}

// ConditionFields returns the names of the fields the candidates' AppliesWhen
// conditions read, sorted and each once. A field left out of the Context reads
// as absent, which can select another candidate.
func (r *PresetRenderer) ConditionFields() []string {
	names := map[string]struct{}{}
	for _, c := range r.candidates {
		for name := range c.appliesWhen {
			names[name] = struct{}{}
		}
	}
	return slices.Sorted(maps.Keys(names))
}

// Render returns the path of the first candidate that applies to ctx and
// renders with nothing missing. It reports false when there is none.
func (r *PresetRenderer) Render(ctx filetemplate.Context) (filetemplate.RenderResult, bool) {
	for _, c := range r.candidates {
		if !presetApplies(c.appliesWhen, ctx.MediaFields) {
			continue
		}
		if res := c.template.Render(ctx); !res.MissingRequired && res.Path != "" {
			return res, true
		}
	}
	return filetemplate.RenderResult{}, false
}

func presetApplies(appliesWhen, fields map[string]string) bool {
	for name, want := range appliesWhen {
		if fields[name] != want {
			return false
		}
	}
	return true
}

func presetsByID(presets []NamingPresetSpec) map[string]NamingPresetSpec {
	byID := make(map[string]NamingPresetSpec, len(presets))
	for _, p := range presets {
		byID[p.ID] = p
	}
	return byID
}

// presetOrder expands a preset into its candidates, depth first and each once.
func presetOrder(byID map[string]NamingPresetSpec, id string) ([]NamingPresetSpec, error) {
	var order []NamingPresetSpec
	open, done := map[string]bool{}, map[string]bool{}
	var visit func(string) error
	visit = func(id string) error {
		if done[id] {
			return nil
		}
		if open[id] {
			return fmt.Errorf("alternatives form a cycle through preset %q", id)
		}
		preset, ok := byID[id]
		if !ok {
			return fmt.Errorf("unknown preset %q", id)
		}
		open[id] = true
		for _, next := range preset.Alternatives {
			if err := visit(next); err != nil {
				return err
			}
		}
		open[id], done[id] = false, true
		order = append(order, preset)
		return nil
	}
	return order, visit(id)
}
