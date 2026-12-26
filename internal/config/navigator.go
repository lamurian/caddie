package config

import (
	"fmt"
	"slices"
	"strings"
)

// Visa says whether the user needs an employer to sponsor a visa. An empty
// Sponsorship means the user has not said.
type Visa struct {
	Sponsorship string `yaml:"sponsorship" json:"sponsorship"`
	Notes       string `yaml:"notes" json:"notes"`
}

// Family holds private household needs. Like Contact it is never serialised
// with Preferences; callers add it explicitly when asked to.
type Family struct {
	RelocatingWith []string `yaml:"relocating_with" json:"relocating_with"`
	Needs          []Need   `yaml:"needs" json:"needs"`
	// MaxTravelPercent of 0 means no limit was stated.
	MaxTravelPercent int `yaml:"max_travel_percent" json:"max_travel_percent"`
}

// Need is something a job should offer the family.
type Need struct {
	Need       string `yaml:"need" json:"need"`
	Importance string `yaml:"importance" json:"importance"`
}

// Career says where the user wants to go.
type Career struct {
	Direction  string   `yaml:"direction" json:"direction"`
	WantMoreOf []string `yaml:"want_more_of" json:"want_more_of"`
	WantLessOf []string `yaml:"want_less_of" json:"want_less_of"`
}

// Importance values of a family need.
const (
	ImportanceRequired = "required"
	ImportanceHelpful  = "helpful"
)

var (
	sponsorships = []string{"required", "helpful", "not_needed"}
	importances  = []string{ImportanceRequired, ImportanceHelpful}
)

// Sponsorships lists the values visa.sponsorship accepts besides empty.
func Sponsorships() []string { return slices.Clone(sponsorships) }

func (p Preferences) checkNavigator() error {
	if s := p.Visa.Sponsorship; s != "" && !slices.Contains(sponsorships, s) {
		return fmt.Errorf("visa.sponsorship: %q is not one of %s", s, strings.Join(sponsorships, "|"))
	}
	if n := p.Family.MaxTravelPercent; n < 0 || n > 100 {
		return fmt.Errorf("family.max_travel_percent: must be from 0 to 100")
	}
	for i, n := range p.Family.Needs {
		if err := n.check(); err != nil {
			return fmt.Errorf("family.needs[%d].%w", i, err)
		}
	}
	return nil
}

func (n Need) check() error {
	if strings.TrimSpace(n.Need) == "" {
		return fmt.Errorf("need: must not be empty")
	}
	if !slices.Contains(importances, n.Importance) {
		return fmt.Errorf("importance: %q is not one of %s", n.Importance, strings.Join(importances, "|"))
	}
	return nil
}

// RemovedKeys lists the keys present in the file that no longer do
// anything. They are accepted so that an old preferences.yml still loads.
func (p Preferences) RemovedKeys() []string {
	var keys []string
	if !p.OldRanking.IsZero() {
		keys = append(keys, "ranking")
	}
	if !p.Roles.OldInclude.IsZero() {
		keys = append(keys, "roles.include")
	}
	if !p.Apply.OldRequireGate.IsZero() {
		keys = append(keys, "apply.require_gate")
	}
	return keys
}
