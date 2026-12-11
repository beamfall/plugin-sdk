package catalogindex

import (
	"fmt"
	"maps"

	sdk "github.com/beamfall/plugin-sdk"
)

// LibraryTypeEntry is the catalog listing of one library type a plugin
// declares (sdk.LibraryTypeSpec, ADR-0248): the fields a host needs to offer
// the type before the plugin is installed. It carries no setup fields,
// defaults or secrets; the setup itself comes from the installed bundle.
type LibraryTypeEntry struct {
	// ID is the type's lowercase slug, unique within the plugin.
	ID string `json:"id"`
	// DisplayName is the card title.
	DisplayName sdk.LocaleString `json:"display_name"`
	// Description is the one-line card description.
	Description sdk.LocaleString `json:"description"`
	// Icon names an entry of sdk.LibraryIcons.
	Icon string `json:"icon"`
	// Group is an entry of sdk.LibraryGroups.
	Group string `json:"group"`
	// FamilyScope is the family scope a Library of this type takes, if any.
	FamilyScope string `json:"family_scope,omitempty"`
	// SetupKind is the type's Setup.Kind, an entry of sdk.LibrarySetupKinds.
	SetupKind string `json:"setup_kind"`
}

// LibraryTypesFromBundle returns the catalog listings of bundle.LibraryTypes,
// in declaration order, for a catalog builder to set on the release's Entry.
// It returns nil for a bundle that declares no library types.
func LibraryTypesFromBundle(bundle sdk.Bundle) []LibraryTypeEntry {
	if len(bundle.LibraryTypes) == 0 {
		return nil
	}
	out := make([]LibraryTypeEntry, len(bundle.LibraryTypes))
	for i, spec := range bundle.LibraryTypes {
		out[i] = LibraryTypeEntry{
			ID:          spec.ID,
			DisplayName: maps.Clone(spec.DisplayName),
			Description: maps.Clone(spec.Description),
			Icon:        spec.Icon,
			Group:       spec.Group,
			FamilyScope: spec.FamilyScope,
			SetupKind:   spec.Setup.Kind,
		}
	}
	return out
}

// validateLibraryTypes checks entry's listings with the SDK's own library type
// rules (sdk.ValidateLibraryTypeListings), the ones ValidateBundle applies to
// Bundle.LibraryTypes.
func validateLibraryTypes(entry Entry) error {
	if len(entry.LibraryTypes) == 0 {
		return nil
	}
	specs := make([]sdk.LibraryTypeSpec, len(entry.LibraryTypes))
	for i, listing := range entry.LibraryTypes {
		specs[i] = sdk.LibraryTypeSpec{
			ID:          listing.ID,
			DisplayName: listing.DisplayName,
			Description: listing.Description,
			Icon:        listing.Icon,
			Group:       listing.Group,
			FamilyScope: listing.FamilyScope,
			Setup:       sdk.LibrarySetupSpec{Kind: listing.SetupKind},
		}
	}
	if err := sdk.ValidateLibraryTypeListings(specs); err != nil {
		return fmt.Errorf("%w: plugin %s: %v", ErrInvalid, entry.PluginID, err)
	}
	return nil
}
