package sdk

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func calendarBundleBase() Bundle {
	return Bundle{
		ID:           "caltest",
		Version:      "0.1.0",
		SDKFloor:     Version,
		SDKCeiling:   Version,
		DisplayName:  L("Calendar Test"),
		MediaLabel:   L("Item"),
		MediaClasses: []string{"video"},
		Layouts:      []LayoutSpec{{ID: "browse", Role: "browse"}},
	}
}

func TestCalendarVocabularies(t *testing.T) {
	slots := CalendarArtworkSlots()
	for _, want := range []string{"poster", "square", "thumb"} {
		if !slices.Contains(slots, want) {
			t.Fatalf("CalendarArtworkSlots() = %v, missing %q", slots, want)
		}
	}
	styles := CalendarCardStyles()
	for _, want := range []string{"episode", "release", "event"} {
		if !slices.Contains(styles, want) {
			t.Fatalf("CalendarCardStyles() = %v, missing %q", styles, want)
		}
	}
}

func TestValidateBundleCalendarSpec(t *testing.T) {
	valid := &CalendarSpec{
		Enabled:          true,
		DateFields:       []string{"air-date", "release-date"},
		EntityDateFields: []string{"air-date", "first-air-date"},
		DefaultSelected:  true,
		GroupByContainer: true,
		ArtworkSlot:      "poster",
		CardStyle:        "episode",
		Label:            LocaleString{"en": "Airings & Releases", "fr": "Diffusions et sorties"},
		Projection: &CalendarProjectionSpec{
			StatusField:    "status",
			ActiveStatuses: []string{"Returning Series", "In Production"},
			DateField:      "air-date",
			LookbackDays:   28,
			MaxFuture:      4,
			ExpectedLabel:  LocaleString{"en": "Expected", "fr": "Prévu"},
		},
	}

	cases := []struct {
		name    string
		cal     *CalendarSpec
		wantErr string
	}{
		{name: "nil calendar", cal: nil},
		{name: "full valid", cal: valid},
		{name: "disabled empty date fields", cal: &CalendarSpec{Enabled: false}},
		{name: "minimal enabled square release", cal: &CalendarSpec{
			Enabled:     true,
			DateFields:  []string{"release-date"},
			ArtworkSlot: "square",
			CardStyle:   "release",
		}},
		{name: "enabled thumb event", cal: &CalendarSpec{
			Enabled:     true,
			DateFields:  []string{"date"},
			ArtworkSlot: "thumb",
			CardStyle:   "event",
		}},
		{name: "enabled missing dateFields", cal: &CalendarSpec{Enabled: true}, wantErr: "at least one date field"},
		{name: "bad artworkSlot", cal: &CalendarSpec{Enabled: true, DateFields: []string{"date"}, ArtworkSlot: "banner"}, wantErr: "artworkSlot"},
		{name: "bad cardStyle", cal: &CalendarSpec{Enabled: true, DateFields: []string{"date"}, CardStyle: "grid"}, wantErr: "cardStyle"},
		{name: "invalid dateField slug", cal: &CalendarSpec{Enabled: true, DateFields: []string{"Air Date"}}, wantErr: "lowercase slug"},
		{name: "duplicate dateField", cal: &CalendarSpec{Enabled: true, DateFields: []string{"date", "date"}}, wantErr: "duplicate field"},
		{name: "invalid entityDateField slug", cal: &CalendarSpec{Enabled: true, DateFields: []string{"date"}, EntityDateFields: []string{""}}, wantErr: "lowercase slug"},
		{name: "duplicate entityDateField", cal: &CalendarSpec{Enabled: true, DateFields: []string{"date"}, EntityDateFields: []string{"air-date", "air-date"}}, wantErr: "duplicate field"},
		{name: "bad label locale", cal: &CalendarSpec{Enabled: true, DateFields: []string{"date"}, Label: LocaleString{"fr": "Calendrier"}}, wantErr: "calendar label"},
		{name: "projection missing statusField", cal: &CalendarSpec{
			Enabled:    true,
			DateFields: []string{"air-date"},
			Projection: &CalendarProjectionSpec{ActiveStatuses: []string{"Active"}, DateField: "air-date"},
		}, wantErr: "statusField"},
		{name: "projection empty activeStatuses", cal: &CalendarSpec{
			Enabled:    true,
			DateFields: []string{"air-date"},
			Projection: &CalendarProjectionSpec{StatusField: "status", DateField: "air-date"},
		}, wantErr: "active status"},
		{name: "projection blank activeStatus", cal: &CalendarSpec{
			Enabled:    true,
			DateFields: []string{"air-date"},
			Projection: &CalendarProjectionSpec{StatusField: "status", ActiveStatuses: []string{"  "}, DateField: "air-date"},
		}, wantErr: "non-blank"},
		{name: "projection duplicate activeStatus", cal: &CalendarSpec{
			Enabled:    true,
			DateFields: []string{"air-date"},
			Projection: &CalendarProjectionSpec{StatusField: "status", ActiveStatuses: []string{"Returning", "Returning"}, DateField: "air-date"},
		}, wantErr: "duplicate active status"},
		{name: "projection missing dateField", cal: &CalendarSpec{
			Enabled:    true,
			DateFields: []string{"air-date"},
			Projection: &CalendarProjectionSpec{StatusField: "status", ActiveStatuses: []string{"Returning"}},
		}, wantErr: "dateField"},
		{name: "projection negative lookbackDays", cal: &CalendarSpec{
			Enabled:    true,
			DateFields: []string{"air-date"},
			Projection: &CalendarProjectionSpec{StatusField: "status", ActiveStatuses: []string{"Returning"}, DateField: "air-date", LookbackDays: -1},
		}, wantErr: "lookbackDays"},
		{name: "projection negative maxFuture", cal: &CalendarSpec{
			Enabled:    true,
			DateFields: []string{"air-date"},
			Projection: &CalendarProjectionSpec{StatusField: "status", ActiveStatuses: []string{"Returning"}, DateField: "air-date", MaxFuture: -1},
		}, wantErr: "maxFuture"},
		{name: "projection bad expectedLabel", cal: &CalendarSpec{
			Enabled:    true,
			DateFields: []string{"air-date"},
			Projection: &CalendarProjectionSpec{StatusField: "status", ActiveStatuses: []string{"Returning"}, DateField: "air-date", ExpectedLabel: LocaleString{"fr": "Prévu"}},
		}, wantErr: "expectedLabel"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := calendarBundleBase()
			b.Calendar = tc.cal
			err := ValidateBundle(b)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidateBundle unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("ValidateBundle error = %v, want substring %q", err, tc.wantErr)
			}
		})
	}
}

func TestCalendarSpecJSON(t *testing.T) {
	b := calendarBundleBase()
	raw, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"calendar"`) {
		t.Fatalf("bundle with nil Calendar serialized calendar field: %s", raw)
	}

	b.Calendar = &CalendarSpec{
		Enabled:          true,
		DateFields:       []string{"release-date"},
		EntityDateFields: []string{"release-date"},
		GroupByContainer: true,
		ArtworkSlot:      "square",
		CardStyle:        "release",
		Label:            L("Releases"),
	}
	raw, err = json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	var back Bundle
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if back.Calendar == nil || !back.Calendar.Enabled || back.Calendar.ArtworkSlot != "square" || back.Calendar.CardStyle != "release" || !back.Calendar.GroupByContainer {
		t.Fatalf("round trip Calendar = %+v", back.Calendar)
	}
	if !slices.Equal(back.Calendar.DateFields, []string{"release-date"}) || back.Calendar.Label.Resolve("") != "Releases" {
		t.Fatalf("round trip Calendar fields = %+v", back.Calendar)
	}
}
