package gamematch

import (
	"reflect"
	"testing"
)

func TestCleanTitleAndKeys(t *testing.T) {
	cases := []struct {
		in      string
		primary string
		keys    []string
	}{
		{
			in:      "Legend of Zelda, The - A Link to the Past (USA).sfc",
			primary: "the legend of zelda a link to the past",
			keys:    []string{"the legend of zelda a link to the past", "legend of zelda a link to the past"},
		},
		{
			in:      "The Legend of Zelda: A Link to the Past",
			primary: "the legend of zelda a link to the past",
			keys:    []string{"the legend of zelda a link to the past", "legend of zelda a link to the past"},
		},
		{
			in:      "Pokémon Emerald Version (USA, Europe).gba",
			primary: "pokemon emerald version",
			keys:    []string{"pokemon emerald version"},
		},
		{
			in:      "Castlevania: Symphony of the Night (USA) (Track 1) [!].chd",
			primary: "castlevania symphony of the night",
			keys:    []string{"castlevania symphony of the night"},
		},
		{
			in:      "Simpsons, The: Hit & Run",
			primary: "the simpsons hit and run",
			keys:    []string{"the simpsons hit and run", "simpsons hit and run"},
		},
		{
			in:      "Super Mario Bros. 3 (USA) (Rev 1).nes",
			primary: "super mario bros 3",
			keys:    []string{"super mario bros 3"},
		},
		{
			in:      "Zelda: Link's Awakening DX (USA, Europe).gbc",
			primary: "zelda links awakening dx",
			keys:    []string{"zelda links awakening dx"},
		},
		{
			in:      "Chrono Trigger [Subset - Bonus].sfc",
			primary: "chrono trigger",
			keys:    []string{"chrono trigger"},
		},
	}

	for _, tc := range cases {
		if got := CleanTitle(tc.in); got != tc.primary {
			t.Errorf("CleanTitle(%q) = %q, want %q", tc.in, got, tc.primary)
		}
		if got := TitleKeys(tc.in); !reflect.DeepEqual(got, tc.keys) {
			t.Errorf("TitleKeys(%q) = %#v, want %#v", tc.in, got, tc.keys)
		}
	}
}

func TestSubsetDetection(t *testing.T) {
	if !IsSubsetOrHack("Chrono Trigger [Subset - Multiworld]") {
		t.Fatal("expected subset tag to be detected")
	}
	if !IsSubsetOrHack("~Hack~ Super Metroid Redesign") {
		t.Fatal("expected hack tag to be detected")
	}
	if IsSubsetOrHack("Metroid Fusion") {
		t.Fatal("normal game should not be flagged as subset/hack")
	}
}

func TestRAConsoleIDs(t *testing.T) {
	if got := RAConsoleIDs("Nintendo Game Boy Advance", "gba/metroid.gba"); !reflect.DeepEqual(got, []int{5}) {
		t.Fatalf("expected [5], got %v", got)
	}
	if got := RAConsoleIDs("UNKNOWN", "fc/battletoads (usa).nes"); !reflect.DeepEqual(got, []int{7}) {
		t.Fatalf("expected [7] from legacy prefix, got %v", got)
	}
	if got := RAConsoleIDs("PICO-8", "pico8/celeste.p8"); len(got) != 0 {
		t.Fatalf("expected empty for PICO-8, got %v", got)
	}
	if got := MUOSSystemForRAConsole(12); got != "Sony PlayStation" {
		t.Fatalf("expected Sony PlayStation for console 12, got %q", got)
	}
}

func TestROMStem(t *testing.T) {
	if got := ROMStem("/mnt/sdcard/ROMS/GBA/Metroid Fusion (USA).gba"); got != "Metroid Fusion (USA)" {
		t.Fatalf("unexpected ROMStem: %q", got)
	}
	if got := ROMStem("v1.0/Game 2.0.zip"); got != "Game 2.0" {
		t.Fatalf("expected version number preserved, got %q", got)
	}
}
