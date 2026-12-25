package source

import (
	"fmt"
	"regexp"
)

// scaleName is a recipe name of pay-scales/sources/ without .yml.
var scaleName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func (p Portal) checkPayScales() *problem {
	for _, name := range p.PayScales {
		if !scaleName.MatchString(name) {
			return &problem{"pay_scales", fmt.Sprintf("%q is not a pay scale name", name)}
		}
	}
	return nil
}
