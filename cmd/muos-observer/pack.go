package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/muxzip"
)

func cmdPackMuxzip(args []string) error {
	fs := flag.NewFlagSet("pack-muxzip", flag.ContinueOnError)
	cfgPath := fs.String("config", "", "optional config.yaml path to read push token for -device")
	deviceID := fs.String("device", "", "device id from -config (used with -base-url or -url)")
	baseURL := fs.String("base-url", "", "public reverse-proxy base URL (e.g. https://muos.example.com) combined with -device")
	ingestURL := fs.String("url", "", "full ingest URL (e.g. https://muos.example.com/api/v1/ingest/rg40xxh)")
	token := fs.String("token", "", "per-device 32+ char Bearer token")
	tokenFile := fs.String("token-file", "", "path to file containing per-device Bearer token")
	site := fs.String("site", "", "optional static site override (leave empty to use server site_by_gateway)")
	interval := fs.Int("interval", 30, "push interval in seconds")
	detailEvery := fs.Int("detail-every", 4, "send detail.json every N pushes")
	prefix := fs.String("prefix", "init", "top-level archive directory (muOS Archive Manager shortcut is 'init')")
	target := fs.String("target", muxzip.TargetAndromeda, "muOS layout: andromeda (2606) or supernova (2612)")
	outPath := fs.String("out", "muos-observer-push.muxzip", "output .muxzip file path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	targetName := strings.ToLower(strings.TrimSpace(*target))
	if targetName != muxzip.TargetAndromeda && targetName != muxzip.TargetSupernova {
		return fmt.Errorf("invalid -target %q", *target)
	}
	prefixExplicit := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "prefix" {
			prefixExplicit = true
		}
	})
	if targetName == muxzip.TargetSupernova && prefixExplicit {
		return errors.New("-prefix cannot be used with -target supernova")
	}
	prefixValue := *prefix
	if targetName == muxzip.TargetSupernova {
		prefixValue = ""
	}

	resolvedURL := strings.TrimSpace(*ingestURL)
	resolvedToken := strings.TrimSpace(*token)

	if *cfgPath != "" {
		if strings.TrimSpace(*deviceID) == "" {
			return errors.New("-device is required when using -config")
		}
		cfg, err := config.Load(*cfgPath)
		if err != nil {
			return err
		}
		var found *config.DeviceConfig
		for i := range cfg.Devices {
			if cfg.Devices[i].ID == *deviceID {
				found = &cfg.Devices[i]
				break
			}
		}
		if found == nil {
			return fmt.Errorf("device %q not found in %s", *deviceID, *cfgPath)
		}
		if resolvedToken == "" {
			tok, err := found.Push.ResolveToken()
			if err != nil {
				return err
			}
			resolvedToken = tok
		}
		if resolvedURL == "" && strings.TrimSpace(*baseURL) != "" {
			resolvedURL = strings.TrimRight(strings.TrimSpace(*baseURL), "/") + "/api/v1/ingest/" + found.ID
		}
	}

	if resolvedToken == "" && strings.TrimSpace(*tokenFile) != "" {
		raw, err := os.ReadFile(strings.TrimSpace(*tokenFile))
		if err != nil {
			return fmt.Errorf("read -token-file: %w", err)
		}
		resolvedToken = strings.TrimSpace(string(raw))
	}

	if resolvedURL == "" {
		return errors.New("-url (or -config + -device + -base-url) is required")
	}
	if resolvedToken == "" {
		return errors.New("-token, -token-file, or -config + -device is required")
	}

	err := muxzip.WriteFile(*outPath, muxzip.Options{
		IngestURL:    resolvedURL,
		Token:        resolvedToken,
		Site:         *site,
		PushInterval: *interval,
		DetailEvery:  *detailEvery,
		Target:       targetName,
		Prefix:       prefixValue,
	})
	if err != nil {
		return err
	}

	if targetName == muxzip.TargetSupernova {
		prefixValue = muxzip.SupernovaPrefix
	}
	fmt.Printf("Created %s (mode 0600, prefix %q).\n", *outPath, prefixValue)
	if strings.Trim(strings.TrimSpace(prefixValue), "/") == "init" {
		fmt.Println("For muOS 2606. Do not install an init archive on 2612; rebuild with -target supernova.")
	}
	fmt.Println("Install on muOS: copy to /ARCHIVE on your SD card, then run Applications -> Archive Manager.")
	fmt.Println("Keep this file private: it contains your device Bearer token.")
	return nil
}
