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
