package setup

import "github.com/lamurian/caddie/internal/config"

// navigatorQuestions are the optional visa, family and career questions
// (PRD §12.7). Every one may be left empty.
func navigatorQuestions() []Question {
	p := func(id, prompt string, k Kind) Question {
		return Question{ID: id, File: FilePreferences, Prompt: prompt, Kind: k}
	}
	sponsorship := p("visa.sponsorship", "Do you need an employer to sponsor a visa? (empty: skip)", KindChoice)
	sponsorship.Options = config.Sponsorships()
	travel := p("family.max_travel_percent", "Most travel you can accept, percent of working time (0: not stated)", KindInt)
	travel.Default, travel.Max = "0", 100
	return []Question{
		sponsorship,
		p("family.relocating_with", "Who would move with you, if anyone (kept private; empty: skip)", KindList),
		p("family.needs", "What a job must offer for your family or home life (kept private; empty: skip)", KindList),
		travel,
		p("career.direction", "Where you want your career to go, in one sentence (empty: skip)", KindText),
		p("career.want_more_of", "Work you want to do more of (empty: skip)", KindList),
	}
}
