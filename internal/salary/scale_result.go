package salary

import "time"

// Query asks a scale about one post.
type Query struct {
	Grade string
	// Station is the duty station as the posting words it; may be empty.
	Station string
	// Contract is the kind of contract, such as "consultancy"; may be empty.
	Contract string
	// Title is the job title, read for the kind of post; may be empty.
	Title string
	// Country (ISO 3166-1 alpha-2) places the duty station where Station
	// does not settle it; may be empty.
	Country string
	// Today dates the staleness warnings; zero gives none.
	Today time.Time
}

// Point is one figure of a grade. Amount is in the scale's basis; Gross is set
// on net scales that publish it; TakeHome is net base plus post adjustment.
type Point struct {
	Step     int     `json:"step,omitempty"`
	Amount   float64 `json:"amount"`
	Gross    float64 `json:"gross,omitempty"`
	TakeHome float64 `json:"take_home,omitempty"`
}

// Adjustment is the post adjustment used, or why there is none.
type Adjustment struct {
	Known      bool     `json:"known"`
	Station    string   `json:"station,omitempty"`
	Multiplier *float64 `json:"multiplier,omitempty"`
	Note       string   `json:"note,omitempty"`
}

// Ref is a document the figures come from.
type Ref struct {
	Kind      string `json:"kind"`
	URL       string `json:"url"`
	Effective string `json:"effective,omitempty"`
	Circular  string `json:"circular,omitempty"`
}

// Result is what a scale says about a grade. It holds no mean or median: a pay
// scale has none (ADR 0036). Midpoint is only what a range scale prints.
type Result struct {
	Scale    string `json:"scale"`
	Name     string `json:"name"`
	Status   string `json:"status"`
	Grade    string `json:"grade"`
	Basis    string `json:"basis,omitempty"`
	Currency string `json:"currency,omitempty"`
	Period   string `json:"period,omitempty"`
	First    *Point `json:"first,omitempty"`
	Last     *Point `json:"last,omitempty"`
	// Entry is the usual entry step; nil when the scale does not say.
	Entry          *Point      `json:"entry,omitempty"`
	EntryRule      *EntryStep  `json:"entry_rule,omitempty"`
	Midpoint       *Point      `json:"midpoint,omitempty"`
	PostAdjustment *Adjustment `json:"post_adjustment,omitempty"`
	Sources        []Ref       `json:"sources"`
	// Conditional says what the figures depend on when the duty station does
	// not settle it.
	Conditional string   `json:"conditional,omitempty"`
	Note        string   `json:"note,omitempty"`
	Warnings    []string `json:"warnings,omitempty"`
}
