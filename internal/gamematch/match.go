package gamematch

import (
	"path"
	"regexp"
	"strings"
	"unicode"
)

var (
	knownExts = map[string]bool{
		".nes": true, ".sfc": true, ".smc": true, ".gb": true, ".gbc": true, ".gba": true,
		".n64": true, ".z64": true, ".v64": true, ".nds": true, ".md": true, ".gen": true,
		".bin": true, ".cue": true, ".iso": true, ".chd": true, ".pbp": true, ".cso": true,
		".zip": true, ".7z": true, ".pce": true, ".gg": true, ".sms": true, ".ngp": true,
		".ngc": true, ".32x": true, ".wad": true, ".lnx": true, ".ws": true, ".wsc": true,
		".a26": true, ".gdi": true,
	}

	subsetTagRe   = regexp.MustCompile(`(?i)(\[\s*subset\b|~\s*(hack|homebrew|prototype)\s*~)`)
	bracketTagRe  = regexp.MustCompile(`\s*(\([^)]*\)|\[[^\]]*\]|~[^~]*~)`)
	trailingArtRe = regexp.MustCompile(`(?i)^(.+?),\s+(the|a|an)(?:\s*[:\-–—]\s*(.+))?$`)
	leadingArtRe  = regexp.MustCompile(`(?i)^(the|a|an)\s+`)
)

// raConsoleToMUOS maps RetroAchievements ConsoleIDs to muOS Andromeda canonical system names.
var raConsoleToMUOS = map[int]string{
	1:  "Sega Mega Drive - Genesis",
	2:  "Nintendo 64",
	3:  "Nintendo SNES - SFC",
	4:  "Nintendo Game Boy",
	5:  "Nintendo Game Boy Advance",
	6:  "Nintendo Game Boy Color",
	7:  "Nintendo NES - Famicom",
	8:  "NEC PC Engine",
	9:  "Sega Mega-CD - Sega CD",
	10: "Sega 32X",
	11: "Sega Master System",
	12: "Sony PlayStation",
	13: "Atari Lynx",
	14: "SNK Neo Geo Pocket",
	15: "Sega Game Gear",
	18: "Nintendo DS",
	21: "Sony PlayStation 2",
	25: "Atari 2600",
	27: "Arcade",
	39: "Sega Saturn",
	40: "Sega Dreamcast",
	41: "Sony PlayStation Portable",
	53: "WonderSwan",
	76: "NEC PC Engine CD",
}

// systemKeyToRAConsole maps lowercased canonical muOS system names and common folder prefixes
// to one or more RetroAchievements ConsoleIDs.
var systemKeyToRAConsole = map[string][]int{
	"sega mega drive - genesis": {1},
	"mega drive":                {1},
	"genesis":                   {1},
	"md":                        {1},

	"nintendo 64": {2},
	"n64":         {2},

	"nintendo snes - sfc": {3},
	"snes":                {3},
	"sfc":                 {3},
	"super nintendo":      {3},

	"nintendo game boy": {4},
	"game boy":          {4},
	"gb":                {4},

	"nintendo game boy advance": {5},
	"game boy advance":          {5},
	"gba":                       {5},

	"nintendo game boy color": {6},
	"game boy color":          {6},
	"gbc":                     {6},

	"nintendo nes - famicom": {7},
	"nes":                    {7},
	"fc":                     {7},
	"famicom":                {7},

	"nec pc engine": {8},
	"pc engine":     {8},
	"pce":           {8},

	"sega mega-cd - sega cd": {9},
	"sega cd":                {9},
	"mdcd":                   {9},

	"sega 32x": {10},
	"32x":      {10},
	"sega32x":  {10},

	"sega master system": {11},
	"master system":      {11},
	"sms":                {11},

	"sony playstation": {12},
	"playstation":      {12},
	"ps":               {12},
	"psx":              {12},
	"ps1":              {12},

	"atari lynx": {13},
	"lynx":       {13},

	"snk neo geo pocket":       {14},
	"snk neo geo pocket color": {14},
	"neo geo pocket":           {14},
	"ngp":                      {14},
	"ngpc":                     {14},

	"sega game gear": {15},
	"game gear":      {15},
	"gg":             {15},

	"nintendo ds": {18},
	"nds":         {18},

	"sony playstation 2": {21},
	"playstation 2":      {21},
	"ps2":                {21},

	"atari 2600": {25},
	"atari":      {25},

	"arcade":      {27},
	"fbneo":       {27},
	"mame":        {27},
	"varcade":     {27},
	"snk neo geo": {27},
	"neogeo":      {27},

	"sega saturn": {39},
	"saturn":      {39},

	"sega dreamcast": {40},
	"dreamcast":      {40},
	"dc":             {40},

	"sony playstation portable": {41},
	"playstation portable":      {41},
	"psp":                       {41},

	"wonderswan":       {53},
	"wonderswan color": {53},
	"ws":               {53},
	"wsc":              {53},

	"nec pc engine cd": {76},
	"pc engine cd":     {76},
	"pcecd":            {76},
}

// MUOSSystemForRAConsole maps a RetroAchievements ConsoleID to a muOS Andromeda canonical system name.
func MUOSSystemForRAConsole(consoleID int) string {
	return raConsoleToMUOS[consoleID]
}

// RAConsoleIDs resolves candidate RetroAchievements ConsoleIDs from a muOS system name
// and optional gameKey prefix (e.g. "gba/metroid-fusion.gba").
func RAConsoleIDs(system, gameKey string) []int {
	seen := make(map[int]bool)
	var out []int
	add := func(ids []int) {
		for _, id := range ids {
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}

	sysKey := strings.ToLower(strings.TrimSpace(system))
	if sysKey != "" {
		add(systemKeyToRAConsole[sysKey])
	}
	if idx := strings.IndexByte(gameKey, '/'); idx > 0 {
		prefix := strings.ToLower(strings.TrimSpace(gameKey[:idx]))
		add(systemKeyToRAConsole[prefix])
	}
	return out
}

// IsSubsetOrHack reports whether a RetroAchievements title marks a subset, hack, homebrew, or prototype.
func IsSubsetOrHack(title string) bool {
	return subsetTagRe.MatchString(title)
}

// ROMStem extracts the base filename without known ROM/archive extension from a path or key.
func ROMStem(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = strings.ReplaceAll(s, "\\", "/")
	base := path.Base(s)
	if base == "." || base == "/" {
		return ""
	}
	return stripKnownExt(base)
}

func stripKnownExt(s string) string {
	s = strings.TrimSpace(s)
	for {
		dot := strings.LastIndexByte(s, '.')
		if dot <= 0 || dot == len(s)-1 {
			return s
		}
		ext := strings.ToLower(s[dot:])
		if !knownExts[ext] {
			return s
		}
		s = s[:dot]
	}
}

// CleanTitle produces the primary normalized matching key for a ROM or RetroAchievements game title.
// It strips known ROM extensions and region/revision tags, reorders trailing ", The" articles,
// folds Latin accents, and collapses punctuation into single lowercase spaces.
func CleanTitle(raw string) string {
	s := stripKnownExt(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	stripped := strings.TrimSpace(bracketTagRe.ReplaceAllString(s, " "))
	if stripped != "" {
		s = stripped
	}
	if m := trailingArtRe.FindStringSubmatch(s); m != nil {
		reordered := strings.TrimSpace(m[2]) + " " + strings.TrimSpace(m[1])
		if sub := strings.TrimSpace(m[3]); sub != "" {
			reordered += " " + sub
		}
		s = reordered
	}
	return normalizeChars(s)
}

// TitleKeys returns deduplicated matching keys for raw in priority order:
// primary normalized title, then leading-article-stripped fallback when different.
func TitleKeys(raw string) []string {
	primary := CleanTitle(raw)
	if primary == "" {
		return nil
	}
	keys := []string{primary}
	if noArt := strings.TrimSpace(leadingArtRe.ReplaceAllString(primary, "")); noArt != "" && noArt != primary {
		keys = append(keys, noArt)
	}
	return keys
}

// StripTags returns a display-friendly title without trailing ROM extension or region brackets,
// preserving original casing (useful when probing local muOS catalogue artwork filenames).
func StripTags(raw string) string {
	s := stripKnownExt(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	stripped := strings.TrimSpace(bracketTagRe.ReplaceAllString(s, ""))
	if stripped == "" {
		return s
	}
	return strings.Join(strings.Fields(stripped), " ")
}

func normalizeChars(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := true
	writeSpace := func() {
		if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}

	for _, r := range s {
		r = foldLatin(r)
		switch {
		case r == '&':
			writeSpace()
			b.WriteString("and")
			lastSpace = false
			writeSpace()
		case r == '\'' || r == '’' || r == '`':
			// Drop apostrophes without splitting ("Link's" -> "links").
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(unicode.ToLower(r))
			lastSpace = false
		default:
			writeSpace()
		}
	}
	return strings.TrimSpace(b.String())
}

func foldLatin(r rune) rune {
	switch r {
	case 'á', 'à', 'â', 'ä', 'ã', 'å', 'Á', 'À', 'Â', 'Ä', 'Ã', 'Å':
		return 'a'
	case 'é', 'è', 'ê', 'ë', 'É', 'È', 'Ê', 'Ë':
		return 'e'
	case 'í', 'ì', 'î', 'ï', 'Í', 'Ì', 'Î', 'Ï':
		return 'i'
	case 'ó', 'ò', 'ô', 'ö', 'õ', 'ø', 'Ó', 'Ò', 'Ô', 'Ö', 'Õ', 'Ø':
		return 'o'
	case 'ú', 'ù', 'û', 'ü', 'Ú', 'Ù', 'Û', 'Ü':
		return 'u'
	case 'ñ', 'Ñ':
		return 'n'
	case 'ç', 'Ç':
		return 'c'
	case 'ý', 'ÿ', 'Ý':
		return 'y'
	default:
		return r
	}
}
