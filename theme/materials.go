package theme

// CoreMaterials returns the 6 featured material-based themes.
func CoreMaterials() []*Theme {
	return []*Theme{
		CobaltTheme(),
		StudioTheme(),
		AtelierTheme(),
		DuskTheme(),
		KilnTheme(),
		TerminalTheme(),
	}
}

// CobaltTheme: cool near-white paper, electric cobalt signal, keycap buttons, technical precision.
func CobaltTheme() *Theme {
	return &Theme{
		ID:          "cobalt",
		Name:        "Cobalt",
		NameKey:     "theme.cobalt",
		Description: "Exact technical register with hairline rules and keycap depth",
		Genre:       GenreModernMinimal,
		Posture:     PostureRestrained,
		Material:    "cool near-white paper, blue-grey ink & hairlines, keycap bottom-edge buttons, one electric cobalt signal",
		Surface:     SurfaceKeycap,
		Keywords:    []string{"api", "sdk", "cli", "dev", "developer", "docs", "documentation", "backend", "database", "webhook", "platform", "technical", "infra", "open source", "dashboard", "analytics"},
		Polarity:    PolarityLight,
		Preview:     [3]string{"#f7f9fc", "#1f5eff", "#182235"},
		Typography: TypographyTokens{
			FontSans:        `"Noto Sans Devanagari", "Nirmala UI", "IBM Plex Sans", "Inter", system-ui, sans-serif`,
			FontDisplay:     `"Noto Sans Devanagari", "Nirmala UI", "Familjen Grotesk", "Inter", system-ui, sans-serif`,
			FontMono:        `"JetBrains Mono", "Cascadia Code", ui-monospace, SFMono-Regular, monospace`,
			LineHeightBase:  "1.6",
			LineHeightHead:  "1.18",
			TrackingDisplay: "-0.028em",
			DisplayWeight:   "650",
		},
		Radius: RadiusTokens{SM: "0.25rem", MD: "0.375rem", LG: "0.5rem", XL: "0.625rem", Full: "9999px"},
		Shadow: ShadowTokens{
			SM: "0 1px 2px rgba(24, 34, 53, 0.06)",
			MD: "0 3px 0 0 #d5dde9, 0 6px 10px -4px rgba(24, 34, 53, 0.12)",
			LG: "0 10px 24px -8px rgba(24, 34, 53, 0.16)",
			XL: "0 20px 40px -12px rgba(24, 34, 53, 0.22)",
		},
		Colors: ColorTokens{
			BgCanvas:      "#f7f9fc",
			BgSurface:     "#ffffff",
			BgElevated:    "#ffffff",
			BgSubtle:      "#eef2f8",
			BgMuted:       "#dfe6f0",
			BgOverlay:     "rgba(17, 24, 39, 0.48)",
			BgInverse:     "#182235",
			FgPrimary:     "#182235",
			FgSecondary:   "#34425a",
			FgMuted:       "#586882",
			FgInverse:     "#f7f9fc",
			FgDisabled:    "#94a3b8",
			BorderSubtle:  "#dce3ee",
			BorderDefault: "#c3cede",
			BorderStrong:  "#90a2bb",
			FocusRing:     "rgba(31, 94, 255, 0.28)",
			Primary: SemanticColor{
				Base: "#1f5eff", Hover: "#164fe0", Active: "#113eb5",
				Fg: "#ffffff", SoftBg: "#edf3ff", SoftFg: "#1549cf", Border: "#bed2ff",
			},
			Secondary: SemanticColor{
				Base: "#34425a", Hover: "#243045", Active: "#182235",
				Fg: "#ffffff", SoftBg: "#eef2f8", SoftFg: "#29354a", Border: "#c3cede",
			},
			Accent: SemanticColor{
				Base: "#0f766e", Hover: "#115e59", Active: "#134e4a",
				Fg: "#ffffff", SoftBg: "#ecfdf5", SoftFg: "#0f5e56", Border: "#a7f3d0",
			},
			Success: SemanticColor{
				Base: "#15803d", Hover: "#166534", Active: "#14532d",
				Fg: "#ffffff", SoftBg: "#f0fdf4", SoftFg: "#166534", Border: "#bbf7d0",
			},
			Warning: SemanticColor{
				Base: "#a16207", Hover: "#854d0e", Active: "#713f12",
				Fg: "#ffffff", SoftBg: "#fefce8", SoftFg: "#854d0e", Border: "#fde68a",
			},
			Danger: SemanticColor{
				Base: "#dc2626", Hover: "#b91c1c", Active: "#991b1b",
				Fg: "#ffffff", SoftBg: "#fef2f2", SoftFg: "#b91c1c", Border: "#fecaca",
			},
			Info: SemanticColor{
				Base: "#1d4ed8", Hover: "#1e40af", Active: "#1e3a8a",
				Fg: "#ffffff", SoftBg: "#eff6ff", SoftFg: "#1e40af", Border: "#bfdbfe",
			},
		},
	}
}

// StudioTheme: cool studio-white proof paper with dot grid, blue-black ink, serif heads, cadmium orange.
func StudioTheme() *Theme {
	return &Theme{
		ID:          "studio",
		Name:        "Studio",
		NameKey:     "theme.studio",
		Description: "Design studio proof sheet with dot-grid paper and cadmium orange",
		Genre:       GenreEditorial,
		Posture:     PostureRestrained,
		Material:    "cool studio-white proof paper with dot grid, blue-black ink, editorial serif heads, cadmium-orange signal",
		Surface:     SurfaceDots,
		Keywords:    []string{"design", "studio", "agency", "portfolio", "branding", "creative", "editorial", "case study", "typography", "art", "curatorial", "magazine", "blog", "showcase"},
		Polarity:    PolarityLight,
		Preview:     [3]string{"#f4f7f8", "#c2410c", "#142033"},
		Typography: TypographyTokens{
			FontSans:        `"Noto Sans Devanagari", "Nirmala UI", "Geist", "Inter", system-ui, sans-serif`,
			FontDisplay:     `"Noto Sans Devanagari", "Nirmala UI", "Hedvig Letters Serif", Georgia, "Times New Roman", serif`,
			FontMono:        `"JetBrains Mono", ui-monospace, SFMono-Regular, monospace`,
			LineHeightBase:  "1.62",
			LineHeightHead:  "1.16",
			TrackingDisplay: "-0.022em",
			DisplayWeight:   "600",
		},
		Radius: RadiusTokens{SM: "0.1875rem", MD: "0.1875rem", LG: "0.25rem", XL: "0.375rem", Full: "9999px"},
		Shadow: ShadowTokens{
			SM: "none",
			MD: "1px 2px 0 rgba(20, 32, 51, 0.06), 0 12px 24px -14px rgba(20, 32, 51, 0.24)",
			LG: "1px 2px 0 rgba(20, 32, 51, 0.08), 0 18px 34px -14px rgba(20, 32, 51, 0.28)",
			XL: "0 24px 48px -16px rgba(20, 32, 51, 0.32)",
		},
		Colors: ColorTokens{
			BgCanvas:      "#f4f7f8",
			BgSurface:     "#fbfcfd",
			BgElevated:    "#ffffff",
			BgSubtle:      "#eaeff2",
			BgMuted:       "#dce3e8",
			BgOverlay:     "rgba(20, 32, 51, 0.5)",
			BgInverse:     "#142033",
			FgPrimary:     "#142033",
			FgSecondary:   "#314056",
			FgMuted:       "#556578",
			FgInverse:     "#f4f7f8",
			FgDisabled:    "#95a3b3",
			BorderSubtle:  "#d6dee4",
			BorderDefault: "#b9c5cf",
			BorderStrong:  "#142033",
			FocusRing:     "rgba(194, 65, 12, 0.28)",
			Primary: SemanticColor{
				Base: "#c2410c", Hover: "#9a3412", Active: "#7c2d12",
				Fg: "#ffffff", SoftBg: "#fff1e8", SoftFg: "#9a3412", Border: "#fdba74",
			},
			Secondary: SemanticColor{
				Base: "#142033", Hover: "#24354f", Active: "#0c1421",
				Fg: "#ffffff", SoftBg: "#eaeff2", SoftFg: "#142033", Border: "#b9c5cf",
			},
			Accent: SemanticColor{
				Base: "#b45309", Hover: "#92400e", Active: "#78350f",
				Fg: "#ffffff", SoftBg: "#fef3c7", SoftFg: "#92400e", Border: "#fcd34d",
			},
			Success: SemanticColor{
				Base: "#166534", Hover: "#14532d", Active: "#0f3f22",
				Fg: "#ffffff", SoftBg: "#ecfdf5", SoftFg: "#14532d", Border: "#a7f3d0",
			},
			Warning: SemanticColor{
				Base: "#a16207", Hover: "#854d0e", Active: "#713f12",
				Fg: "#ffffff", SoftBg: "#fefce8", SoftFg: "#854d0e", Border: "#fde68a",
			},
			Danger: SemanticColor{
				Base: "#b91c1c", Hover: "#991b1b", Active: "#7f1d1d",
				Fg: "#ffffff", SoftBg: "#fef2f2", SoftFg: "#991b1b", Border: "#fecaca",
			},
			Info: SemanticColor{
				Base: "#0369a1", Hover: "#075985", Active: "#0c4a6e",
				Fg: "#ffffff", SoftBg: "#f0f9ff", SoftFg: "#075985", Border: "#bae6fd",
			},
		},
	}
}

// AtelierTheme: warm ivory linen paper, espresso ink, quiet editorial luxury, terracotta signal.
func AtelierTheme() *Theme {
	return &Theme{
		ID:          "atelier",
		Name:        "Atelier",
		NameKey:     "theme.atelier",
		Description: "Warm ivory editorial paper with espresso ink and terracotta",
		Genre:       GenreEditorial,
		Posture:     PostureRestrained,
		Material:    "warm ivory linen paper, espresso ink, flat hairline rules, refined serif display, terracotta signal",
		Surface:     SurfaceNone,
		Keywords:    []string{"atelier", "architecture", "interior", "luxury", "craft", "bakery", "cafe", "restaurant", "journal", "book", "publication", "letter", "heritage", "marathi", "hindi", "culture"},
		Polarity:    PolarityLight,
		Preview:     [3]string{"#faf7f2", "#9a3f28", "#2d241e"},
		Typography: TypographyTokens{
			FontSans:        `"Noto Sans Devanagari", "Nirmala UI", "Inter", system-ui, sans-serif`,
			FontDisplay:     `"Noto Sans Devanagari", "Nirmala UI", Georgia, "Palatino Linotype", serif`,
			FontMono:        `"JetBrains Mono", ui-monospace, SFMono-Regular, monospace`,
			LineHeightBase:  "1.68",
			LineHeightHead:  "1.22",
			TrackingDisplay: "-0.02em",
			DisplayWeight:   "600",
		},
		Radius: RadiusTokens{SM: "0.1875rem", MD: "0.25rem", LG: "0.375rem", XL: "0.5rem", Full: "9999px"},
		Shadow: ShadowTokens{
			SM: "none",
			MD: "0 2px 6px rgba(45, 36, 30, 0.06)",
			LG: "0 10px 26px -10px rgba(45, 36, 30, 0.14)",
			XL: "0 22px 44px -16px rgba(45, 36, 30, 0.2)",
		},
		Colors: ColorTokens{
			BgCanvas:      "#faf7f2",
			BgSurface:     "#fffdf9",
			BgElevated:    "#ffffff",
			BgSubtle:      "#f2ece3",
			BgMuted:       "#e6ddd0",
			BgOverlay:     "rgba(45, 36, 30, 0.48)",
			BgInverse:     "#2d241e",
			FgPrimary:     "#2d241e",
			FgSecondary:   "#4f4238",
			FgMuted:       "#6f6054",
			FgInverse:     "#faf7f2",
			FgDisabled:    "#a79b90",
			BorderSubtle:  "#e5dcd0",
			BorderDefault: "#cfc3b3",
			BorderStrong:  "#8c7a67",
			FocusRing:     "rgba(154, 63, 40, 0.26)",
			Primary: SemanticColor{
				Base: "#9a3f28", Hover: "#7e311e", Active: "#642516",
				Fg: "#faf7f2", SoftBg: "#f9ece8", SoftFg: "#7e311e", Border: "#e8bfb4",
			},
			Secondary: SemanticColor{
				Base: "#57493e", Hover: "#3e332b", Active: "#2d241e",
				Fg: "#faf7f2", SoftBg: "#f2ece3", SoftFg: "#3e332b", Border: "#cfc3b3",
			},
			Accent: SemanticColor{
				Base: "#6b705c", Hover: "#545848", Active: "#3e4235",
				Fg: "#faf7f2", SoftBg: "#eff1eb", SoftFg: "#464a3b", Border: "#ccd1c2",
			},
			Success: SemanticColor{
				Base: "#2d6a4f", Hover: "#1b4332", Active: "#133024",
				Fg: "#faf7f2", SoftBg: "#eaf4ef", SoftFg: "#1b4332", Border: "#b7e4c7",
			},
			Warning: SemanticColor{
				Base: "#9c6615", Hover: "#7f520e", Active: "#613d09",
				Fg: "#faf7f2", SoftBg: "#fbf3e4", SoftFg: "#7f520e", Border: "#ead0a2",
			},
			Danger: SemanticColor{
				Base: "#a62c2b", Hover: "#872221", Active: "#691918",
				Fg: "#faf7f2", SoftBg: "#faebea", SoftFg: "#872221", Border: "#e8b9b8",
			},
			Info: SemanticColor{
				Base: "#2b5b7a", Hover: "#20465e", Active: "#163345",
				Fg: "#faf7f2", SoftBg: "#ebf2f7", SoftFg: "#20465e", Border: "#b8d0e0",
			},
		},
	}
}

// DuskTheme: twilight slate, smoked glass surfaces with lit top inset edge, periwinkle & apricot signals.
func DuskTheme() *Theme {
	return &Theme{
		ID:          "dusk",
		Name:        "Dusk",
		NameKey:     "theme.dusk",
		Description: "Twilight slate with smoked glass surfaces and periwinkle signal",
		Genre:       GenreAtmospheric,
		Posture:     PostureCommitted,
		Material:    "twilight slate paper, smoked glass panels with lit top edge, periwinkle signal and warm apricot accent",
		Surface:     SurfaceGlass,
		Keywords:    []string{"treasury", "banking", "fintech", "finance", "payments", "accounting", "ledger", "billing", "invoice", "payroll", "saas", "ai", "evening", "atmospheric", "glass"},
		Polarity:    PolarityDark,
		Preview:     [3]string{"#121520", "#9ba9ff", "#f2b880"},
		Typography: TypographyTokens{
			FontSans:        `"Noto Sans Devanagari", "Nirmala UI", "Wix Madefor Text", "Inter", system-ui, sans-serif`,
			FontDisplay:     `"Noto Sans Devanagari", "Nirmala UI", "Wix Madefor Display", "Inter", system-ui, sans-serif`,
			FontMono:        `"JetBrains Mono", ui-monospace, SFMono-Regular, monospace`,
			LineHeightBase:  "1.62",
			LineHeightHead:  "1.2",
			TrackingDisplay: "-0.024em",
			DisplayWeight:   "550",
		},
		Radius: RadiusTokens{SM: "0.5rem", MD: "0.625rem", LG: "1rem", XL: "1.25rem", Full: "9999px"},
		Shadow: ShadowTokens{
			SM: "inset 0 1px 0 rgba(255, 255, 255, 0.08), 0 2px 6px rgba(6, 8, 15, 0.35)",
			MD: "inset 0 1px 0 rgba(255, 255, 255, 0.09), 0 14px 32px -12px rgba(6, 8, 15, 0.6)",
			LG: "inset 0 1px 0 rgba(255, 255, 255, 0.1), 0 24px 48px -18px rgba(6, 8, 15, 0.72)",
			XL: "inset 0 1px 0 rgba(255, 255, 255, 0.12), 0 32px 64px -20px rgba(6, 8, 15, 0.8)",
		},
		Colors: ColorTokens{
			BgCanvas:      "#121520",
			BgSurface:     "#191d2b",
			BgElevated:    "#212638",
			BgSubtle:      "#1d2232",
			BgMuted:       "#2a3147",
			BgOverlay:     "rgba(8, 10, 18, 0.76)",
			BgInverse:     "#f4f1ea",
			FgPrimary:     "#f3f0ea",
			FgSecondary:   "#cfd4e2",
			FgMuted:       "#99a1b8",
			FgInverse:     "#121520",
			FgDisabled:    "#67708a",
			BorderSubtle:  "#282f44",
			BorderDefault: "#38415d",
			BorderStrong:  "#505b7e",
			FocusRing:     "rgba(155, 169, 255, 0.38)",
			Primary: SemanticColor{
				Base: "#9ba9ff", Hover: "#b3beff", Active: "#8090f5",
				Fg: "#14182a", SoftBg: "#232949", SoftFg: "#c2cbff", Border: "#48548a",
			},
			Secondary: SemanticColor{
				Base: "#323952", Hover: "#3f4866", Active: "#262c40",
				Fg: "#f3f0ea", SoftBg: "#1d2232", SoftFg: "#cfd4e2", Border: "#465070",
			},
			Accent: SemanticColor{
				Base: "#f2b880", Hover: "#f6caa0", Active: "#e49d58",
				Fg: "#241608", SoftBg: "#33251b", SoftFg: "#f7cda5", Border: "#7a583a",
			},
			Success: SemanticColor{
				Base: "#82d4b0", Hover: "#9ee0c3", Active: "#64c097",
				Fg: "#0f241b", SoftBg: "#182e28", SoftFg: "#a0e0c4", Border: "#356656",
			},
			Warning: SemanticColor{
				Base: "#f2c179", Hover: "#f6d198", Active: "#e2a752",
				Fg: "#241705", SoftBg: "#332717", SoftFg: "#f6d49f", Border: "#7a5c30",
			},
			Danger: SemanticColor{
				Base: "#f28b92", Hover: "#f6a5ab", Active: "#e46b74",
				Fg: "#290c0f", SoftBg: "#361d23", SoftFg: "#f8b3b8", Border: "#7a3b42",
			},
			Info: SemanticColor{
				Base: "#8cc6f5", Hover: "#aad5f8", Active: "#6bb2eb",
				Fg: "#0d1f2e", SoftBg: "#192a3d", SoftFg: "#aed8f8", Border: "#365c7d",
			},
		},
	}
}

// KilnTheme: warm stoneware clay paper, deep charcoal ink, burnt ochre accent.
func KilnTheme() *Theme {
	return &Theme{
		ID:          "kiln",
		Name:        "Kiln",
		NameKey:     "theme.kiln",
		Description: "Warm stoneware clay surface with charcoal ink and ochre signal",
		Genre:       GenrePlayful,
		Posture:     PostureCommitted,
		Material:    "warm stoneware clay paper, crisp charcoal ink, tactile rounded pills, burnt ochre & sage signals",
		Surface:     SurfaceNone,
		Keywords:    []string{"ceramics", "shop", "commerce", "store", "food", "farm", "market", "community", "education", "learning", "warm", "friendly", "human", "india", "retail"},
		Polarity:    PolarityLight,
		Preview:     [3]string{"#f6efe6", "#b54708", "#3f6212"},
		Typography: TypographyTokens{
			FontSans:        `"Noto Sans Devanagari", "Nirmala UI", "Inter", system-ui, sans-serif`,
			FontDisplay:     `"Noto Sans Devanagari", "Nirmala UI", "Inter", system-ui, sans-serif`,
			FontMono:        `"JetBrains Mono", ui-monospace, SFMono-Regular, monospace`,
			LineHeightBase:  "1.62",
			LineHeightHead:  "1.2",
			TrackingDisplay: "-0.024em",
			DisplayWeight:   "750",
		},
		Radius: RadiusTokens{SM: "0.5rem", MD: "0.75rem", LG: "1rem", XL: "1.35rem", Full: "9999px"},
		Shadow: DefaultLightShadows(),
		Colors: ColorTokens{
			BgCanvas:      "#f6efe6",
			BgSurface:     "#fffaf4",
			BgElevated:    "#ffffff",
			BgSubtle:      "#ede2d4",
			BgMuted:       "#e2d3bf",
			BgOverlay:     "rgba(41, 30, 21, 0.48)",
			BgInverse:     "#291e15",
			FgPrimary:     "#291e15",
			FgSecondary:   "#4a3829",
			FgMuted:       "#6c5643",
			FgInverse:     "#fffaf4",
			FgDisabled:    "#a69381",
			BorderSubtle:  "#e2d4c2",
			BorderDefault: "#ccb8a0",
			BorderStrong:  "#9c8164",
			FocusRing:     "rgba(181, 71, 8, 0.28)",
			Primary: SemanticColor{
				Base: "#b54708", Hover: "#93370d", Active: "#7a2e0e",
				Fg: "#fffaf4", SoftBg: "#fef0e6", SoftFg: "#93370d", Border: "#f5c29d",
			},
			Secondary: SemanticColor{
				Base: "#4f463c", Hover: "#3a322a", Active: "#291e15",
				Fg: "#fffaf4", SoftBg: "#ede2d4", SoftFg: "#3a322a", Border: "#ccb8a0",
			},
			Accent: SemanticColor{
				Base: "#3f6212", Hover: "#365314", Active: "#29400e",
				Fg: "#fffaf4", SoftBg: "#eef5e4", SoftFg: "#365314", Border: "#c5dca8",
			},
			Success: SemanticColor{
				Base: "#166534", Hover: "#14532d", Active: "#0f3f22",
				Fg: "#ffffff", SoftBg: "#ecfdf5", SoftFg: "#14532d", Border: "#a7f3d0",
			},
			Warning: SemanticColor{
				Base: "#a16207", Hover: "#854d0e", Active: "#713f12",
				Fg: "#ffffff", SoftBg: "#fefce8", SoftFg: "#854d0e", Border: "#fde68a",
			},
			Danger: SemanticColor{
				Base: "#b91c1c", Hover: "#991b1b", Active: "#7f1d1d",
				Fg: "#ffffff", SoftBg: "#fef2f2", SoftFg: "#991b1b", Border: "#fecaca",
			},
			Info: SemanticColor{
				Base: "#0e7490", Hover: "#155e75", Active: "#164e63",
				Fg: "#ffffff", SoftBg: "#ecfeff", SoftFg: "#155e75", Border: "#a5f3fc",
			},
		},
	}
}

// TerminalTheme: carbon phosphor console with subtle grid texture and emerald signal.
func TerminalTheme() *Theme {
	return &Theme{
		ID:          "terminal",
		Name:        "Terminal",
		NameKey:     "theme.terminal",
		Description: "Carbon phosphor console with crisp grid and emerald signal",
		Genre:       GenreAtmospheric,
		Posture:     PostureRestrained,
		Material:    "carbon console paper with faint grid rules, crisp chalk ink, tight corners, phosphor emerald signal",
		Surface:     SurfaceGrid,
		Keywords:    []string{"terminal", "cli", "shell", "console", "ops", "devops", "monitoring", "logs", "security", "cyber", "server", "infra", "status", "metrics", "dark"},
		Polarity:    PolarityDark,
		Preview:     [3]string{"#0b0f0d", "#34d399", "#fbbf24"},
		Typography: TypographyTokens{
			FontSans:        `"Noto Sans Devanagari", "Nirmala UI", "IBM Plex Sans", "Inter", system-ui, sans-serif`,
			FontDisplay:     `"Noto Sans Devanagari", "Nirmala UI", "JetBrains Mono", ui-monospace, monospace`,
			FontMono:        `"JetBrains Mono", "Cascadia Code", ui-monospace, SFMono-Regular, monospace`,
			LineHeightBase:  "1.58",
			LineHeightHead:  "1.22",
			TrackingDisplay: "-0.025em",
			DisplayWeight:   "650",
		},
		Radius: RadiusTokens{SM: "0.1875rem", MD: "0.25rem", LG: "0.375rem", XL: "0.5rem", Full: "9999px"},
		Shadow: DefaultDarkShadows(),
		Colors: ColorTokens{
			BgCanvas:      "#0b0f0d",
			BgSurface:     "#111714",
			BgElevated:    "#18211c",
			BgSubtle:      "#151c18",
			BgMuted:       "#1e2923",
			BgOverlay:     "rgba(4, 8, 6, 0.8)",
			BgInverse:     "#e8f2ec",
			FgPrimary:     "#e8f2ec",
			FgSecondary:   "#b8ccc0",
			FgMuted:       "#829e8e",
			FgInverse:     "#0b0f0d",
			FgDisabled:    "#536b5d",
			BorderSubtle:  "#1e2b24",
			BorderDefault: "#2b3e33",
			BorderStrong:  "#3f5c4b",
			FocusRing:     "rgba(52, 211, 153, 0.35)",
			Primary: SemanticColor{
				Base: "#34d399", Hover: "#52deab", Active: "#10b981",
				Fg: "#062116", SoftBg: "#112b22", SoftFg: "#6ee7b7", Border: "#1f6b51",
			},
			Secondary: SemanticColor{
				Base: "#2b3e33", Hover: "#385042", Active: "#1e2b24",
				Fg: "#e8f2ec", SoftBg: "#151c18", SoftFg: "#b8ccc0", Border: "#3a5445",
			},
			Accent: SemanticColor{
				Base: "#fbbf24", Hover: "#fcd34d", Active: "#f59e0b",
				Fg: "#241702", SoftBg: "#2e240d", SoftFg: "#fde68a", Border: "#7a5e14",
			},
			Success: SemanticColor{
				Base: "#4ade80", Hover: "#86efac", Active: "#22c55e",
				Fg: "#052410", SoftBg: "#102b19", SoftFg: "#86efac", Border: "#1d6b38",
			},
			Warning: SemanticColor{
				Base: "#fbbf24", Hover: "#fcd34d", Active: "#f59e0b",
				Fg: "#241702", SoftBg: "#2e240d", SoftFg: "#fde68a", Border: "#7a5e14",
			},
			Danger: SemanticColor{
				Base: "#f87171", Hover: "#fca5a5", Active: "#ef4444",
				Fg: "#260808", SoftBg: "#331414", SoftFg: "#fca5a5", Border: "#803030",
			},
			Info: SemanticColor{
				Base: "#38bdf8", Hover: "#7dd3fc", Active: "#0ea5e9",
				Fg: "#07202e", SoftBg: "#0f2736", SoftFg: "#7dd3fc", Border: "#1d5d80",
			},
		},
	}
}
