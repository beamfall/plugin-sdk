package sdk

import (
	"fmt"
	"slices"
	"strings"
)

var calendarArtworkSlots = []string{"poster", "square", "thumb"}

// CalendarArtworkSlots returns the closed vocabulary for CalendarSpec.ArtworkSlot:
// "poster" (2:3), "square" (1:1), and "thumb" (16:9). Empty means host default.
func CalendarArtworkSlots() []string { return copySlice(calendarArtworkSlots) }

var calendarCardStyles = []string{"episode", "release", "event"}

// CalendarCardStyles returns the closed vocabulary for CalendarSpec.CardStyle:
// "episode", "release", and "event". Empty means host default.
func CalendarCardStyles() []string { return copySlice(calendarCardStyles) }

// CalendarSpec declares whether Libraries bound to this plugin appear on the
// Calendar and how Core queries, projects, and renders their dated items.
type CalendarSpec struct {
	Enabled          bool                    `json:"enabled"`
	DateFields       []string                `json:"dateFields,omitempty"`
	EntityDateFields []string                `json:"entityDateFields,omitempty"`
	DefaultSelected  bool                    `json:"defaultSelected,omitempty"`
	GroupByContainer bool                    `json:"groupByContainer,omitempty"`
	ArtworkSlot      string                  `json:"artworkSlot,omitempty"`
	CardStyle        string                  `json:"cardStyle,omitempty"`
	Label            LocaleString            `json:"label,omitempty"`
	Projection       *CalendarProjectionSpec `json:"projection,omitempty"`
}

// CalendarProjectionSpec declares how Core projects recurring future entries
// from existing dated Media items and active container status fields.
type CalendarProjectionSpec struct {
	StatusField    string       `json:"statusField"`
	ActiveStatuses []string     `json:"activeStatuses"`
	DateField      string       `json:"dateField"`
	LookbackDays   int          `json:"lookbackDays,omitempty"`
	MaxFuture      int          `json:"maxFuture,omitempty"`
	ExpectedLabel  LocaleString `json:"expectedLabel,omitempty"`
}

func validateCalendarSpec(pluginID ID, cal *CalendarSpec) error {
	if cal == nil {
		return nil
	}
	if cal.ArtworkSlot != "" && !slices.Contains(CalendarArtworkSlots(), cal.ArtworkSlot) {
		return fmt.Errorf("plugin %s: calendar artworkSlot %q is not in {%s}", pluginID, cal.ArtworkSlot, strings.Join(CalendarArtworkSlots(), ", "))
	}
	if cal.CardStyle != "" && !slices.Contains(CalendarCardStyles(), cal.CardStyle) {
		return fmt.Errorf("plugin %s: calendar cardStyle %q is not in {%s}", pluginID, cal.CardStyle, strings.Join(CalendarCardStyles(), ", "))
	}
	if err := validateLocaleString(cal.Label); err != nil {
		return fmt.Errorf("plugin %s: calendar label: %w", pluginID, err)
	}
	if cal.Enabled && len(cal.DateFields) == 0 {
		return fmt.Errorf("plugin %s: enabled calendar requires at least one date field", pluginID)
	}
	if err := validateCalendarFieldSlugs(pluginID, "dateFields", cal.DateFields); err != nil {
		return err
	}
	if err := validateCalendarFieldSlugs(pluginID, "entityDateFields", cal.EntityDateFields); err != nil {
		return err
	}
	if cal.Projection != nil {
		if err := validateCalendarProjectionSpec(pluginID, cal.Projection); err != nil {
			return err
		}
	}
	return nil
}

func validateCalendarFieldSlugs(pluginID ID, label string, fields []string) error {
	seen := make(map[string]bool, len(fields))
	for _, field := range fields {
		if !bundleSlugPattern.MatchString(field) {
			return fmt.Errorf("plugin %s: calendar %s entry %q must be a lowercase slug", pluginID, label, field)
		}
		if seen[field] {
			return fmt.Errorf("plugin %s: calendar %s declares duplicate field %q", pluginID, label, field)
		}
		seen[field] = true
	}
	return nil
}

func validateCalendarProjectionSpec(pluginID ID, proj *CalendarProjectionSpec) error {
	if !bundleSlugPattern.MatchString(proj.StatusField) {
		return fmt.Errorf("plugin %s: calendar projection statusField %q must be a lowercase slug", pluginID, proj.StatusField)
	}
	if len(proj.ActiveStatuses) == 0 {
		return fmt.Errorf("plugin %s: calendar projection requires at least one active status", pluginID)
	}
	seen := make(map[string]bool, len(proj.ActiveStatuses))
	for _, status := range proj.ActiveStatuses {
		if strings.TrimSpace(status) == "" {
			return fmt.Errorf("plugin %s: calendar projection activeStatuses must be non-blank", pluginID)
		}
		if seen[status] {
			return fmt.Errorf("plugin %s: calendar projection declares duplicate active status %q", pluginID, status)
		}
		seen[status] = true
	}
	if !bundleSlugPattern.MatchString(proj.DateField) {
		return fmt.Errorf("plugin %s: calendar projection dateField %q must be a lowercase slug", pluginID, proj.DateField)
	}
	if proj.LookbackDays < 0 {
		return fmt.Errorf("plugin %s: calendar projection lookbackDays must not be negative", pluginID)
	}
	if proj.MaxFuture < 0 {
		return fmt.Errorf("plugin %s: calendar projection maxFuture must not be negative", pluginID)
	}
	if err := validateLocaleString(proj.ExpectedLabel); err != nil {
		return fmt.Errorf("plugin %s: calendar projection expectedLabel: %w", pluginID, err)
	}
	return nil
}
