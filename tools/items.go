package tools

func NewToolsItemList() ToolCatalog {
	return ToolCatalog{
		Items: []Item{
			{
				ID: "blank_fire_decoy",
				Categories: []Category{
					{ID: "throwable"},
					{ID: "noise"},
				},
			},
			{
				ID: "decoy",
				Categories: []Category{
					{ID: "throwable"},
					{ID: "noise"},
				},
			},
			{
				ID: "decoy_fuse",
				Categories: []Category{
					{ID: "throwable"},
					{ID: "noise"},
				},
			},
			{
				ID: "first_aid_kit",
				Categories: []Category{
					{ID: "healing"},
				},
			},
			{
				ID: "flare_pistol",
				Categories: []Category{
					{ID: "fire"},
					{ID: "light"},
					{ID: "vision"},
				},
			},
			{
				ID: "fusee",
				Categories: []Category{
					{ID: "throwable"},
					{ID: "fire"},
					{ID: "light"},
					{ID: "vision"},
				},
			},
			{
				ID: "duster",
				Categories: []Category{
					{ID: "melee"},
				},
			},
			{
				ID: "heavy_knife",
				Categories: []Category{
					{ID: "rending"},
					{ID: "melee"},
				},
			},
			{
				ID: "knife",
				Categories: []Category{
					{ID: "rending"},
					{ID: "melee"},
				},
			},
			{
				ID: "knuckle_knife",
				Categories: []Category{
					{ID: "melee"},
				},
			},
			{
				ID: "throwing_axe",
				Categories: []Category{
					{ID: "throwable"},
					{ID: "rending"},
				},
			},
			{
				ID: "throwing_knife",
				Categories: []Category{
					{ID: "throwable"},
					{ID: "rending"},
				},
			},
			{
				ID: "throwing_spear",
				Categories: []Category{
					{ID: "throwable"},
					{ID: "rending"},
				},
			},
			{
				ID: "derringer_pennyshot",
				Categories: []Category{
					{ID: "penny_shot_ammo"},
				},
			},
			{
				ID: "quad_derringer",
				Categories: []Category{
					{ID: "derringer_ammo"},
				},
			},
			{
				ID: "long_derringer",
				Categories: []Category{
					{ID: "long_ammo"},
				},
			},
			{
				ID: "alert_trip_mine",
				Categories: []Category{
					{ID: "placeable"},
					{ID: "noise"},
					{ID: "fire"},
					{ID: "light"},
				},
			},
			{
				ID: "concertina_trip_mine",
				Categories: []Category{
					{ID: "placeable"},
					{ID: "rending"},
				},
			},
			{
				ID: "poison_trip_mine",
				Categories: []Category{
					{ID: "placeable"},
					{ID: "poison"},
				},
			},
			{
				ID: "bear_trap",
				Categories: []Category{
					{ID: "placeable"},
					{ID: "rending"},
				},
			},
			{
				ID: "choke_bomb",
				Categories: []Category{
					{ID: "throwable"},
				},
			},
			{
				ID: "spyglass",
				Categories: []Category{
					{ID: "unknown"},
				},
			},
		},
	}
}
