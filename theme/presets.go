package theme

// BuiltinThemes returns all 58 built-in selectable preset themes (50 material themes + 8 classic presets).
func BuiltinThemes() []*Theme {
	out := make([]*Theme, 0, 58)
	out = append(out, CoreMaterials()...)
	out = append(out, ExtendedMaterials()...)
	out = append(out,
		LightTheme(),
		DarkTheme(),
		HighContrastTheme(),
		NordTheme(),
		DraculaTheme(),
		OceanTheme(),
		ForestTheme(),
		SolarizedTheme(),
	)
	return out
}

// LightTheme returns the crisp default light palette.
func LightTheme() *Theme {
	return &Theme{
		ID:          "light",
		Name:        "Light",
		NameKey:     "theme.light",
		Description: "Crisp neutral light workspace",
		Polarity:    PolarityLight,
		Preview:     [3]string{"#f8fafc", "#2563eb", "#7c3aed"},
		Typography:  DefaultTypography(),
		Radius:      DefaultRadii(),
		Shadow:      DefaultLightShadows(),
		Colors: ColorTokens{
			BgCanvas:      "#f8fafc",
			BgSurface:     "#ffffff",
			BgElevated:    "#ffffff",
			BgSubtle:      "#f1f5f9",
			BgMuted:       "#e2e8f0",
			BgOverlay:     "rgba(15, 23, 42, 0.45)",
			BgInverse:     "#0f172a",
			FgPrimary:     "#0f172a",
			FgSecondary:   "#334155",
			FgMuted:       "#64748b",
			FgInverse:     "#f8fafc",
			FgDisabled:    "#94a3b8",
			BorderSubtle:  "#e2e8f0",
			BorderDefault: "#cbd5e1",
			BorderStrong:  "#94a3b8",
			FocusRing:     "rgba(37, 99, 235, 0.35)",
			Primary: SemanticColor{
				Base: "#2563eb", Hover: "#1d4ed8", Active: "#1e40af",
				Fg: "#ffffff", SoftBg: "#eff6ff", SoftFg: "#1d4ed8", Border: "#bfdbfe",
			},
			Secondary: SemanticColor{
				Base: "#475569", Hover: "#334155", Active: "#1e293b",
				Fg: "#ffffff", SoftBg: "#f1f5f9", SoftFg: "#334155", Border: "#cbd5e1",
			},
			Accent: SemanticColor{
				Base: "#7c3aed", Hover: "#6d28d9", Active: "#5b21b6",
				Fg: "#ffffff", SoftBg: "#f5f3ff", SoftFg: "#6d28d9", Border: "#ddd6fe",
			},
			Success: SemanticColor{
				Base: "#15803d", Hover: "#166534", Active: "#14532d",
				Fg: "#ffffff", SoftBg: "#f0fdf4", SoftFg: "#166534", Border: "#bbf7d0",
			},
			Warning: SemanticColor{
				Base: "#b45309", Hover: "#92400e", Active: "#78350f",
				Fg: "#ffffff", SoftBg: "#fffbeb", SoftFg: "#92400e", Border: "#fde68a",
			},
			Danger: SemanticColor{
				Base: "#dc2626", Hover: "#b91c1c", Active: "#991b1b",
				Fg: "#ffffff", SoftBg: "#fef2f2", SoftFg: "#b91c1c", Border: "#fecaca",
			},
			Info: SemanticColor{
				Base: "#0369a1", Hover: "#075985", Active: "#0c4a6e",
				Fg: "#ffffff", SoftBg: "#f0f9ff", SoftFg: "#075985", Border: "#bae6fd",
			},
		},
	}
}

// DarkTheme returns a low-glare modern slate dark palette.
func DarkTheme() *Theme {
	return &Theme{
		ID:          "dark",
		Name:        "Dark",
		NameKey:     "theme.dark",
		Description: "Balanced modern slate dark mode",
		Polarity:    PolarityDark,
		Preview:     [3]string{"#0b1120", "#3b82f6", "#a78bfa"},
		Typography:  DefaultTypography(),
		Radius:      DefaultRadii(),
		Shadow:      DefaultDarkShadows(),
		Colors: ColorTokens{
			BgCanvas:      "#0b1120",
			BgSurface:     "#111827",
			BgElevated:    "#1e293b",
			BgSubtle:      "#172033",
			BgMuted:       "#243044",
			BgOverlay:     "rgba(2, 6, 23, 0.72)",
			BgInverse:     "#f8fafc",
			FgPrimary:     "#f1f5f9",
			FgSecondary:   "#cbd5e1",
			FgMuted:       "#94a3b8",
			FgInverse:     "#0f172a",
			FgDisabled:    "#64748b",
			BorderSubtle:  "#1e293b",
			BorderDefault: "#334155",
			BorderStrong:  "#475569",
			FocusRing:     "rgba(96, 165, 250, 0.45)",
			Primary: SemanticColor{
				Base: "#2563eb", Hover: "#3b82f6", Active: "#1d4ed8",
				Fg: "#ffffff", SoftBg: "#172554", SoftFg: "#93c5fd", Border: "#1e40af",
			},
			Secondary: SemanticColor{
				Base: "#475569", Hover: "#64748b", Active: "#334155",
				Fg: "#f8fafc", SoftBg: "#1e293b", SoftFg: "#cbd5e1", Border: "#475569",
			},
			Accent: SemanticColor{
				Base: "#7c3aed", Hover: "#8b5cf6", Active: "#6d28d9",
				Fg: "#ffffff", SoftBg: "#2e1065", SoftFg: "#c4b5fd", Border: "#5b21b6",
			},
			Success: SemanticColor{
				Base: "#15803d", Hover: "#16a34a", Active: "#166534",
				Fg: "#ffffff", SoftBg: "#052e16", SoftFg: "#86efac", Border: "#166534",
			},
			Warning: SemanticColor{
				Base: "#b45309", Hover: "#d97706", Active: "#92400e",
				Fg: "#ffffff", SoftBg: "#451a03", SoftFg: "#fcd34d", Border: "#92400e",
			},
			Danger: SemanticColor{
				Base: "#dc2626", Hover: "#ef4444", Active: "#b91c1c",
				Fg: "#ffffff", SoftBg: "#450a0a", SoftFg: "#fca5a5", Border: "#991b1b",
			},
			Info: SemanticColor{
				Base: "#0284c7", Hover: "#0ea5e9", Active: "#0369a1",
				Fg: "#ffffff", SoftBg: "#082f49", SoftFg: "#7dd3fc", Border: "#075985",
			},
		},
	}
}

// HighContrastTheme returns a maximum-contrast accessibility theme targeting WCAG AAA.
func HighContrastTheme() *Theme {
	return &Theme{
		ID:          "high-contrast",
		Name:        "High Contrast",
		NameKey:     "theme.highContrast",
		Description: "Maximum legibility and sharp focus rings",
		Polarity:    PolarityDark,
		Preview:     [3]string{"#000000", "#ffd400", "#00e5ff"},
		Typography:  DefaultTypography(),
		Radius:      RadiusTokens{SM: "0.25rem", MD: "0.25rem", LG: "0.375rem", XL: "0.5rem", Full: "9999px"},
		Shadow:      DefaultDarkShadows(),
		Colors: ColorTokens{
			BgCanvas:      "#000000",
			BgSurface:     "#0a0a0a",
			BgElevated:    "#141414",
			BgSubtle:      "#1a1a1a",
			BgMuted:       "#262626",
			BgOverlay:     "rgba(0, 0, 0, 0.85)",
			BgInverse:     "#ffffff",
			FgPrimary:     "#ffffff",
			FgSecondary:   "#f5f5f5",
			FgMuted:       "#d4d4d4",
			FgInverse:     "#000000",
			FgDisabled:    "#a3a3a3",
			BorderSubtle:  "#737373",
			BorderDefault: "#ffffff",
			BorderStrong:  "#ffd400",
			FocusRing:     "rgba(255, 212, 0, 0.75)",
			Primary: SemanticColor{
				Base: "#ffd400", Hover: "#ffe042", Active: "#e6be00",
				Fg: "#000000", SoftBg: "#292200", SoftFg: "#ffe566", Border: "#ffd400",
			},
			Secondary: SemanticColor{
				Base: "#ffffff", Hover: "#e5e5e5", Active: "#d4d4d4",
				Fg: "#000000", SoftBg: "#1f1f1f", SoftFg: "#ffffff", Border: "#ffffff",
			},
			Accent: SemanticColor{
				Base: "#00e5ff", Hover: "#5cf0ff", Active: "#00bdd4",
				Fg: "#000000", SoftBg: "#00262b", SoftFg: "#7ff3ff", Border: "#00e5ff",
			},
			Success: SemanticColor{
				Base: "#4ade80", Hover: "#86efac", Active: "#22c55e",
				Fg: "#000000", SoftBg: "#052e16", SoftFg: "#86efac", Border: "#4ade80",
			},
			Warning: SemanticColor{
				Base: "#fbbf24", Hover: "#fcd34d", Active: "#f59e0b",
				Fg: "#000000", SoftBg: "#2e1f00", SoftFg: "#fde68a", Border: "#fbbf24",
			},
			Danger: SemanticColor{
				Base: "#ff6b6b", Hover: "#ff8f8f", Active: "#ff4747",
				Fg: "#000000", SoftBg: "#330808", SoftFg: "#ffa3a3", Border: "#ff6b6b",
			},
			Info: SemanticColor{
				Base: "#60c5ff", Hover: "#8fd6ff", Active: "#33b1ff",
				Fg: "#000000", SoftBg: "#002238", SoftFg: "#99dbff", Border: "#60c5ff",
			},
		},
	}
}

// NordTheme returns the Arctic blue-grey Nord palette.
func NordTheme() *Theme {
	return &Theme{
		ID:          "nord",
		Name:        "Nord",
		NameKey:     "theme.nord",
		Description: "Cool Arctic blue-grey tones",
		Polarity:    PolarityDark,
		Preview:     [3]string{"#2e3440", "#88c0d0", "#a3be8c"},
		Typography:  DefaultTypography(),
		Radius:      DefaultRadii(),
		Shadow:      DefaultDarkShadows(),
		Colors: ColorTokens{
			BgCanvas:      "#2e3440",
			BgSurface:     "#3b4252",
			BgElevated:    "#434c5e",
			BgSubtle:      "#353c4a",
			BgMuted:       "#4c566a",
			BgOverlay:     "rgba(36, 41, 51, 0.72)",
			BgInverse:     "#eceff4",
			FgPrimary:     "#eceff4",
			FgSecondary:   "#e5e9f0",
			FgMuted:       "#d8dee9",
			FgInverse:     "#2e3440",
			FgDisabled:    "#8f9bb0",
			BorderSubtle:  "#434c5e",
			BorderDefault: "#4c566a",
			BorderStrong:  "#616e88",
			FocusRing:     "rgba(136, 192, 208, 0.45)",
			Primary: SemanticColor{
				Base: "#88c0d0", Hover: "#9bd0de", Active: "#73aec0",
				Fg: "#2e3440", SoftBg: "#334752", SoftFg: "#a6d8e6", Border: "#5e81ac",
			},
			Secondary: SemanticColor{
				Base: "#4c566a", Hover: "#5e6a82", Active: "#434c5e",
				Fg: "#eceff4", SoftBg: "#3b4252", SoftFg: "#e5e9f0", Border: "#616e88",
			},
			Accent: SemanticColor{
				Base: "#b48ead", Hover: "#c4a3be", Active: "#a07699",
				Fg: "#2e3440", SoftBg: "#42394a", SoftFg: "#dec4da", Border: "#8c6985",
			},
			Success: SemanticColor{
				Base: "#a3be8c", Hover: "#b5cca1", Active: "#8fab77",
				Fg: "#2e3440", SoftBg: "#384539", SoftFg: "#c7dbba", Border: "#7b9666",
			},
			Warning: SemanticColor{
				Base: "#ebcb8b", Hover: "#f2d8a2", Active: "#e2bb6e",
				Fg: "#2e3440", SoftBg: "#474133", SoftFg: "#f5dfb2", Border: "#c7a86c",
			},
			Danger: SemanticColor{
				Base: "#b04c56", Hover: "#bf616a", Active: "#983f48",
				Fg: "#ffffff", SoftBg: "#473238", SoftFg: "#e8a5ab", Border: "#9c4c54",
			},
			Info: SemanticColor{
				Base: "#81a1c1", Hover: "#96b3cf", Active: "#6c8eb0",
				Fg: "#2e3440", SoftBg: "#344152", SoftFg: "#b3cae0", Border: "#5e81ac",
			},
		},
	}
}

// DraculaTheme returns the iconic Dracula developer dark palette.
func DraculaTheme() *Theme {
	return &Theme{
		ID:          "dracula",
		Name:        "Dracula",
		NameKey:     "theme.dracula",
		Description: "Vibrant purple, cyan & pink dark theme",
		Polarity:    PolarityDark,
		Preview:     [3]string{"#282a36", "#bd93f9", "#ff79c6"},
		Typography:  DefaultTypography(),
		Radius:      DefaultRadii(),
		Shadow:      DefaultDarkShadows(),
		Colors: ColorTokens{
			BgCanvas:      "#1e1f29",
			BgSurface:     "#282a36",
			BgElevated:    "#323545",
			BgSubtle:      "#2e303e",
			BgMuted:       "#44475a",
			BgOverlay:     "rgba(18, 19, 26, 0.76)",
			BgInverse:     "#f8f8f2",
			FgPrimary:     "#f8f8f2",
			FgSecondary:   "#e2e2da",
			FgMuted:       "#b0bad6",
			FgInverse:     "#282a36",
			FgDisabled:    "#7c849f",
			BorderSubtle:  "#373a4d",
			BorderDefault: "#44475a",
			BorderStrong:  "#6272a4",
			FocusRing:     "rgba(189, 147, 249, 0.5)",
			Primary: SemanticColor{
				Base: "#bd93f9", Hover: "#cfaeff", Active: "#a676f0",
				Fg: "#1e1f29", SoftBg: "#352c4d", SoftFg: "#d9bfff", Border: "#7b5ab0",
			},
			Secondary: SemanticColor{
				Base: "#44475a", Hover: "#555970", Active: "#383b4a",
				Fg: "#f8f8f2", SoftBg: "#313342", SoftFg: "#e2e2da", Border: "#6272a4",
			},
			Accent: SemanticColor{
				Base: "#ff79c6", Hover: "#ff99d4", Active: "#f058b0",
				Fg: "#1e1f29", SoftBg: "#45273b", SoftFg: "#ffb3df", Border: "#b84e8b",
			},
			Success: SemanticColor{
				Base: "#50fa7b", Hover: "#78ff9b", Active: "#33e060",
				Fg: "#1e1f29", SoftBg: "#1f3d2b", SoftFg: "#8affaa", Border: "#2f994b",
			},
			Warning: SemanticColor{
				Base: "#f1fa8c", Hover: "#f6fca9", Active: "#e4f06b",
				Fg: "#1e1f29", SoftBg: "#3d3d22", SoftFg: "#f7fca8", Border: "#9ea649",
			},
			Danger: SemanticColor{
				Base: "#ff5555", Hover: "#ff7777", Active: "#e03e3e",
				Fg: "#1e1f29", SoftBg: "#452226", SoftFg: "#ff9999", Border: "#b33737",
			},
			Info: SemanticColor{
				Base: "#8be9fd", Hover: "#abedfe", Active: "#64d9f2",
				Fg: "#1e1f29", SoftBg: "#213c45", SoftFg: "#b3f2ff", Border: "#4ca6ba",
			},
		},
	}
}

// OceanTheme returns a refreshing teal & navy coastal light palette.
func OceanTheme() *Theme {
	return &Theme{
		ID:          "ocean",
		Name:        "Ocean",
		NameKey:     "theme.ocean",
		Description: "Clean maritime teal and navy tones",
		Polarity:    PolarityLight,
		Preview:     [3]string{"#f0f9ff", "#0e7490", "#0284c7"},
		Typography:  DefaultTypography(),
		Radius:      DefaultRadii(),
		Shadow:      DefaultLightShadows(),
		Colors: ColorTokens{
			BgCanvas:      "#f0f9ff",
			BgSurface:     "#ffffff",
			BgElevated:    "#ffffff",
			BgSubtle:      "#e0f2fe",
			BgMuted:       "#bae6fd",
			BgOverlay:     "rgba(8, 47, 73, 0.45)",
			BgInverse:     "#082f49",
			FgPrimary:     "#082f49",
			FgSecondary:   "#0c4a6e",
			FgMuted:       "#3b6e8c",
			FgInverse:     "#f0f9ff",
			FgDisabled:    "#7da3b8",
			BorderSubtle:  "#cce8f6",
			BorderDefault: "#9cd1eb",
			BorderStrong:  "#5fa8cc",
			FocusRing:     "rgba(14, 116, 144, 0.35)",
			Primary: SemanticColor{
				Base: "#0e7490", Hover: "#155e75", Active: "#164e63",
				Fg: "#ffffff", SoftBg: "#ecfeff", SoftFg: "#155e75", Border: "#a5f3fc",
			},
			Secondary: SemanticColor{
				Base: "#335c6e", Hover: "#254654", Active: "#19323d",
				Fg: "#ffffff", SoftBg: "#e6f1f5", SoftFg: "#254654", Border: "#b3d1de",
			},
			Accent: SemanticColor{
				Base: "#0284c7", Hover: "#0369a1", Active: "#075985",
				Fg: "#ffffff", SoftBg: "#e0f2fe", SoftFg: "#075985", Border: "#7dd3fc",
			},
			Success: SemanticColor{
				Base: "#0f766e", Hover: "#115e59", Active: "#134e4a",
				Fg: "#ffffff", SoftBg: "#f0fdfa", SoftFg: "#115e59", Border: "#99f6e4",
			},
			Warning: SemanticColor{
				Base: "#b45309", Hover: "#92400e", Active: "#78350f",
				Fg: "#ffffff", SoftBg: "#fffbeb", SoftFg: "#92400e", Border: "#fde68a",
			},
			Danger: SemanticColor{
				Base: "#be123c", Hover: "#9f1239", Active: "#881337",
				Fg: "#ffffff", SoftBg: "#fff1f2", SoftFg: "#9f1239", Border: "#fecdd3",
			},
			Info: SemanticColor{
				Base: "#0369a1", Hover: "#075985", Active: "#0c4a6e",
				Fg: "#ffffff", SoftBg: "#e0f2fe", SoftFg: "#075985", Border: "#bae6fd",
			},
		},
	}
}

// ForestTheme returns a calm deep pine green dark palette with warm amber accents.
func ForestTheme() *Theme {
	return &Theme{
		ID:          "forest",
		Name:        "Forest",
		NameKey:     "theme.forest",
		Description: "Deep pine greens with warm amber highlights",
		Polarity:    PolarityDark,
		Preview:     [3]string{"#12211a", "#34d399", "#eab308"},
		Typography:  DefaultTypography(),
		Radius:      DefaultRadii(),
		Shadow:      DefaultDarkShadows(),
		Colors: ColorTokens{
			BgCanvas:      "#12211a",
			BgSurface:     "#192d24",
			BgElevated:    "#213a2e",
			BgSubtle:      "#1c3328",
			BgMuted:       "#2a4739",
			BgOverlay:     "rgba(8, 17, 13, 0.72)",
			BgInverse:     "#edf7f1",
			FgPrimary:     "#edf7f1",
			FgSecondary:   "#c8e0d2",
			FgMuted:       "#94b5a2",
			FgInverse:     "#12211a",
			FgDisabled:    "#60806e",
			BorderSubtle:  "#243f32",
			BorderDefault: "#315443",
			BorderStrong:  "#48755e",
			FocusRing:     "rgba(52, 211, 153, 0.42)",
			Primary: SemanticColor{
				Base: "#34d399", Hover: "#52deab", Active: "#10b981",
				Fg: "#0b2419", SoftBg: "#173d2e", SoftFg: "#7ef0c4", Border: "#1f7a59",
			},
			Secondary: SemanticColor{
				Base: "#3b5e4c", Hover: "#49735e", Active: "#2e4a3c",
				Fg: "#edf7f1", SoftBg: "#1e362a", SoftFg: "#c8e0d2", Border: "#48755e",
			},
			Accent: SemanticColor{
				Base: "#eab308", Hover: "#facc15", Active: "#ca8a04",
				Fg: "#1e1a05", SoftBg: "#3d3411", SoftFg: "#fde047", Border: "#856a12",
			},
			Success: SemanticColor{
				Base: "#4ade80", Hover: "#74e89e", Active: "#22c55e",
				Fg: "#0a2413", SoftBg: "#143b22", SoftFg: "#86efac", Border: "#1f7a42",
			},
			Warning: SemanticColor{
				Base: "#f59e0b", Hover: "#fbbf24", Active: "#d97706",
				Fg: "#241604", SoftBg: "#3d2a0d", SoftFg: "#fcd34d", Border: "#945f0f",
			},
			Danger: SemanticColor{
				Base: "#f87171", Hover: "#fca5a5", Active: "#ef4444",
				Fg: "#290a0a", SoftBg: "#421e1e", SoftFg: "#ffb0b0", Border: "#993636",
			},
			Info: SemanticColor{
				Base: "#5eead4", Hover: "#85f2e1", Active: "#2dd4bf",
				Fg: "#0a2420", SoftBg: "#143b35", SoftFg: "#99f6e4", Border: "#1e7a6b",
			},
		},
	}
}

// SolarizedTheme returns Ethan Schoonover-inspired warm cream Solarized light tones.
func SolarizedTheme() *Theme {
	return &Theme{
		ID:          "solarized",
		Name:        "Solarized",
		NameKey:     "theme.solarized",
		Description: "Warm low-eye-strain cream and teal palette",
		Polarity:    PolarityLight,
		Preview:     [3]string{"#fdf6e3", "#268bd2", "#2aa198"},
		Typography:  DefaultTypography(),
		Radius:      DefaultRadii(),
		Shadow:      DefaultLightShadows(),
		Colors: ColorTokens{
			BgCanvas:      "#fdf6e3",
			BgSurface:     "#fefbf0",
			BgElevated:    "#ffffff",
			BgSubtle:      "#eee8d5",
			BgMuted:       "#e3dcc6",
			BgOverlay:     "rgba(7, 54, 66, 0.45)",
			BgInverse:     "#073642",
			FgPrimary:     "#073642",
			FgSecondary:   "#355863",
			FgMuted:       "#586e75",
			FgInverse:     "#fdf6e3",
			FgDisabled:    "#93a1a1",
			BorderSubtle:  "#e6dec8",
			BorderDefault: "#d3cbb3",
			BorderStrong:  "#b5ad96",
			FocusRing:     "rgba(38, 139, 210, 0.35)",
			Primary: SemanticColor{
				Base: "#1e74b3", Hover: "#175e91", Active: "#124c75",
				Fg: "#fdf6e3", SoftBg: "#e8f2f9", SoftFg: "#175e91", Border: "#b3d4eb",
			},
			Secondary: SemanticColor{
				Base: "#586e75", Hover: "#44585e", Active: "#324247",
				Fg: "#fdf6e3", SoftBg: "#eee8d5", SoftFg: "#355863", Border: "#c9c1ab",
			},
			Accent: SemanticColor{
				Base: "#1e7d76", Hover: "#17635d", Active: "#114d48",
				Fg: "#fdf6e3", SoftBg: "#e6f3f2", SoftFg: "#17635d", Border: "#add9d5",
			},
			Success: SemanticColor{
				Base: "#5c6d00", Hover: "#495700", Active: "#384200",
				Fg: "#fdf6e3", SoftBg: "#f2f4e2", SoftFg: "#495700", Border: "#cdd4a1",
			},
			Warning: SemanticColor{
				Base: "#9c6d00", Hover: "#7d5700", Active: "#634500",
				Fg: "#fdf6e3", SoftBg: "#faf2df", SoftFg: "#7d5700", Border: "#e3cca0",
			},
			Danger: SemanticColor{
				Base: "#c42c29", Hover: "#a3221f", Active: "#851a18",
				Fg: "#fdf6e3", SoftBg: "#fae8e7", SoftFg: "#a3221f", Border: "#e6b3b2",
			},
			Info: SemanticColor{
				Base: "#1e74b3", Hover: "#175e91", Active: "#124c75",
				Fg: "#fdf6e3", SoftBg: "#e8f2f9", SoftFg: "#175e91", Border: "#b3d4eb",
			},
		},
	}
}
