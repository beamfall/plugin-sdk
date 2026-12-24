package sdktest_test

import (
	"testing"

	sdk "github.com/beamfall/plugin-sdk"
	"github.com/beamfall/plugin-sdk/filetemplate"
	"github.com/beamfall/plugin-sdk/sdktest"
)

func TestRunFileManagementConformance(t *testing.T) {
	b := conformantBundle()
	b.FileManagement = &sdk.FileManagementSpec{
		StorageBacked:  true,
		FolderUnitMode: "dedicated-media-dir",
		Presets: []sdk.NamingPresetSpec{
			{
				ID:          "standard",
				DisplayName: sdk.LocaleString{"en": "Standard"},
				Template:    "[{year}/]{title}[ - P{partOrdinal|pad:2}].{ext}",
				Default:     true,
			},
		},
	}

	sdktest.RunFileManagementConformance(t, b, []sdktest.FileManagementFixture{
		{
			Name:     "full context",
			PresetID: "standard",
			Context: filetemplate.Context{
				Title:       "Sample: Work",
				Year:        "2024",
				PartOrdinal: "2",
				Ext:         "mkv",
			},
			WantPath: "2024/Sample - Work - P02.mkv",
		},
		{
			Name:     "optional blocks collapse",
			PresetID: "standard",
			Context: filetemplate.Context{
				Title: "Solo",
				Ext:   "mkv",
			},
			WantPath: "Solo.mkv",
		},
		{
			Name:     "missing required title",
			PresetID: "standard",
			Context: filetemplate.Context{
				Ext: "mkv",
			},
			WantPath:            ".mkv",
			WantMissingRequired: true,
		},
	})
}

func TestRunFileManagementConformanceSelects(t *testing.T) {
	b := conformantBundle()
	b.MediaFields = append(b.MediaFields, sdk.FieldSpec{Name: "kind", Type: "text"})
	b.FileManagement = &sdk.FileManagementSpec{
		Presets: []sdk.NamingPresetSpec{
			{
				ID:           "standard",
				DisplayName:  sdk.LocaleString{"en": "Standard"},
				Template:     "{title}.{ext}",
				AppliesWhen:  map[string]string{"kind": "single"},
				Alternatives: []string{"yearly"},
				Default:      true,
			},
			{
				ID:          "yearly",
				DisplayName: sdk.LocaleString{"en": "Yearly"},
				Template:    "{year}/{title}.{ext}",
				AppliesWhen: map[string]string{"kind": "part"},
			},
		},
	}
	ctx := func(kind, year string) filetemplate.Context {
		return filetemplate.Context{Title: "T", Year: year, Ext: "mkv", MediaFields: map[string]string{"kind": kind}}
	}
	sdktest.RunFileManagementConformance(t, b, []sdktest.FileManagementFixture{
		{Name: "alternative", PresetID: "standard", Context: ctx("part", "2024"), WantPath: "2024/T.mkv"},
		{Name: "itself", PresetID: "standard", Context: ctx("single", "2024"), WantPath: "T.mkv"},
		{Name: "no name", PresetID: "standard", Context: ctx("part", ""), WantMissingRequired: true},
	})
}
