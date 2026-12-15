// Package catalog defines the shared workbench taxonomy without database dependencies.
package catalog

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed scene-categories.json
var manifestJSON []byte

type Category struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Tone        string `json:"tone"`
	SortOrder   int    `json:"sortOrder"`
}

type Asset struct {
	Name     string `json:"name"`
	Category string `json:"category"`
}

type Manifest struct {
	Categories []Category        `json:"categories"`
	Legacy     map[string]string `json:"legacy"`
	Assets     []Asset           `json:"assets"`
}

// Load parses reviewed, versioned data. Invalid bundled data must stop migration.
func Load() (Manifest, error) {
	var manifest Manifest
	err := json.Unmarshal(manifestJSON, &manifest)
	return manifest, err
}

func normalizeName(name string) string {
	name = strings.Join(strings.Fields(strings.ToLower(name)), "")
	return strings.TrimSuffix(name, "skill")
}

// Classify uses reviewed exact names, not platform words or prompt contents.
// An unknown name deliberately returns empty for manual classification.
func (m Manifest) Classify(name string) string {
	for _, asset := range m.Assets {
		if normalizeName(asset.Name) == normalizeName(name) {
			return asset.Category
		}
	}
	return ""
}
