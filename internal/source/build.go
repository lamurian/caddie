package source

import (
	"github.com/lamurian/caddie/internal/config"
)

// Keys are the credentials a source may need, read from .env.
type Keys struct {
	AdzunaAppID, AdzunaAppKey string
}

// Build returns the sources enabled in preferences.yml: the boards in Names
// order, then the portals, which are the configs loaded for sources.portals
// in that order. A disabled or unconfigured source is not an error: it is
// skipped and explained in notices.
func Build(prefs config.Sources, keys Keys, c Doer, portals []Portal) ([]Source, []string) {
	var srcs []Source
	var notices []string
	add := func(s Source, skip string) {
		if skip != "" {
			notices = append(notices, s.Name()+": skipped: "+skip)
			return
		}
		srcs = append(srcs, s)
	}
	add(&adzuna{client: c, keys: keys, countries: prefs.Adzuna.Countries}, adzunaSkip(prefs.Adzuna, keys))
	add(&remotive{client: c}, toggleSkip(prefs.Remotive.Enabled))
	add(&arbeitnow{client: c}, toggleSkip(prefs.Arbeitnow.Enabled))
	add(&greenhouse{client: c, boards: prefs.GreenhouseBoards},
		listSkip(prefs.GreenhouseBoards, "sources.greenhouse_boards"))
	add(&lever{client: c, boards: prefs.LeverBoards}, listSkip(prefs.LeverBoards, "sources.lever_boards"))
	ps, pn := portalSources(portals, c)
	return append(srcs, ps...), append(notices, pn...)
}

func adzunaSkip(a config.Adzuna, k Keys) string {
	switch {
	case !a.Enabled:
		return "disabled in preferences.yml"
	case k.AdzunaAppID == "" || k.AdzunaAppKey == "":
		return "CADDIE_ADZUNA_APP_ID and CADDIE_ADZUNA_APP_KEY are not set in .env"
	case len(a.Countries) == 0:
		return "sources.adzuna.countries is empty in preferences.yml"
	}
	return ""
}

func toggleSkip(enabled bool) string {
	if enabled {
		return ""
	}
	return "disabled in preferences.yml"
}

func listSkip(list []string, key string) string {
	if len(list) > 0 {
		return ""
	}
	return key + " is empty in preferences.yml"
}
