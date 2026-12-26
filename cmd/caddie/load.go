package main

import (
	"github.com/lamurian/caddie/internal/config"
	"github.com/lamurian/caddie/internal/workspace"
)

// loadWorkspace loads the settings, the workspace layout and preferences.
func loadWorkspace(e env) (config.Config, workspace.Layout, config.Preferences, error) {
	cfg, layout, err := loadLayout(e)
	if err != nil {
		return cfg, layout, config.Preferences{}, err
	}
	prefs, err := config.LoadPreferences(layout.Preferences)
	return cfg, layout, prefs, err
}

// loadLayout loads the settings and the workspace layout only.
func loadLayout(e env) (config.Config, workspace.Layout, error) {
	cfg, err := config.Load(e.dotenv, e.lookup)
	if err != nil {
		return cfg, workspace.Layout{}, err
	}
	return cfg, workspace.New(cfg), nil
}
