package paydata

import "strconv"

// jsonStat is the part of a JSON-stat 2.0 dataset that Eurostat's API
// returns and caddie reads: values are sparse, keyed by the cell's position
// in the row-major cube.
type jsonStat struct {
	ID        []string           `json:"id"`
	Size      []int              `json:"size"`
	Value     map[string]float64 `json:"value"`
	Status    map[string]string  `json:"status"`
	Dimension map[string]struct {
		Category struct {
			Index map[string]int `json:"index"`
		} `json:"category"`
	} `json:"dimension"`
}

// key returns the position of the cell that codes selects. A dimension that
// codes does not name must hold exactly one category.
func (s jsonStat) key(codes map[string]string) (string, bool) {
	if len(s.ID) != len(s.Size) {
		return "", false
	}
	pos := 0
	for i, dim := range s.ID {
		at := 0
		code, named := codes[dim]
		switch {
		case named:
			var ok bool
			if at, ok = s.Dimension[dim].Category.Index[code]; !ok {
				return "", false
			}
		case s.Size[i] != 1:
			return "", false
		}
		pos = pos*s.Size[i] + at
	}
	return strconv.Itoa(pos), true
}

// cell returns the selected value and its status flag.
func (s jsonStat) cell(codes map[string]string) (*float64, string) {
	k, ok := s.key(codes)
	if !ok {
		return nil, ""
	}
	v, ok := s.Value[k]
	if !ok {
		return nil, ""
	}
	return &v, s.Status[k]
}
