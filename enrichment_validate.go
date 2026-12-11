package sdk

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// validateClientAuth checks a scraper's optional personal credential: it
// rides beside the scraper's own AuthRef as a plain header or query
// parameter that names a different secret and a different placement.
func validateClientAuth(scraper ScraperSpec) error {
	client := scraper.ClientAuth
	if client == nil {
		return nil
	}
	if scraper.AuthRef == "" {
		return errors.New("declares client auth without an AuthRef")
	}
	if !validAuthRef(client.AuthRef) {
		return fmt.Errorf("client auth AuthRef %q must be a plain credential name", client.AuthRef)
	}
	if client.AuthRef == scraper.AuthRef {
		return fmt.Errorf("client auth AuthRef %q must differ from the scraper AuthRef", client.AuthRef)
	}
	if scraper.Login != nil {
		for _, ref := range scraper.Login.SecretFields {
			if ref == client.AuthRef {
				return fmt.Errorf("client auth AuthRef %q must differ from the login secret refs", client.AuthRef)
			}
		}
	}
	kind, _, _ := strings.Cut(client.AuthStyle, ":")
	placement, ok := authPlacement(client.AuthStyle)
	if !ok || (kind != "header" && kind != "query") {
		return fmt.Errorf("client auth style %q must be \"header:<name>\" or \"query:<param>\"", client.AuthStyle)
	}
	if strings.HasPrefix(scraper.AuthStyle, "signature:") {
		return errors.New("client auth cannot ride a signature-authenticated scraper")
	}
	if own, ok := authPlacement(scraper.AuthStyle); ok && own == placement {
		return fmt.Errorf("client auth style %q reuses the scraper's own credential placement", client.AuthStyle)
	}
	if err := validateCredentialHelpFields(client.CredentialHelp); err != nil {
		return fmt.Errorf("client auth %w", err)
	}
	return nil
}

// credentialPlacement is where an AuthStyle puts its secret: a header name
// (case-folded) or a query parameter.
type credentialPlacement struct {
	kind string
	name string
}

// authPlacement resolves a valid AuthStyle to its placement. The bearer
// styles use the Authorization header; an empty style has no placement.
func authPlacement(style string) (credentialPlacement, bool) {
	if !ValidateAuthStyle(style) {
		return credentialPlacement{}, false
	}
	switch style {
	case "":
		return credentialPlacement{}, true
	case "bearer", "login-bearer":
		return credentialPlacement{kind: "header", name: "authorization"}, true
	}
	kind, name, _ := strings.Cut(style, ":")
	if kind == "header" {
		name = strings.ToLower(name)
	}
	return credentialPlacement{kind: kind, name: name}, true
}

// validateEntityEnrichment checks an entity-keyed enrichment scraper: an
// http-json lookup keyed by one declared field of a declared Entity kind,
// mapping onto that kind's fields and artwork slots, that identifies no
// Media. ranks records each kind's non-zero artwork precedence across the
// bundle so two enrichers never share a rank.
func validateEntityEnrichment(bundle Bundle, scraper ScraperSpec, kindArchetypes map[string]string, ranks map[string]string) error {
	spec := scraper.EntityEnrichment
	if spec == nil {
		return nil
	}
	if scraper.Kind != "http-json" {
		return fmt.Errorf("entity enrichment requires the http-json kind, got %q", scraper.Kind)
	}
	if !strings.Contains(scraper.LookupTemplate, "{id}") {
		return errors.New("entity enrichment lookup template must contain {id}")
	}
	if scraper.SearchTemplate != "" || len(scraper.LookupByIDTemplate) != 0 || scraper.ItemLookupTemplate != "" ||
		len(scraper.Children) != 0 || len(scraper.RequiredSearchHints) != 0 {
		return errors.New("entity enrichment never identifies Media: it declares only a LookupTemplate")
	}
	if len(scraper.FieldMap) != 0 || len(scraper.ArtworkMap) != 0 || len(scraper.SearchFieldMap) != 0 || len(scraper.SearchArtworkMap) != 0 ||
		len(scraper.ItemFieldMap) != 0 || len(scraper.ItemArtworkMap) != 0 || len(scraper.EntityMaps) != 0 ||
		len(scraper.ImpliedMediaFields) != 0 || len(scraper.DocumentMap) != 0 || len(scraper.CandidateArtworkSlots) != 0 ||
		len(scraper.LookupByIDRecordIDPaths) != 0 || len(scraper.FieldTypes) != 0 || len(scraper.Transforms) != 0 ||
		scraper.ArchiveBackfill || scraper.CandidatesPath != "" || scraper.CandidateIDPath != "" {
		return errors.New("entity enrichment maps through EntityEnrichment.FieldMap and ArtworkMap only, not the scraper's Media maps")
	}
	if kindArchetypes[spec.Kind] == "" {
		return fmt.Errorf("entity enrichment targets undeclared kind %q", spec.Kind)
	}
	kindFields := bundle.EntityFieldTypes(spec.Kind)
	if _, declared := kindFields[spec.KeyField]; !declared {
		return fmt.Errorf("entity enrichment key field %q is not declared on kind %q", spec.KeyField, spec.Kind)
	}
	if len(spec.FieldMap) == 0 && len(spec.ArtworkMap) == 0 {
		return errors.New("entity enrichment maps no fields and no artwork")
	}
	for _, field := range slices.Sorted(maps.Keys(spec.FieldMap)) {
		if _, declared := kindFields[field]; !declared {
			return fmt.Errorf("entity enrichment maps undeclared field %q of kind %q", field, spec.Kind)
		}
		if field == spec.KeyField {
			return fmt.Errorf("entity enrichment must not rewrite its key field %q", field)
		}
	}
	for _, slot := range slices.Sorted(maps.Keys(spec.ArtworkMap)) {
		if !slices.Contains(ArtworkSlots(), slot) {
			return fmt.Errorf("entity enrichment maps unknown artwork slot %q", slot)
		}
	}
	for _, named := range []struct {
		name  string
		paths map[string]string
	}{{"FieldMap", spec.FieldMap}, {"ArtworkMap", spec.ArtworkMap}} {
		name, paths := named.name, named.paths
		for _, key := range slices.Sorted(maps.Keys(paths)) {
			if strings.TrimSpace(paths[key]) == "" {
				return fmt.Errorf("entity enrichment %s entry %q has a blank path", name, key)
			}
			if err := validateNonListPath("EntityEnrichment."+name, paths[key]); err != nil {
				return fmt.Errorf("entity enrichment %s entry %q: %w", name, key, err)
			}
		}
	}
	if len(spec.ArtworkMap) != 0 && scraper.Attribution == nil {
		return errors.New("entity enrichment artwork requires an Attribution so clients can credit the source")
	}
	if spec.ArtworkPrecedence < 0 {
		return errors.New("entity enrichment artwork precedence must not be negative")
	}
	if spec.ArtworkPrecedence > 0 {
		key := spec.Kind + "\x00" + strconv.Itoa(spec.ArtworkPrecedence)
		if other := ranks[key]; other != "" {
			return fmt.Errorf("entity enrichment artwork precedence %d for kind %q is already used by scraper %q", spec.ArtworkPrecedence, spec.Kind, other)
		}
		ranks[key] = scraper.ID
	}
	return nil
}
