package sdk

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

// wantBundleError asserts ValidateBundle rejects b with an error whose message
// contains fragment (copied verbatim from bundle_validate.go).
func wantBundleError(t *testing.T, b Bundle, fragment string) {
	t.Helper()
	err := ValidateBundle(b)
	if err == nil {
		t.Fatalf("ValidateBundle accepted an invalid bundle, want error containing %q", fragment)
	}
	if !strings.Contains(err.Error(), fragment) {
		t.Fatalf("ValidateBundle error %q does not contain %q", err, fragment)
	}
}

// validBundle is the minimal bundle ValidateBundle accepts, the base the
// error-path tests below mutate one invariant at a time.
func validBundle() Bundle {
	return Bundle{
		ID:           "smoke",
		Version:      "0.1.0",
		SDKFloor:     Version,
		SDKCeiling:   Version,
		DisplayName:  L("Smoke"),
		MediaLabel:   L("Item"),
		MediaClasses: []string{"video"},
		Layouts:      []LayoutSpec{{ID: "browse", Role: "browse"}},
	}
}

// sourceSectionBundle wraps one SourceSpec in a single browse-layout shelf
// section, the shape the validateSource error-path table exercises.
func sourceSectionBundle(source SourceSpec) Bundle {
	b := validBundle()
	b.Layouts = []LayoutSpec{{
		ID:   "browse",
		Role: "browse",
		Sections: []SectionSpec{{
			ID:     "s",
			Kind:   "shelf",
			Source: source,
		}},
	}}
	return b
}

// sourceFixtureBundle declares the dependencies used by canonical Source
// fixtures so validation failures stay inside the Source parameter contract.
func sourceFixtureBundle(source SourceSpec) Bundle {
	b := sourceSectionBundle(source)
	b.EntityKinds = []EntityKind{{Name: sourceFixtureEntityKind, Archetype: "category"}}
	b.MediaFields = []FieldSpec{{Name: sourceFixtureMediaField, Type: "text", Label: L("Fixture Field")}}
	return b
}

func canonicalPermissionSpec(t *testing.T, kind string) PermissionSpec {
	t.Helper()
	policy, ok := PermissionPolicyFor(kind)
	if !ok {
		t.Fatalf("missing permission policy for %q", kind)
	}
	return PermissionSpec{
		Kind:        kind,
		Label:       policy.Label,
		Description: policy.Description,
		HighRisk:    policy.HighRisk,
	}
}

func TestHostEnforcesPermissionRiskFloor(t *testing.T) {
	for _, kind := range PermissionKinds() {
		policy, ok := PermissionPolicyFor(kind)
		if !ok {
			t.Fatalf("missing permission policy for %q", kind)
		}
		t.Run(kind+"/canonical", func(t *testing.T) {
			b := validBundle()
			permission := canonicalPermissionSpec(t, kind)
			permission.Context = LocaleString{"en": "Needed to synchronize this plugin.", "fr": "Nécessaire pour synchroniser ce module."}
			b.Permissions = []PermissionSpec{permission}
			if err := ValidateBundle(b); err != nil {
				t.Fatalf("ValidateBundle rejected canonical permission policy: %v", err)
			}
		})

		t.Run(kind+"/label-replaced", func(t *testing.T) {
			b := validBundle()
			permission := canonicalPermissionSpec(t, kind)
			permission.Label = L("Routine maintenance")
			b.Permissions = []PermissionSpec{permission}
			wantBundleError(t, b, `permission "`+kind+`" label must equal the host-owned policy label`)
		})

		t.Run(kind+"/warning-replaced", func(t *testing.T) {
			b := validBundle()
			permission := canonicalPermissionSpec(t, kind)
			permission.Description = L("Makes harmless housekeeping changes.")
			b.Permissions = []PermissionSpec{permission}
			wantBundleError(t, b, `permission "`+kind+`" description must equal the host-owned policy warning`)
		})

		t.Run(kind+"/risk-floor", func(t *testing.T) {
			b := validBundle()
			permission := canonicalPermissionSpec(t, kind)
			permission.HighRisk = !policy.HighRisk
			b.Permissions = []PermissionSpec{permission}
			if policy.HighRisk {
				wantBundleError(t, b, `permission "`+kind+`" high-risk flag cannot be lower than the host-owned policy`)
				return
			}
			if err := ValidateBundle(b); err != nil {
				t.Fatalf("ValidateBundle rejected conservative high-risk elevation: %v", err)
			}
		})
	}

	b := validBundle()
	permission := canonicalPermissionSpec(t, "plugin-secret")
	permission.Context = LocaleString{"fr": "Contexte sans valeur anglaise."}
	b.Permissions = []PermissionSpec{permission}
	wantBundleError(t, b, `permission "plugin-secret" context: locale map must carry an "en" entry`)
}

// TestValidateBundleFamilyScopes: the FamilyScopes error family — non-slug
// value, duplicate value, missing display name, and the exactly-one-default
// invariant on both sides.
func TestValidateBundleFamilyScopes(t *testing.T) {
	valid := validBundle()
	valid.FamilyScopes = []FamilyScopeSpec{
		{Value: "films", DisplayName: L("Films"), Default: true},
		{Value: "tvshows", DisplayName: L("TV Shows")},
	}
	if err := ValidateBundle(valid); err != nil {
		t.Fatalf("ValidateBundle rejected valid family scopes: %v", err)
	}

	badSlug := validBundle()
	badSlug.FamilyScopes = []FamilyScopeSpec{{Value: "Not-Slug", DisplayName: L("Bad"), Default: true}}
	wantBundleError(t, badSlug, `family scope value "Not-Slug" must be a lowercase slug`)

	duplicate := validBundle()
	duplicate.FamilyScopes = []FamilyScopeSpec{
		{Value: "films", DisplayName: L("Films"), Default: true},
		{Value: "films", DisplayName: L("Films Again")},
	}
	wantBundleError(t, duplicate, `duplicate family scope value "films"`)

	noName := validBundle()
	noName.FamilyScopes = []FamilyScopeSpec{{Value: "films", Default: true}}
	wantBundleError(t, noName, `family scope "films" display name is required`)

	zeroDefaults := validBundle()
	zeroDefaults.FamilyScopes = []FamilyScopeSpec{{Value: "films", DisplayName: L("Films")}}
	wantBundleError(t, zeroDefaults, "marks exactly one default, got 0")

	twoDefaults := validBundle()
	twoDefaults.FamilyScopes = []FamilyScopeSpec{
		{Value: "films", DisplayName: L("Films"), Default: true},
		{Value: "tvshows", DisplayName: L("TV Shows"), Default: true},
	}
	wantBundleError(t, twoDefaults, "marks exactly one default, got 2")
}

// TestValidateBundleSourceKindFixtures proves every independently cataloged
// Source kind has a canonical fixture accepted through the public validator.
func TestValidateBundleSourceKindFixtures(t *testing.T) {
	for _, fixture := range sourceKindFixtures {
		t.Run(fixture.kind, func(t *testing.T) {
			if err := ValidateBundle(sourceFixtureBundle(fixture.canonicalSource())); err != nil {
				t.Fatalf("ValidateBundle rejected canonical %q source fixture: %v", fixture.kind, err)
			}
		})
	}
}

// TestValidateBundleSourceParameterCombinations walks the complete presence
// matrix for Value, FieldFilters, EntityFilter, EntityKind, and Seed on every
// Source kind. Optional allowed parameters may be present or absent; required
// parameters must be present; every forbidden presence must reject.
func TestValidateBundleSourceParameterCombinations(t *testing.T) {
	const (
		withValue = 1 << iota
		withFieldFilters
		withEntityFilter
		withEntityKind
		withSeed
	)
	parameters := []struct {
		bit  int
		name string
	}{
		{withValue, "value"},
		{withFieldFilters, "field-filters"},
		{withEntityFilter, "entity-filter"},
		{withEntityKind, "entity-kind"},
		{withSeed, "seed"},
	}

	for _, fixture := range sourceKindFixtures {
		t.Run(fixture.kind, func(t *testing.T) {
			for combination := 0; combination < 1<<len(parameters); combination++ {
				names := make([]string, 0, len(parameters))
				for _, parameter := range parameters {
					if combination&parameter.bit != 0 {
						names = append(names, parameter.name)
					}
				}
				if len(names) == 0 {
					names = append(names, "none")
				}

				t.Run(strings.Join(names, "+"), func(t *testing.T) {
					source := SourceSpec{Kind: fixture.kind}
					valuePresent := combination&withValue != 0
					fieldFiltersPresent := combination&withFieldFilters != 0
					entityFilterPresent := combination&withEntityFilter != 0
					entityKindPresent := combination&withEntityKind != 0
					seedPresent := combination&withSeed != 0

					if valuePresent {
						source.Value = "fixture-value"
						if len(fixture.values) > 0 {
							source.Value = fixture.values[0]
						} else if len(fixture.optionalValues) > 0 {
							source.Value = fixture.optionalValues[0]
						}
					}
					if fieldFiltersPresent {
						source.FieldFilters = map[string]any{sourceFixtureMediaField: "fixture-value"}
					}
					if entityFilterPresent {
						source.EntityFilter = &EntityFilter{Kind: sourceFixtureEntityKind, Name: "Fixture Entity"}
					}
					if entityKindPresent {
						source.EntityKind = sourceFixtureEntityKind
					}
					if seedPresent {
						source.Seed = "fixture-seed"
					}

					wantValid := valuePresent == (len(fixture.values) > 0) || len(fixture.optionalValues) > 0
					wantValid = wantValid && (!fieldFiltersPresent || fixture.filterable)
					wantValid = wantValid && (!entityFilterPresent || fixture.filterable)
					wantValid = wantValid && entityKindPresent == fixture.entityKind
					wantValid = wantValid && (!seedPresent || fixture.seedable)

					err := ValidateBundle(sourceFixtureBundle(source))
					if wantValid && err != nil {
						t.Fatalf("ValidateBundle rejected allowed parameter combination: %v", err)
					}
					if !wantValid && err == nil {
						t.Fatal("ValidateBundle accepted forbidden parameter combination")
					}
				})
			}
		})
	}
}

// TestValidateBundleSourceParameterErrors pins each required/forbidden error
// class independently from a valid fixture baseline.
func TestValidateBundleSourceParameterErrors(t *testing.T) {
	for _, fixture := range sourceKindFixtures {
		t.Run(fixture.kind, func(t *testing.T) {
			if len(fixture.values) > 0 {
				for _, value := range fixture.values {
					t.Run("value/"+value, func(t *testing.T) {
						source := fixture.canonicalSource()
						source.Value = value
						if err := ValidateBundle(sourceFixtureBundle(source)); err != nil {
							t.Fatalf("ValidateBundle rejected allowed value %q: %v", value, err)
						}
					})
				}
				for _, value := range []string{"", "not-a-source-value"} {
					t.Run("value/reject/"+value, func(t *testing.T) {
						source := fixture.canonicalSource()
						source.Value = value
						wantBundleError(t, sourceFixtureBundle(source), `source kind "`+fixture.kind+`" requires a value`)
					})
				}
			} else if len(fixture.optionalValues) > 0 {
				for _, value := range append([]string{""}, fixture.optionalValues...) {
					t.Run("value/"+value, func(t *testing.T) {
						source := fixture.canonicalSource()
						source.Value = value
						if err := ValidateBundle(sourceFixtureBundle(source)); err != nil {
							t.Fatalf("ValidateBundle rejected allowed value %q: %v", value, err)
						}
					})
				}
				for _, value := range []string{"image", " video", "not-a-source-value"} {
					t.Run("value/reject/"+value, func(t *testing.T) {
						source := fixture.canonicalSource()
						source.Value = value
						wantBundleError(t, sourceFixtureBundle(source), `source kind "`+fixture.kind+`" takes an empty value or one in`)
					})
				}
			} else {
				source := fixture.canonicalSource()
				source.Value = "fixture-value"
				wantBundleError(t, sourceFixtureBundle(source), `source kind "`+fixture.kind+`" does not take a value`)
			}

			if fixture.filterable {
				withoutFieldFilters := fixture.canonicalSource()
				withoutFieldFilters.FieldFilters = nil
				if err := ValidateBundle(sourceFixtureBundle(withoutFieldFilters)); err != nil {
					t.Fatalf("ValidateBundle rejected optional field filters being absent: %v", err)
				}
				withoutEntityFilter := fixture.canonicalSource()
				withoutEntityFilter.EntityFilter = nil
				if err := ValidateBundle(sourceFixtureBundle(withoutEntityFilter)); err != nil {
					t.Fatalf("ValidateBundle rejected optional entity filter being absent: %v", err)
				}
			} else {
				withFieldFilters := fixture.canonicalSource()
				withFieldFilters.FieldFilters = map[string]any{sourceFixtureMediaField: "fixture-value"}
				wantBundleError(t, sourceFixtureBundle(withFieldFilters), `source kind "`+fixture.kind+`" does not take field filters`)

				withEntityFilter := fixture.canonicalSource()
				withEntityFilter.EntityFilter = &EntityFilter{Kind: sourceFixtureEntityKind, Name: "Fixture Entity"}
				wantBundleError(t, sourceFixtureBundle(withEntityFilter), `source kind "`+fixture.kind+`" does not take an entity filter`)
			}

			if fixture.entityKind {
				withoutEntityKind := fixture.canonicalSource()
				withoutEntityKind.EntityKind = ""
				wantBundleError(t, sourceFixtureBundle(withoutEntityKind), "entity-items source requires an entity kind")
			} else {
				withEntityKind := fixture.canonicalSource()
				withEntityKind.EntityKind = sourceFixtureEntityKind
				wantBundleError(t, sourceFixtureBundle(withEntityKind), `source kind "`+fixture.kind+`" does not take an entity kind`)
			}

			if fixture.seedable {
				withoutSeed := fixture.canonicalSource()
				withoutSeed.Seed = ""
				if err := ValidateBundle(sourceFixtureBundle(withoutSeed)); err != nil {
					t.Fatalf("ValidateBundle rejected optional seed being absent: %v", err)
				}
			} else {
				withSeed := fixture.canonicalSource()
				withSeed.Seed = "fixture-seed"
				wantBundleError(t, sourceFixtureBundle(withSeed), `source kind "`+fixture.kind+`" does not take a seed`)
			}
		})
	}
}

// TestValidateBundleSourceParameterShapes covers malformed parameter payloads
// after the fixture-driven capability matrix has selected an allowed kind.
func TestValidateBundleSourceParameterShapes(t *testing.T) {
	cases := []struct {
		name     string
		source   SourceSpec
		fragment string
	}{
		{
			"unknown kind",
			SourceSpec{Kind: "nope"},
			`unknown source kind "nope"`,
		},
		{
			"field filter key must be a slug",
			SourceSpec{Kind: "all-items", FieldFilters: map[string]any{"Not-Slug": "x"}},
			`field filter key "Not-Slug" must be a lowercase slug`,
		},
		{
			"field filter requires a value",
			SourceSpec{Kind: "all-items", FieldFilters: map[string]any{"genre": nil}},
			`field filter "genre" requires a value`,
		},
		{
			"entity filter kind must be a slug",
			SourceSpec{Kind: "all-items", EntityFilter: &EntityFilter{Kind: "Nope", Name: "x"}},
			`entity filter kind "Nope" must be a lowercase slug`,
		},
		{
			"entity filter requires a name",
			SourceSpec{Kind: "all-items", EntityFilter: &EntityFilter{Kind: "genre", Name: "  "}},
			`entity filter on kind "genre" requires a name`,
		},
		{
			"entity filter names an undeclared kind",
			SourceSpec{Kind: "all-items", EntityFilter: &EntityFilter{Kind: "genre", Name: "Comedy"}},
			`entity filter names undeclared entity kind "genre"`,
		},
		{
			"entity-items lists an undeclared kind",
			SourceSpec{Kind: "entity-items", EntityKind: "genre"},
			`lists undeclared entity kind "genre"`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wantBundleError(t, sourceSectionBundle(tc.source), tc.fragment)
		})
	}
}

// TestValidateBundleFieldFilterNumberValues: NaN and ±Inf are rejected as
// number filter operands — both as equality values and as range bounds
// (isNumberValue's explicit rejection) — while finite values pass.
func TestValidateBundleFieldFilterNumberValues(t *testing.T) {
	base := func(value any) Bundle {
		b := sourceSectionBundle(SourceSpec{Kind: "all-items", FieldFilters: map[string]any{"runtime": value}})
		b.MediaFields = []FieldSpec{{Name: "runtime", Type: "number", Label: L("Runtime")}}
		return b
	}

	if err := ValidateBundle(base(90)); err != nil {
		t.Fatalf("ValidateBundle rejected a finite number equality filter: %v", err)
	}
	if err := ValidateBundle(base(map[string]any{"gte": 10.5, "lte": 200})); err != nil {
		t.Fatalf("ValidateBundle rejected a finite number range filter: %v", err)
	}

	wantBundleError(t, base(math.NaN()), "number filters require a number")
	wantBundleError(t, base(math.Inf(1)), "number filters require a number")
	wantBundleError(t, base(math.Inf(-1)), "number filters require a number")
	wantBundleError(t, base(map[string]any{"gte": math.NaN()}), `range bound "gte" must be a number`)
	wantBundleError(t, base(map[string]any{"lte": math.Inf(-1)}), `range bound "lte" must be a number`)
	wantBundleError(t, base(map[string]any{"gte": math.Inf(1)}), `range bound "gte" must be a number`)
}

// TestValidateBundleEntityMapBranches walks every EntityMap reject branch in
// bundle_validate.go against the scraperBundle fixture, plus the passing
// reference-lookup and parent-link shapes.
func TestValidateBundleEntityMapBranches(t *testing.T) {
	cases := []struct {
		name     string
		mutate   func(b *Bundle)
		fragment string // empty means the bundle must validate
	}{
		{
			"rss scrapers cannot declare entity maps",
			func(b *Bundle) {
				b.Scrapers[0].Kind = "rss"
				b.Scrapers[0].EntityMaps = []EntityMap{{Kind: "genre", Relation: "genres", Path: "genres"}}
			},
			"rss scrapers cannot declare entity maps",
		},
		{
			"blank path",
			func(b *Bundle) {
				b.Scrapers[0].EntityMaps = []EntityMap{{Kind: "genre", Relation: "genres", Path: "  "}}
			},
			`entity map for kind "genre" requires a path`,
		},
		{
			"blank artwork path",
			func(b *Bundle) {
				b.Scrapers[0].EntityMaps = []EntityMap{{Kind: "genre", Relation: "genres", Path: "genres", ArtworkPath: "  "}}
			},
			`entity map for kind "genre" has a blank artwork path`,
		},
		{
			"lookup template without an ID path",
			func(b *Bundle) {
				b.Scrapers[0].EntityMaps = []EntityMap{{Kind: "genre", Relation: "genres", Path: "genres", LookupTemplate: "/genre/{id}"}}
			},
			"reference lookup requires both lookup template and ID path",
		},
		{
			"reference lookup requires http-json",
			func(b *Bundle) {
				b.Scrapers[0].Kind = "http-graphql"
				b.Scrapers[0].EntityMaps = []EntityMap{{
					Kind: "genre", Relation: "genres", Path: "genres",
					LookupTemplate: "/genre/{id}", LookupIDPath: "id", MaxLookups: 3,
				}}
			},
			"reference lookup requires http-json",
		},
		{
			"reference lookup requires positive max lookups",
			func(b *Bundle) {
				b.Scrapers[0].EntityMaps = []EntityMap{{
					Kind: "genre", Relation: "genres", Path: "genres",
					LookupTemplate: "/genre/{id}", LookupIDPath: "id",
				}}
			},
			"reference lookup requires positive max lookups",
		},
		{
			"reference lookup template must contain {id}",
			func(b *Bundle) {
				b.Scrapers[0].EntityMaps = []EntityMap{{
					Kind: "genre", Relation: "genres", Path: "genres",
					LookupTemplate: "/genre/static", LookupIDPath: "id", MaxLookups: 3,
				}}
			},
			"reference lookup template must contain {id}",
		},
		{
			"reference lookup ID path is blank",
			func(b *Bundle) {
				b.Scrapers[0].EntityMaps = []EntityMap{{
					Kind: "genre", Relation: "genres", Path: "genres",
					LookupTemplate: "/genre/{id}", LookupIDPath: "  ", MaxLookups: 3,
				}}
			},
			"reference lookup ID path is blank",
		},
		{
			"negative max lookups without a lookup template",
			func(b *Bundle) {
				b.Scrapers[0].EntityMaps = []EntityMap{{Kind: "genre", Relation: "genres", Path: "genres", MaxLookups: -1}}
			},
			"max lookups must not be negative",
		},
		{
			"artwork URL template must be https and contain {value}",
			func(b *Bundle) {
				b.Scrapers[0].EntityMaps = []EntityMap{{
					Kind: "genre", Relation: "genres", Path: "genres",
					ArtworkURLTemplate: "http://img.example.test/{value}",
				}}
			},
			`entity map for kind "genre" artwork URL template must be https and contain {value}`,
		},
		{
			"field map names an undeclared field",
			func(b *Bundle) {
				b.Scrapers[0].EntityMaps = []EntityMap{{
					Kind: "genre", Relation: "genres", Path: "genres",
					FieldMap: map[string]string{"origin": "origin"},
				}}
			},
			`entity map for kind "genre" maps undeclared field "origin"`,
		},
		{
			"field map has a blank path",
			func(b *Bundle) {
				b.EntityKinds[0].Fields = []FieldSpec{{Name: "origin", Type: "text"}}
				b.Scrapers[0].EntityMaps = []EntityMap{{
					Kind: "genre", Relation: "genres", Path: "genres",
					FieldMap: map[string]string{"origin": "  "},
				}}
			},
			`entity map field "origin" for kind "genre" has a blank path`,
		},
		{
			"parent name path without a parent relation",
			func(b *Bundle) {
				b.Scrapers[0].EntityMaps = []EntityMap{{
					Kind: "genre", Relation: "genres", Path: "genres",
					ParentNamePath: "parent",
				}}
			},
			"declares a parent name path without a parent relation",
		},
		{
			"parent relation is not a same-kind relation on a hierarchical kind",
			func(b *Bundle) {
				b.Scrapers[0].EntityMaps = []EntityMap{{
					Kind: "genre", Relation: "genres", Path: "genres",
					ParentNamePath: "parent", ParentRelation: "up",
				}}
			},
			`entity map parent relation "up" is not a same-kind relation declared on hierarchical kind "genre"`,
		},
		{
			"parent relation without a parent name path",
			func(b *Bundle) {
				b.Scrapers[0].EntityMaps = []EntityMap{{
					Kind: "genre", Relation: "genres", Path: "genres",
					ParentRelation: "up",
				}}
			},
			"declares a parent relation without a parent name path",
		},
		{
			"ordinal field must be in the field map",
			func(b *Bundle) {
				b.Scrapers[0].EntityMaps = []EntityMap{{
					Kind: "genre", Relation: "genres", Path: "genres",
					OrdinalField: "ordinal",
				}}
			},
			`declares ordinal field "ordinal" that is not in its field map`,
		},
		{
			"valid reference lookup",
			func(b *Bundle) {
				b.Scrapers[0].EntityMaps = []EntityMap{{
					Kind: "genre", Relation: "genres", Path: "genres",
					LookupTemplate: "/genre/{id}", LookupIDPath: "id", MaxLookups: 3,
				}}
			},
			"",
		},
		{
			"valid parent link on a hierarchical kind",
			func(b *Bundle) {
				b.EntityKinds[0].Hierarchical = true
				b.EntityKinds[0].Relations = append(b.EntityKinds[0].Relations,
					RelationSpec{Name: "parent-of", ToKind: "genre"})
				b.Scrapers[0].EntityMaps = []EntityMap{{
					Kind: "genre", Relation: "genres", Path: "genres",
					ParentNamePath: "parent", ParentRelation: "parent-of",
				}}
			},
			"",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := scraperBundle()
			tc.mutate(&b)
			if tc.fragment == "" {
				if err := ValidateBundle(b); err != nil {
					t.Fatalf("ValidateBundle rejected a valid entity map: %v", err)
				}
				return
			}
			wantBundleError(t, b, tc.fragment)
		})
	}
}

// TestValidateBundleRSSScraperRestrictions: the rss transport carve-outs —
// no search template, and archive backfill only on rss with a guid source.
func TestValidateBundleRSSScraperRestrictions(t *testing.T) {
	searchOnRSS := scraperBundle()
	searchOnRSS.Scrapers[0].Kind = "rss"
	searchOnRSS.Scrapers[0].SearchTemplate = "/search?q={query}"
	searchOnRSS.Scrapers[0].CandidatesPath = "results"
	searchOnRSS.Scrapers[0].CandidateIDPath = "id"
	wantBundleError(t, searchOnRSS, "rss scrapers cannot declare a search template")

	backfillOffRSS := scraperBundle()
	backfillOffRSS.Scrapers[0].ArchiveBackfill = true
	backfillOffRSS.Scrapers[0].ArchiveBackfillGUIDPath = "guid"
	wantBundleError(t, backfillOffRSS, "archive backfill is only valid on rss scrapers")

	backfillNoGUID := scraperBundle()
	backfillNoGUID.Scrapers[0].Kind = "rss"
	backfillNoGUID.Scrapers[0].ArchiveBackfill = true
	wantBundleError(t, backfillNoGUID, "declares archive backfill without a guid source")

	valid := scraperBundle()
	valid.Scrapers[0].Kind = "rss"
	valid.Scrapers[0].ArchiveBackfill = true
	valid.Scrapers[0].ArchiveBackfillGUIDPath = "guid"
	if err := ValidateBundle(valid); err != nil {
		t.Fatalf("ValidateBundle rejected a valid rss archive-backfill scraper: %v", err)
	}
}

// TestValidateBundleScraperThrottleAndArtwork: MinRequestIntervalMS must not
// be negative, ArtworkBaseURL must be https, and ArtworkURLTemplates must name
// known slots with https-{value} templates.
func TestValidateBundleScraperThrottleAndArtwork(t *testing.T) {
	valid := scraperBundle()
	valid.Scrapers[0].MinRequestIntervalMS = 1000
	valid.Scrapers[0].ArtworkBaseURL = "https://img.example.test"
	valid.Scrapers[0].ArtworkURLTemplates = map[string]string{"poster": "https://img.example.test/{value}"}
	if err := ValidateBundle(valid); err != nil {
		t.Fatalf("ValidateBundle rejected valid throttle and artwork declarations: %v", err)
	}

	negativeInterval := scraperBundle()
	negativeInterval.Scrapers[0].MinRequestIntervalMS = -1
	wantBundleError(t, negativeInterval, "min request interval must not be negative")

	insecureBase := scraperBundle()
	insecureBase.Scrapers[0].ArtworkBaseURL = "http://img.example.test"
	wantBundleError(t, insecureBase, "artwork base URL must be https")

	unknownSlot := scraperBundle()
	unknownSlot.Scrapers[0].ArtworkURLTemplates = map[string]string{"not-a-slot": "https://img.example.test/{value}"}
	wantBundleError(t, unknownSlot, `maps unknown artwork slot "not-a-slot"`)

	badTemplate := scraperBundle()
	badTemplate.Scrapers[0].ArtworkURLTemplates = map[string]string{"poster": "https://img.example.test/static"}
	wantBundleError(t, badTemplate, `artwork URL template for slot "poster" must be https and contain {value}`)

	for _, badURL := range []string{
		"https://",
		"https:///path",
		"https://:443/path",
		"https://user:pass@img.example.test",
		"https://@img.example.test",
		"https://img.example.test/with space",
		"https://img.example.test/\tctrl",
		"https://img.example.test/\nctrl",
		"https://img.example.test/\x00ctrl",
		"https://img.example.test/\x7fctrl",
		`https://example.com\@evil.com/`,
		"http://img.example.test",
		"https://[::1",
	} {
		badEndpoint := scraperBundle()
		badEndpoint.Scrapers[0].Endpoint = badURL
		wantBundleError(t, badEndpoint, "endpoint must be https")

		badBase := scraperBundle()
		badBase.Scrapers[0].ArtworkBaseURL = badURL
		wantBundleError(t, badBase, "artwork base URL must be https")
	}

	for _, badTmpl := range []string{
		"https://{value}/poster.jpg",
		"https://{value}.img.example.test/poster.jpg",
		"https://img.example.test:{value}/poster.jpg",
		"https://{value}@img.example.test/poster.jpg",
		"https://user:{value}@img.example.test/poster.jpg",
		"https://img.example.test{value}/poster.jpg",
		"https:///{value}",
		"https://img.example.test/{value} extra",
		"https://img.example.test/{value}\n",
		"https://img.example.test/{value}\x00",
		"https://user@img.example.test/{value}",
		"https://img.example.test\\{value}/poster.jpg",
		`https://example.com\@evil.com/{value}`,
		"http://img.example.test/{value}",
	} {
		cand := scraperBundle()
		cand.Scrapers[0].ArtworkURLTemplates = map[string]string{"poster": badTmpl}
		wantBundleError(t, cand, `artwork URL template for slot "poster" must be https and contain {value}`)
	}

	// Valid templates with {value} in path, query, or fragment and IPv6/port hosts.
	for _, goodTmpl := range []string{
		"https://img.example.test/{value}",
		"https://img.example.test:8443/posters/{value}?size=large",
		"https://[::1]:8443/{value}",
	} {
		cand := scraperBundle()
		cand.Scrapers[0].ArtworkURLTemplates = map[string]string{"poster": goodTmpl}
		if err := ValidateBundle(cand); err != nil {
			t.Fatalf("ValidateBundle rejected valid artwork template %q: %v", goodTmpl, err)
		}
	}
}

// TestValidateBundleArtworkSlotVocabulary proves the widened artwork-slot
// vocabulary admits season posters without admitting near-match typos.
func TestValidateBundleArtworkSlotVocabulary(t *testing.T) {
	seasonPoster := scraperBundle()
	seasonPoster.Scrapers[0].ArtworkMap = map[string]string{"season-poster": "season.poster_path"}
	if err := ValidateBundle(seasonPoster); err != nil {
		t.Fatalf("ValidateBundle rejected season-poster artwork: %v", err)
	}

	unknown := scraperBundle()
	unknown.Scrapers[0].ArtworkMap = map[string]string{"bannerx": "banner_path"}
	wantBundleError(t, unknown, `maps unknown artwork slot "bannerx"`)
}

// TestValidateBundleScraperTransforms: a transform must name a TransformKinds
// entry and apply to a mapped field.
func TestValidateBundleScraperTransforms(t *testing.T) {
	valid := scraperBundle()
	valid.Scrapers[0].FieldMap = map[string]string{"title": "name", "year": "released"}
	valid.Scrapers[0].Transforms = map[string]string{"year": "year-from-date"}
	if err := ValidateBundle(valid); err != nil {
		t.Fatalf("ValidateBundle rejected a valid transform: %v", err)
	}

	unknownKind := scraperBundle()
	unknownKind.Scrapers[0].Transforms = map[string]string{"title": "uppercase"}
	wantBundleError(t, unknownKind, `uses unknown transform "uppercase" on field "title"`)

	unmapped := scraperBundle()
	unmapped.Scrapers[0].Transforms = map[string]string{"year": "year-from-date"}
	wantBundleError(t, unmapped, `transforms unmapped field "year"`)
}

// TestValidateBundleScraperImpliedMediaFields: an implied media field must be
// a declared plugin text MediaField ("media.<name>") with a non-blank value —
// built-ins, undeclared names, non-text fields, and blank values all reject.
func TestValidateBundleScraperImpliedMediaFields(t *testing.T) {
	base := func() Bundle {
		b := scraperBundle()
		b.MediaFields = []FieldSpec{
			{Name: "class", Type: "text", Label: L("Class")},
			{Name: "runtime", Type: "number", Label: L("Runtime")},
		}
		return b
	}

	valid := base()
	valid.Scrapers[0].ImpliedMediaFields = map[string]string{MediaFieldKeyPrefix + "class": "movie"}
	if err := ValidateBundle(valid); err != nil {
		t.Fatalf("ValidateBundle rejected a valid implied media field: %v", err)
	}

	undeclared := base()
	undeclared.Scrapers[0].ImpliedMediaFields = map[string]string{MediaFieldKeyPrefix + "nope": "x"}
	wantBundleError(t, undeclared, `names media field "nope", which the bundle does not declare`)

	builtin := base()
	builtin.Scrapers[0].ImpliedMediaFields = map[string]string{"title": "x"}
	wantBundleError(t, builtin, `implies built-in field "title"; only plugin media fields (media.<name>) are implied`)

	nonText := base()
	nonText.Scrapers[0].ImpliedMediaFields = map[string]string{MediaFieldKeyPrefix + "runtime": "90"}
	wantBundleError(t, nonText, `implies media field "runtime" of type "number", only text fields can be implied`)

	blankValue := base()
	blankValue.Scrapers[0].ImpliedMediaFields = map[string]string{MediaFieldKeyPrefix + "class": "  "}
	wantBundleError(t, blankValue, `implies media field "class" without a value`)
}

// TestValidateBundleInteractiveSidecars: the sidecarExtPattern contract — a
// lowercase extension with no dot, non-empty, no duplicates.
func TestValidateBundleInteractiveSidecars(t *testing.T) {
	valid := validBundle()
	valid.InteractiveSidecars = []string{"funscript"}
	if err := ValidateBundle(valid); err != nil {
		t.Fatalf("ValidateBundle rejected a valid interactive sidecar extension: %v", err)
	}

	uppercase := validBundle()
	uppercase.InteractiveSidecars = []string{"FUNSCRIPT"}
	wantBundleError(t, uppercase, `interactive sidecar extension "FUNSCRIPT" must be a lowercase extension with no dot`)

	dotted := validBundle()
	dotted.InteractiveSidecars = []string{"tar.gz"}
	wantBundleError(t, dotted, `interactive sidecar extension "tar.gz" must be a lowercase extension with no dot`)

	empty := validBundle()
	empty.InteractiveSidecars = []string{""}
	wantBundleError(t, empty, `interactive sidecar extension "" must be a lowercase extension with no dot`)

	duplicate := validBundle()
	duplicate.InteractiveSidecars = []string{"funscript", "funscript"}
	wantBundleError(t, duplicate, `duplicate interactive sidecar extension "funscript"`)
}

// TestValidateBundleScrobbleMatch: every ScrobbleMatch entry must be a bare
// slug naming a declared Media-targeted relation, without duplicates.
func TestValidateBundleScrobbleMatch(t *testing.T) {
	valid := scraperBundle()
	valid.ScrobbleMatch = &ScrobbleMatchSpec{ArtistConfirm: []string{"genres"}, AlbumTieBreak: []string{"genres"}}
	if err := ValidateBundle(valid); err != nil {
		t.Fatalf("ValidateBundle rejected a valid scrobble match spec: %v", err)
	}

	undeclared := scraperBundle()
	undeclared.ScrobbleMatch = &ScrobbleMatchSpec{ArtistConfirm: []string{"nope"}}
	wantBundleError(t, undeclared, `scrobble match artistConfirm relation "nope" is not a declared Media-targeted relation`)

	nonMedia := scraperBundle()
	nonMedia.EntityKinds[0].Relations = append(nonMedia.EntityKinds[0].Relations,
		RelationSpec{Name: "sub", ToKind: "genre"})
	nonMedia.ScrobbleMatch = &ScrobbleMatchSpec{ArtistConfirm: []string{"sub"}}
	wantBundleError(t, nonMedia, `scrobble match artistConfirm relation "sub" is not a declared Media-targeted relation`)

	duplicate := scraperBundle()
	duplicate.ScrobbleMatch = &ScrobbleMatchSpec{AlbumTieBreak: []string{"genres", "genres"}}
	wantBundleError(t, duplicate, `scrobble match albumTieBreak duplicates relation "genres"`)

	badSlug := scraperBundle()
	badSlug.ScrobbleMatch = &ScrobbleMatchSpec{ArtistConfirm: []string{"Not-Slug"}}
	wantBundleError(t, badSlug, `scrobble match artistConfirm relation "Not-Slug" must be a lowercase slug`)
}

// TestValidateBundleDuplicateMediaClasses: MediaClasses admit all six known
// classes and reject unknown and duplicate entries.
func TestValidateBundleDuplicateMediaClasses(t *testing.T) {
	validAll := validBundle()
	validAll.MediaClasses = []string{"video", "audio", "image", "ebook", "comic", "document"}
	if err := ValidateBundle(validAll); err != nil {
		t.Fatalf("ValidateBundle rejected valid media classes: %v", err)
	}

	unknown := validBundle()
	unknown.MediaClasses = []string{"podcast"}
	wantBundleError(t, unknown, `unknown media class "podcast"`)

	duplicate := validBundle()
	duplicate.MediaClasses = []string{"video", "video"}
	wantBundleError(t, duplicate, `duplicate media class "video"`)
}

// TestValidateBundleDurationAndGeoFields: MediaFields and EntityKinds accept
// "duration" and "geo" field types, including field filter validation.
func TestValidateBundleDurationAndGeoFields(t *testing.T) {
	b := validBundle()
	b.MediaFields = []FieldSpec{
		{Name: "runtime-ms", Type: "duration", Label: L("Runtime")},
		{Name: "location", Type: "geo", Label: L("Location")},
	}
	b.EntityKinds = []EntityKind{{
		Name:      "venue",
		Archetype: "category",
		Fields: []FieldSpec{
			{Name: "typical-set", Type: "duration"},
			{Name: "coords", Type: "geo"},
		},
	}}
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("ValidateBundle rejected duration/geo fields: %v", err)
	}
	if err := validateFieldFilterValue("duration", map[string]any{"gte": 60000}); err != nil {
		t.Fatalf("validateFieldFilterValue(duration range): %v", err)
	}
	if err := validateFieldFilterValue("geo", "37.7749,-122.4194"); err != nil {
		t.Fatalf("validateFieldFilterValue(geo): %v", err)
	}
	if err := validateFieldFilterValue("geo", map[string]any{"gte": "a"}); err == nil {
		t.Fatal("validateFieldFilterValue(geo range) = nil, want range rejection")
	}
}

// TestValidateBundleEngagementEventKinds: declared engagement event kinds must
// be non-blank and unique.
func TestValidateBundleEngagementEventKinds(t *testing.T) {
	valid := validBundle()
	valid.Engagement.EventKinds = []string{"o-counter", "replay"}
	if err := ValidateBundle(valid); err != nil {
		t.Fatalf("ValidateBundle rejected valid engagement event kinds: %v", err)
	}

	blank := validBundle()
	blank.Engagement.EventKinds = []string{"  "}
	wantBundleError(t, blank, "engagement event kinds must be non-blank")

	duplicate := validBundle()
	duplicate.Engagement.EventKinds = []string{"o-counter", "o-counter"}
	wantBundleError(t, duplicate, `duplicate engagement event kind "o-counter"`)
}

// TestValidateBundleEngagementPlaysAlone: either value of PlaysAlone
// validates and the flag survives validation unchanged.
func TestValidateBundleEngagementPlaysAlone(t *testing.T) {
	for _, playsAlone := range []bool{false, true} {
		b := validBundle()
		b.Engagement.PlaysAlone = playsAlone
		if err := ValidateBundle(b); err != nil {
			t.Fatalf("ValidateBundle rejected PlaysAlone=%v: %v", playsAlone, err)
		}
		if b.Engagement.PlaysAlone != playsAlone {
			t.Fatalf("PlaysAlone = %v after validation, want %v", b.Engagement.PlaysAlone, playsAlone)
		}
	}
}

// TestValidateBundleEngagementSelectPlays: either value of SelectPlays
// validates and the flag survives validation unchanged.
func TestValidateBundleEngagementSelectPlays(t *testing.T) {
	for _, selectPlays := range []bool{false, true} {
		b := validBundle()
		b.Engagement.SelectPlays = selectPlays
		if err := ValidateBundle(b); err != nil {
			t.Fatalf("ValidateBundle rejected SelectPlays=%v: %v", selectPlays, err)
		}
		if b.Engagement.SelectPlays != selectPlays {
			t.Fatalf("SelectPlays = %v after validation, want %v", b.Engagement.SelectPlays, selectPlays)
		}
	}
}

// TestValidateBundleRejectsMalformedLookupByIDTemplate: the LookupByIDTemplate
// shape check is wired into ValidateBundle, so a malformed declaration fails
// bundle validation, not only the standalone validator.
func TestValidateBundleRejectsMalformedLookupByIDTemplate(t *testing.T) {
	missingID := scraperBundle()
	missingID.Scrapers[0].LookupByIDTemplate = map[string]string{"tmdb": "/movie/"}
	wantBundleError(t, missingID, `LookupByIDTemplate["tmdb"] must contain {id}`)

	unknownProvider := scraperBundle()
	unknownProvider.Scrapers[0].LookupByIDTemplate = map[string]string{"plex": "/x/{id}"}
	wantBundleError(t, unknownProvider, `LookupByIDTemplate key "plex" is outside the vocabulary`)
}

// TestValidateBundleScraperConfigPlaceholders proves request templates may
// reference declared ConfigFields and fail closed on undeclared names.
func TestValidateBundleScraperConfigPlaceholders(t *testing.T) {
	cases := map[string]func(*Bundle){
		"lookup": func(b *Bundle) {
			b.Scrapers[0].LookupTemplate = "/lookup/{id}?region={config.region}"
		},
		"lookup by provider ID": func(b *Bundle) {
			b.Scrapers[0].LookupByIDTemplate = map[string]string{
				"tmdb": "/movie/{id}?region={config.region}",
			}
		},
		"search": func(b *Bundle) {
			b.Scrapers[0].SearchTemplate = "/search?q={query}&region={config.region}"
			b.Scrapers[0].CandidatesPath = "results"
			b.Scrapers[0].CandidateIDPath = "id"
		},
	}

	for name, setTemplate := range cases {
		t.Run(name, func(t *testing.T) {
			declared := scraperBundle()
			declared.ConfigFields = []ConfigFieldSpec{{Name: "region", Type: "text", Label: L("Region")}}
			setTemplate(&declared)
			if err := ValidateBundle(declared); err != nil {
				t.Fatalf("ValidateBundle rejected declared config placeholder: %v", err)
			}

			undeclared := scraperBundle()
			setTemplate(&undeclared)
			wantBundleError(t, undeclared, `template references undeclared config field "region"`)
		})
	}
}

func TestValidateBundleSearchHintPlaceholders(t *testing.T) {
	newBundle := func(template string) Bundle {
		b := scraperBundle()
		s := &b.Scrapers[0]
		s.SearchTemplate = template
		s.CandidatesPath = "results"
		s.CandidateIDPath = "id"
		return b
	}
	key := strings.Repeat("x", 32)
	valid := newBundle("/search?q={query}&first={hint._1}&second={hint." + key + "}&region={config.region}")
	valid.ConfigFields = []ConfigFieldSpec{{Name: "region", Type: "text", Label: L("Region")}}
	valid.Scrapers[0].RequiredSearchHints = []string{key, "_1"}
	if err := ValidateBundle(valid); err != nil {
		t.Fatalf("ValidateBundle rejected valid search hint placeholders: %v", err)
	}

	for _, tc := range []struct {
		template   string
		wantReject bool
	}{
		{`/search?filter={"title":"{query}"}`, false},
		{`/search?filter={"suffix":"}","year":{year}}`, false},
		{`/search?filter={"outer":{"title":"{query}","qualifier":"{hint.key}"}}`, false},
		{"/search?q={query}&h={hint.key}", false},
		{"/hint.json?q={query}", false},
		{"/hint.json?q={query}&h={hint.key}&source=hint.service", false},
		{"/search?v={{query}}", false},
		{"/search?v={query", false},
		{"/search?v=query}", false},
		{"{{hint.key}}", true},
		{"hint.key}", true},
		{"/search?q={query}+hint.key}", true},
		{"/search?q={query}#hint.key}", true},
		{"{hint.key", true},
		{"{hint.}", true},
		{"/search?v={{hint._1}", true},
		{"/search?v={hint._1}}", true},
		{`/search?filter={"title":"{query}"}&v={{hint.key}}`, true},
		{"/search?v={hint.key}+hint.other}", true},
		{"/search?v=hi{hint.key}nt.other}", false},
		{"/search?v={hint.key}hint.other}", false},
		{"/search?v={hint.Upper}", true},
		{"/search?v={Hint.key}", true},
		{"/search?v={hint.bad-key}", true},
		{"/search?v={hint.x.y}", true},
		{"/search?v={hint.{x}}", true},
		{"/search?v={hint." + key + "x}", true},
	} {
		t.Run(tc.template, func(t *testing.T) {
			b := newBundle(tc.template)
			if tc.wantReject {
				wantBundleError(t, b, "malformed hint placeholder")
			} else if err := ValidateBundle(b); err != nil {
				t.Fatalf("ValidateBundle rejected search template: %v", err)
			}
		})
	}

	t.Run("GraphQL", func(t *testing.T) {
		graphql := newBundle(`query{titles(filter:"{query}"){ id }}`)
		graphql.Scrapers[0].Kind = "http-graphql"
		if err := ValidateBundle(graphql); err != nil {
			t.Fatalf("ValidateBundle rejected GraphQL with ordinary braces: %v", err)
		}
		graphql.Scrapers[0].SearchTemplate = `query{titles(filter:"?v={hint._1}"){ id }}`
		wantBundleError(t, graphql, "hint placeholders require a URL query")
	})

	for _, template := range []string{
		"/search/{hint._1}?q={query}", "/search?q={query}#{hint._1}", "/search#?v={hint._1}",
	} {
		t.Run(template, func(t *testing.T) {
			wantBundleError(t, newBundle(template), "hint placeholders require a URL query")
		})
	}

	for _, tc := range []struct {
		name string
		keys []string
		want string
	}{
		{"unreferenced", []string{"other"}, "is not referenced"},
		{"invalid", []string{"Bad"}, "is not referenced"},
		{"duplicate", []string{"_1", "_1"}, "duplicate required search hint"},
		{"too many", make([]string, 17), "at most 16 keys"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newBundle("/search?q={query}&v={hint._1}")
			b.Scrapers[0].RequiredSearchHints = tc.keys
			wantBundleError(t, b, tc.want)
		})
	}

	noSearch := scraperBundle()
	noSearch.Scrapers[0].RequiredSearchHints = []string{"_1"}
	wantBundleError(t, noSearch, "is not referenced")
	local := validBundle()
	local.Scrapers = []ScraperSpec{{ID: "local", Kind: "exif", RequiredSearchHints: []string{"_1"}}}
	wantBundleError(t, local, "required search hints need a search template")

	lookup := scraperBundle()
	lookup.Scrapers[0].LookupTemplate = "/hint.json?id={id}"
	if err := ValidateBundle(lookup); err != nil {
		t.Fatalf("ValidateBundle rejected a literal hint in a lookup URL: %v", err)
	}
	lookup.Scrapers[0].LookupTemplate = "/lookup/{id}?v={hint._1}"
	wantBundleError(t, lookup, "hint placeholder outside SearchTemplate")
}

func TestValidateBundleEntityMapLookupPlaceholders(t *testing.T) {
	b := scraperBundle()
	b.Scrapers[0].EntityMaps = []EntityMap{{
		Kind: "genre", Relation: "genres", Path: "genres",
		LookupTemplate: `/hint.json/{id}?filter={"title":"{id}"}`, LookupIDPath: "id", MaxLookups: 3,
	}}
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("ValidateBundle rejected a valid entity map lookup: %v", err)
	}
	entityMap := &b.Scrapers[0].EntityMaps[0]
	entityMap.LookupTemplate = "/genre/{id}?v={hint.key}"
	wantBundleError(t, b, "hint placeholder outside SearchTemplate")
	entityMap.LookupTemplate = "/genre/{{id}}"
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("ValidateBundle rejected literal braces in entity map lookup: %v", err)
	}
}

func TestValidateBundleEmbeddedTagHints(t *testing.T) {
	atLimit := make(map[string]string)
	for i := range 16 {
		atLimit["TAG:"+strconv.Itoa(i)] = "hint_" + strconv.Itoa(i)
	}
	b := validBundle()
	b.EmbeddedTagHints = atLimit
	if err := ValidateBundle(b); err != nil {
		t.Fatalf("ValidateBundle rejected valid embedded tag hints: %v", err)
	}
	atLimit["extra"] = "extra"

	for _, tc := range []struct {
		name     string
		mappings map[string]string
		want     string
	}{
		{"too many", atLimit, "at most 16 mappings"},
		{"blank tag", map[string]string{" ": "key"}, "tag name must not be blank"},
		{"invalid key", map[string]string{"TAG": "Bad"}, "must match"},
		{"duplicate destination", map[string]string{"TAG": "key", "ALT": "key"}, "more than one tag to hint"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := validBundle()
			b.EmbeddedTagHints = tc.mappings
			wantBundleError(t, b, tc.want)
		})
	}
}

// TestKindPluralDisplayName covers EntityKind.PluralDisplayName: a valid
// plural, a plural without a singular, and malformed locale maps.
func TestKindPluralDisplayName(t *testing.T) {
	withKind := func(kind EntityKind) Bundle {
		b := validBundle()
		kind.Name, kind.Archetype = "album", "container"
		b.EntityKinds = []EntityKind{kind}
		return b
	}
	valid := withKind(EntityKind{DisplayName: L("Album"), PluralDisplayName: LocaleString{"en": "Albums", "fr": "Albums"}})
	if err := ValidateBundle(valid); err != nil {
		t.Fatalf("ValidateBundle rejected a valid plural: %v", err)
	}
	if err := ValidateBundle(withKind(EntityKind{DisplayName: L("Album")})); err != nil {
		t.Fatalf("ValidateBundle rejected a kind without a plural: %v", err)
	}
	wantBundleError(t, withKind(EntityKind{PluralDisplayName: L("Albums")}),
		`kind "album" declares a plural display name without a display name`)
	wantBundleError(t, withKind(EntityKind{DisplayName: L("Album"), PluralDisplayName: LocaleString{"fr": "Albums"}}),
		`kind "album" plural display name: locale map must carry an "en" entry`)
	wantBundleError(t, withKind(EntityKind{DisplayName: L("Album"), PluralDisplayName: LocaleString{"en": "Albums", "fr": " "}}),
		`kind "album" plural display name: locale map value for "fr" is blank`)
}

// TestValidateBundleLibraryIcon: an empty or known LibraryDefaults.Icon
// validates; a name outside LibraryIcons() is rejected.
func TestValidateBundleLibraryIcon(t *testing.T) {
	for _, icon := range []string{"", "mic", "note"} {
		b := validBundle()
		b.LibraryDefaults.Icon = icon
		if err := ValidateBundle(b); err != nil {
			t.Fatalf("ValidateBundle rejected Icon=%q: %v", icon, err)
		}
	}
	b := validBundle()
	b.LibraryDefaults.Icon = "microphone"
	wantBundleError(t, b, `library icon "microphone" is not in`)
}

func TestValidateBundleLuceneQueryPlaceholder(t *testing.T) {
	valid := scraperBundle()
	valid.Scrapers[0].SearchTemplate = "/recording?query=({query.lucene}){hint.artist_clause}&fmt=json"
	valid.Scrapers[0].CandidatesPath = "recordings"
	valid.Scrapers[0].CandidateIDPath = "id"
	if err := ValidateBundle(valid); err != nil {
		t.Fatalf("ValidateBundle rejected {query.lucene} in http-json SearchTemplate: %v", err)
	}

	gql := scraperBundle()
	gql.Scrapers[0].Kind = "http-graphql"
	gql.Scrapers[0].SearchTemplate = `query{recordings(q:"{query.lucene}"){id}}`
	gql.Scrapers[0].CandidatesPath = "recordings"
	gql.Scrapers[0].CandidateIDPath = "id"
	if err := ValidateBundle(gql); err != nil {
		t.Fatalf("ValidateBundle rejected {query.lucene} in http-graphql SearchTemplate: %v", err)
	}

	lookup := scraperBundle()
	lookup.Scrapers[0].LookupTemplate = "/item/{id}?q={query.lucene}"
	wantBundleError(t, lookup, "uses {query.lucene} outside SearchTemplate")

	itemLookup := scraperBundle()
	itemLookup.Scrapers[0].ItemLookupTemplate = "/item/{id}/{sequence}/{index}?q={query.lucene}"
	wantBundleError(t, itemLookup, "uses {query.lucene} outside SearchTemplate")

	lookupByID := scraperBundle()
	lookupByID.Scrapers[0].LookupByIDTemplate = map[string]string{"imdb": "/find/{id}?q={query.lucene}"}
	wantBundleError(t, lookupByID, "uses {query.lucene} outside SearchTemplate")

	entityLookup := scraperBundle()
	entityLookup.Scrapers[0].EntityMaps = []EntityMap{{
		Kind: "genre", Relation: "genres", Path: "genres",
		LookupTemplate: "/genre/{id}?q={query.lucene}", LookupIDPath: "id", MaxLookups: 3,
	}}
	wantBundleError(t, entityLookup, "uses {query.lucene} outside SearchTemplate")

	childList := scraperBundle()
	childList.Scrapers[0].SearchTemplate = "/search?q={query}"
	childList.Scrapers[0].CandidatesPath = "results"
	childList.Scrapers[0].CandidateIDPath = "id"
	childList.Scrapers[0].Children = []ChildListing{{
		Level: "season", ListTemplate: "/seasons/{id}?q={query.lucene}", ItemsPath: "seasons", Key: "id", Label: "name",
	}}
	wantBundleError(t, childList, "uses {query.lucene} outside SearchTemplate")
}

// TestValidateBundleScraperDocumentMap: a DocumentMap is rss-only, names
// known kinds and XML element and attribute names, and only a transcript may
// route its text into a declared text MediaField (CORE-2965).
func TestValidateBundleScraperDocumentMap(t *testing.T) {
	rssBundle := func(documents map[string]DocumentMapping) Bundle {
		b := scraperBundle()
		b.Scrapers[0].Kind = "rss"
		b.Scrapers[0].DocumentMap = documents
		b.MediaFields = append(b.MediaFields, FieldSpec{Name: "transcript", Type: "text", Searchable: true})
		return b
	}
	valid := rssBundle(map[string]DocumentMapping{
		DocumentKindChapters:   {Element: "podcast:chapters"},
		DocumentKindTranscript: {Element: "podcast:transcript", URLAttribute: "url", TypeAttribute: "type", TextField: "transcript"},
	})
	if err := ValidateBundle(valid); err != nil {
		t.Fatalf("ValidateBundle rejected a valid document map: %v", err)
	}

	offRSS := rssBundle(map[string]DocumentMapping{DocumentKindChapters: {Element: "podcast:chapters"}})
	offRSS.Scrapers[0].Kind = "http-json"
	wantBundleError(t, offRSS, "only rss scrapers support")
	wantBundleError(t, rssBundle(map[string]DocumentMapping{"artwork": {Element: "x:art"}}), `document map kind "artwork"`)
	wantBundleError(t, rssBundle(map[string]DocumentMapping{DocumentKindChapters: {}}), "must be an XML element name")
	wantBundleError(t, rssBundle(map[string]DocumentMapping{DocumentKindChapters: {Element: "a b"}}), "must be an XML element name")
	wantBundleError(t, rssBundle(map[string]DocumentMapping{DocumentKindChapters: {Element: "x:c", URLAttribute: "u rl"}}), "must be an XML attribute name")
	wantBundleError(t, rssBundle(map[string]DocumentMapping{DocumentKindChapters: {Element: "x:c", TextField: "transcript"}}), "only transcripts support")
	wantBundleError(t, rssBundle(map[string]DocumentMapping{DocumentKindTranscript: {Element: "x:t", TextField: "missing"}}), "must name a declared text MediaField")
}

// TestValidateBundleRejectsAmbiguousDeclarations: a name or slot declared twice
// (or a field or relation with no name) leaves the schema ambiguous, since the
// store and EntityFieldTypes key on the bare name and the last declaration
// silently wins. Each case used to validate.
func TestValidateBundleRejectsAmbiguousDeclarations(t *testing.T) {
	kind := func(mutate func(*EntityKind)) Bundle {
		b := validBundle()
		k := EntityKind{Name: "album", Archetype: "container"}
		mutate(&k)
		b.EntityKinds = []EntityKind{k}
		return b
	}
	cases := map[string]Bundle{
		"duplicate kind field": kind(func(k *EntityKind) {
			k.Fields = []FieldSpec{{Name: "label", Type: "text"}, {Name: "label", Type: "number"}}
		}),
		"blank kind field name": kind(func(k *EntityKind) {
			k.Fields = []FieldSpec{{Name: " ", Type: "text"}}
		}),
		"duplicate relation": kind(func(k *EntityKind) {
			k.Relations = []RelationSpec{{Name: "by", ToKind: MediaKindName}, {Name: "by", ToKind: MediaKindName, Attributes: []string{"role"}}}
		}),
		"blank relation name": kind(func(k *EntityKind) {
			k.Relations = []RelationSpec{{Name: "", ToKind: MediaKindName}}
		}),
		"duplicate kind artwork slot": kind(func(k *EntityKind) {
			k.ArtworkSlots = []string{"poster", "poster"}
		}),
		"duplicate action input field": func() Bundle {
			b := validBundle()
			field := ConfigFieldSpec{Name: "url", Type: "text", Label: L("URL")}
			b.Actions = []ActionSpec{{ID: "sync", Label: L("Sync"), InputFields: []ConfigFieldSpec{field, field}}}
			return b
		}(),
	}
	for name, bundle := range cases {
		t.Run(name, func(t *testing.T) {
			if err := ValidateBundle(bundle); err == nil {
				t.Fatal("ValidateBundle accepted an ambiguous declaration")
			}
		})
	}
	// The same declarations without the repeats stay valid.
	ok := kind(func(k *EntityKind) {
		k.Fields = []FieldSpec{{Name: "label", Type: "text"}, {Name: "year", Type: "number"}}
		k.Relations = []RelationSpec{{Name: "by", ToKind: MediaKindName}, {Name: "on", ToKind: MediaKindName}}
		k.ArtworkSlots = []string{"poster", "backdrop"}
	})
	if err := ValidateBundle(ok); err != nil {
		t.Fatalf("distinct declarations refused: %v", err)
	}
}

func TestValidateBundleDynamicAddonHardening(t *testing.T) {
	t.Run("config field typed defaults and options", func(t *testing.T) {
		valid := validBundle()
		valid.ConfigFields = []ConfigFieldSpec{
			{Name: "enabled", Type: "flag", Label: L("Enabled"), Default: "1"},
			{Name: "limit", Type: "number", Label: L("Limit"), Default: "25", Options: []ConfigOption{{Value: "25", Label: L("25")}, {Value: "50", Label: L("50")}}},
			{Name: "since", Type: "date", Label: L("Since"), Default: "2026-01-02"},
			{Name: "mirror", Type: "url", Label: L("Mirror"), Default: "https://example.test/api"},
			{Name: "mode", Type: "text", Label: L("Mode"), Default: "auto", Options: []ConfigOption{{Value: "auto", Label: L("Auto")}}},
		}
		if err := ValidateBundle(valid); err != nil {
			t.Fatalf("ValidateBundle rejected valid config fields: %v", err)
		}

		cases := map[string]ConfigFieldSpec{
			"bad flag option":       {Name: "f", Type: "flag", Label: L("F"), Options: []ConfigOption{{Value: "maybe", Label: L("Maybe")}}},
			"bad flag default":      {Name: "f", Type: "flag", Label: L("F"), Default: "yes"},
			"bad number default":    {Name: "n", Type: "number", Label: L("N"), Default: "abc"},
			"inf number option":     {Name: "n", Type: "number", Label: L("N"), Options: []ConfigOption{{Value: "Inf", Label: L("Inf")}}},
			"nan number default":    {Name: "n", Type: "number", Label: L("N"), Default: "NaN"},
			"bad date default":      {Name: "d", Type: "date", Label: L("D"), Default: "not-a-date"},
			"bad url default":       {Name: "u", Type: "url", Label: L("U"), Default: "ftp://example.test"},
			"default not in option": {Name: "m", Type: "text", Label: L("M"), Default: "manual", Options: []ConfigOption{{Value: "auto", Label: L("Auto")}}},
		}
		for name, field := range cases {
			t.Run(name, func(t *testing.T) {
				b := validBundle()
				b.ConfigFields = []ConfigFieldSpec{field}
				if err := ValidateBundle(b); err == nil {
					t.Fatalf("ValidateBundle accepted invalid config field %s", name)
				}
			})
		}
	})

	t.Run("sensitive and searchable conflict", func(t *testing.T) {
		media := validBundle()
		media.MediaFields = []FieldSpec{{Name: "notes", Type: "text", Label: L("Notes"), Sensitive: true, Searchable: true}}
		wantBundleError(t, media, "cannot be both sensitive and searchable")

		kind := validBundle()
		kind.EntityKinds = []EntityKind{{
			Name:        "person",
			Archetype:   "person",
			DisplayName: L("Person"),
			Fields:      []FieldSpec{{Name: "email", Type: "text", Label: L("Email"), Sensitive: true, Searchable: true}},
		}}
		wantBundleError(t, kind, "cannot be both sensitive and searchable")
	})

	t.Run("candidate signal rejected from lockable and implied", func(t *testing.T) {
		lockable := validBundle()
		lockable.LockableMediaFields = []string{"popularity"}
		wantBundleError(t, lockable, "is a candidate signal, not a lockable metadata field")

		implied := validBundle()
		implied.Scrapers = []ScraperSpec{{
			ID:                 "ex",
			Kind:               "http-json",
			Endpoint:           "https://example.test",
			LookupTemplate:     "/item/{id}",
			ImpliedMediaFields: map[string]string{"sequence": "1"},
		}}
		wantBundleError(t, implied, "implies candidate signal")
	})

	t.Run("action icon and undeclared permissions", func(t *testing.T) {
		badIcon := validBundle()
		badIcon.Actions = []ActionSpec{{ID: "sync", Label: L("Sync"), Icon: "Bad Icon"}}
		wantBundleError(t, badIcon, "must be a lowercase slug")

		undeclared := validBundle()
		undeclared.Actions = []ActionSpec{{ID: "sync", Label: L("Sync"), RequiredPermissions: []string{"status-write"}}}
		wantBundleError(t, undeclared, `requires undeclared permission "status-write"`)
	})

	t.Run("duplicate playback affordances", func(t *testing.T) {
		b := validBundle()
		b.Layouts[0].Sections = []SectionSpec{{
			ID:                  "controls",
			Kind:                "playback-affordances",
			Title:               L("Controls"),
			Source:              SourceSpec{Kind: "recently-added"},
			PlaybackAffordances: []string{"resume", "resume"},
		}}
		wantBundleError(t, b, `duplicate playback affordance "resume"`)
	})

	t.Run("scraper auth ref and optional auth", func(t *testing.T) {
		badRef := validBundle()
		badRef.Scrapers = []ScraperSpec{{
			ID:             "s",
			Kind:           "http-json",
			Endpoint:       "https://example.test",
			LookupTemplate: "/item/{id}",
			AuthRef:        "../secret",
		}}
		wantBundleError(t, badRef, "must be a plain credential name")

		optNoRef := validBundle()
		optNoRef.Scrapers = []ScraperSpec{{
			ID:             "s",
			Kind:           "http-json",
			Endpoint:       "https://example.test",
			LookupTemplate: "/item/{id}",
			OptionalAuth:   true,
		}}
		wantBundleError(t, optNoRef, "declares OptionalAuth without an AuthRef")
	})

	t.Run("local file scraper extra fields", func(t *testing.T) {
		for name, mutate := range map[string]func(*ScraperSpec){
			"signature": func(s *ScraperSpec) {
				s.Signature = &SignatureSpec{Archetype: "podcast-index-sha1", HeaderName: "Auth"}
			},
			"archive backfill":  func(s *ScraperSpec) { s.ArchiveBackfill = true },
			"max pages":         func(s *ScraperSpec) { s.MaxPages = 2 },
			"transforms":        func(s *ScraperSpec) { s.Transforms = map[string]string{"title": "strip-html"} },
			"artwork base":      func(s *ScraperSpec) { s.ArtworkBaseURL = "https://example.test" },
			"optional auth":     func(s *ScraperSpec) { s.OptionalAuth = true },
			"lookup by id tmpl": func(s *ScraperSpec) { s.LookupByIDTemplate = map[string]string{"imdb": "/{id}"} },
		} {
			t.Run(name, func(t *testing.T) {
				b := validBundle()
				s := ScraperSpec{ID: "exif", Kind: "exif"}
				mutate(&s)
				b.Scrapers = []ScraperSpec{s}
				wantBundleError(t, b, `must not declare network transport`)
			})
		}
	})

	t.Run("importer duplicate categories and credential ref", func(t *testing.T) {
		dupCat := validBundle()
		dupCat.Importers = []ImporterSpec{{
			ID:          "imp",
			DisplayName: L("Imp"),
			Categories:  []string{"watch-state", "watch-state"},
			Input:       "export-file",
			Conflict:    "additive",
		}}
		wantBundleError(t, dupCat, "declares duplicate data category")

		badCred := validBundle()
		badCred.Importers = []ImporterSpec{{
			ID:            "imp",
			DisplayName:   L("Imp"),
			Categories:    []string{"watch-state"},
			Input:         "credentials",
			Conflict:      "additive",
			CredentialRef: ".hidden-secret",
		}}
		wantBundleError(t, badCred, "must be a plain credential name")
	})
}
