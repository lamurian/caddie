package setup

import (
	"errors"
	"reflect"
	"testing"

	"github.com/lamurian/caddie/internal/config"
)

func TestNavigatorAnswers(t *testing.T) {
	v, err := FromJSON(Questions(portals), map[string]any{
		"about.name": "M", "about.summary": "S",
		"visa.sponsorship":       "helpful",
		"family.relocating_with": []any{"partner"}, "family.needs": "partner can work",
		"family.max_travel_percent": float64(20), "career.direction": "Lead programmes",
		"career.want_more_of": "mentoring, strategy",
	})
	if err != nil {
		t.Fatal(err)
	}
	p := parsedPrefs(t, v)
	family := config.Family{
		RelocatingWith:   []string{"partner"},
		Needs:            []config.Need{{Need: "partner can work", Importance: config.ImportanceRequired}},
		MaxTravelPercent: 20,
	}
	if p.Visa.Sponsorship != "helpful" || !reflect.DeepEqual(p.Family, family) ||
		p.Career.Direction != "Lead programmes" || len(p.Career.WantMoreOf) != 2 {
		t.Errorf("visa %+v family %+v career %+v", p.Visa, p.Family, p.Career)
	}
}

func TestNavigatorAnswersAreOptional(t *testing.T) {
	v, err := FromJSON(Questions(portals), map[string]any{"about.name": "M", "about.summary": "S"})
	if err != nil {
		t.Fatal(err)
	}
	p := parsedPrefs(t, v)
	if p.Visa.Sponsorship != "" || len(p.Family.Needs) != 0 || p.Family.MaxTravelPercent != 0 ||
		p.Career.Direction != "" {
		t.Errorf("visa %+v family %+v career %+v", p.Visa, p.Family, p.Career)
	}
}

func TestNavigatorBadAnswers(t *testing.T) {
	for id, bad := range map[string]any{
		"visa.sponsorship": "maybe", "family.max_travel_percent": float64(101),
	} {
		_, err := FromJSON(Questions(portals), map[string]any{id: bad})
		if !errors.Is(err, ErrAnswer) {
			t.Errorf("%s %v: got %v", id, bad, err)
		}
	}
}

func parsedPrefs(t *testing.T, v Values) config.Preferences {
	t.Helper()
	data, err := Preferences(v)
	if err != nil {
		t.Fatal(err)
	}
	p, err := config.ParsePreferences("p.yml", data)
	if err != nil {
		t.Fatalf("%v\n%s", err, data)
	}
	return p
}
