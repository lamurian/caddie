package paydata

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/lamurian/caddie/internal/source"
)

const (
	adzunaBase    = "https://api.adzuna.com/v1/api/jobs"
	adzunaPerPage = 50
	adzunaPages   = 3 // at most 150 adverts per query
)

// adzunaCurrency lists the countries Adzuna serves and their currencies.
var adzunaCurrency = map[string]string{
	"at": "EUR", "au": "AUD", "be": "EUR", "br": "BRL", "ca": "CAD", "ch": "CHF",
	"de": "EUR", "es": "EUR", "fr": "EUR", "gb": "GBP", "in": "INR", "it": "EUR",
	"mx": "MXN", "nl": "EUR", "nz": "NZD", "pl": "PLN", "sg": "SGD", "us": "USD",
	"za": "ZAR",
}

// Adzuna reads advertised salaries. ID and Key are the user's own API keys
// (CADDIE_ADZUNA_APP_ID and _APP_KEY).
type Adzuna struct {
	Client  source.Doer
	ID, Key string
	Now     func() time.Time // nil means time.Now
}

// Query selects adverts. Where is a free place name, used by Adverts only.
// Location is Adzuna's own hierarchy, largest first ("UK", "London"), used by
// Histogram only, which has no free place name.
type Query struct {
	Country  string // ISO 3166-1 alpha-2
	What     string // job title keywords
	Where    string
	Location []string
}

type adzunaAd struct {
	ID        string  `json:"id"`
	Min       float64 `json:"salary_min"`
	Max       float64 `json:"salary_max"`
	Predicted any     `json:"salary_is_predicted"` // 0, 1, "0" or "1"
}

// stated reports a salary the advertiser gave: Adzuna says it did not guess.
func (a adzunaAd) stated() bool { return fmt.Sprint(a.Predicted) == "0" }

// value is one salary per advert: the middle of its band, or its one end.
func (a adzunaAd) value() float64 {
	switch {
	case a.Min > 0 && a.Max > 0:
		return (a.Min + a.Max) / 2
	case a.Min > 0:
		return a.Min
	}
	return a.Max
}

// base starts a Figure and the request parameters shared by both endpoints.
func (a Adzuna) base(q Query) (Figure, url.Values, error) {
	if a.ID == "" || a.Key == "" {
		return Figure{}, nil, fmt.Errorf("%w: adzuna: set CADDIE_ADZUNA_APP_ID and CADDIE_ADZUNA_APP_KEY",
			ErrNotConfigured)
	}
	country := strings.ToLower(q.Country)
	currency, ok := adzunaCurrency[country]
	if !ok {
		return Figure{}, nil, fmt.Errorf("%w: adzuna does not serve country %q", ErrInput, q.Country)
	}
	if strings.TrimSpace(q.What) == "" {
		return Figure{}, nil, fmt.Errorf("%w: adzuna needs a job title", ErrInput)
	}
	params := url.Values{"app_id": {a.ID}, "app_key": {a.Key}, "what": {q.What}}
	return Figure{
		Retrieved: today(a.Now), Country: strings.ToUpper(country),
		Currency: currency, Period: "year", Basis: Unknown, Notes: []string{},
	}, params, nil
}

func (a Adzuna) get(ctx context.Context, country, path string, params url.Values, v any) error {
	u := fmt.Sprintf("%s/%s/%s?%s", adzunaBase, strings.ToLower(country), path, params.Encode())
	return getJSON(ctx, a.Client, u, v, a.ID, a.Key)
}

// Adverts summarises the salaries that current adverts state, up to
// adzunaPages pages. Predicted salaries are counted and left out.
func (a Adzuna) Adverts(ctx context.Context, q Query) (Figure, error) {
	f, params, err := a.base(q)
	if err != nil {
		return Figure{}, err
	}
	f.Source, f.URL = "Adzuna job adverts", "https://developer.adzuna.com/docs/search"
	f.Location = q.Where
	params.Set("results_per_page", fmt.Sprint(adzunaPerPage))
	if q.Where != "" {
		params.Set("where", q.Where)
	}
	ads, err := a.search(ctx, q.Country, params)
	if err != nil {
		return Figure{}, err
	}
	var values []float64
	predicted := 0
	for _, ad := range ads {
		switch {
		case ad.value() <= 0:
		case ad.stated():
			values = append(values, ad.value())
		default:
			predicted++
		}
	}
	if len(values) == 0 {
		return Figure{}, fmt.Errorf("%w: adzuna: %d adverts, none states a salary (%d estimated ones left out)",
			ErrNoData, len(ads), predicted)
	}
	f.Notes = append(f.Notes,
		fmt.Sprintf("%d adverts read; %d with salaries estimated by Adzuna left out", len(ads), predicted),
		"one value per advert: the middle of its stated salary band",
		"Adzuna does not say whether a salary is gross or net")
	f.summarise(values)
	return f, nil
}

// search reads result pages until one is short, dropping repeated adverts.
func (a Adzuna) search(ctx context.Context, country string, params url.Values) ([]adzunaAd, error) {
	var ads []adzunaAd
	seen := map[string]bool{}
	for page := 1; page <= adzunaPages; page++ {
		var resp struct {
			Results []adzunaAd `json:"results"`
		}
		if err := a.get(ctx, country, fmt.Sprintf("search/%d", page), params, &resp); err != nil {
			return nil, err
		}
		for _, ad := range resp.Results {
			if ad.ID == "" || !seen[ad.ID] {
				seen[ad.ID] = true
				ads = append(ads, ad)
			}
		}
		if len(resp.Results) < adzunaPerPage {
			break
		}
	}
	return ads, nil
}
