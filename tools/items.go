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
				Meta: MetaInfo{
					Type: "decoy",
				},
			},
			{
				ID: "decoy",
				Categories: []Category{
					{ID: "throwable"},
					{ID: "noise"},
				},
				Meta: MetaInfo{
					Type: "decoy",
				},
			},
			{
				ID: "decoy_fuse",
				Categories: []Category{
					{ID: "throwable"},
					{ID: "noise"},
				},
				Meta: MetaInfo{
					Type: "decoy",
				},
			},
			{
				ID: "first_aid_kit",
				Categories: []Category{
					{ID: "healing"},
				},
				Meta: MetaInfo{
					Type: "heal",
				},
			},
			{
				ID: "flare_pistol",
				Categories: []Category{
					{ID: "fire"},
					{ID: "light"},
					{ID: "vision"},
				},
				Meta: MetaInfo{
					Type: "fire",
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
				Meta: MetaInfo{
					Type: "fire",
				},
			},
			{
				ID: "duster",
				Categories: []Category{
					{ID: "melee"},
				},
				Meta: MetaInfo{
					Type: "melee",
				},
			},
			{
				ID: "heavy_knife",
				Categories: []Category{
					{ID: "rending"},
					{ID: "melee"},
				},
				Meta: MetaInfo{
					Type: "melee",
				},
			},
			{
				ID: "knife",
				Categories: []Category{
					{ID: "rending"},
					{ID: "melee"},
				},
				Meta: MetaInfo{
					Type: "melee",
				},
			},
			{
				ID: "knuckle_knife",
				Categories: []Category{
					{ID: "melee"},
				},
				Meta: MetaInfo{
					Type: "melee",
				},
			},
			{
				ID: "throwing_axe",
				Categories: []Category{
					{ID: "throwable"},
					{ID: "rending"},
				},
				Meta: MetaInfo{
					Type: "melee",
				},
			},
			{
				ID: "throwing_knife",
				Categories: []Category{
					{ID: "throwable"},
					{ID: "rending"},
				},
				Meta: MetaInfo{
					Type: "melee",
				},
			},
			{
				ID: "throwing_spear",
				Categories: []Category{
					{ID: "throwable"},
					{ID: "rending"},
				},
				Meta: MetaInfo{
					Type: "melee",
				},
			},
			{
				ID: "derringer_pennyshot",
				Categories: []Category{
					{ID: "penny_shot_ammo"},
				},
				Meta: MetaInfo{
					Type: "gun",
				},
			},
			{
				ID: "quad_derringer",
				Categories: []Category{
					{ID: "derringer_ammo"},
				},
				Meta: MetaInfo{
					Type: "gun",
				},
			},
			{
				ID: "long_derringer",
				Categories: []Category{
					{ID: "long_ammo"},
				},
				Meta: MetaInfo{
					Type: "gun",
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
				Meta: MetaInfo{
					Type: "trap",
				},
			},
			{
				ID: "concertina_trip_mine",
				Categories: []Category{
					{ID: "placeable"},
					{ID: "rending"},
				},
				Meta: MetaInfo{
					Type: "trap",
				},
			},
			{
				ID: "poison_trip_mine",
				Categories: []Category{
					{ID: "placeable"},
					{ID: "poison"},
				},
				Meta: MetaInfo{
					Type: "trap",
				},
			},
			{
				ID: "bear_trap",
				Categories: []Category{
					{ID: "placeable"},
					{ID: "rending"},
				},
				Meta: MetaInfo{
					Type: "trap",
				},
			},
			{
				ID: "choke_bomb",
				Categories: []Category{
					{ID: "throwable"},
				},
				Meta: MetaInfo{
					Type: "choke",
				},
			},
			{
				ID: "spyglass",
				Categories: []Category{
					{ID: "unknown"},
				},
				Meta: MetaInfo{
					Type: "spyglass",
				},
			},
		},
	}
}
