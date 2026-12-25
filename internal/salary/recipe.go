package salary

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

// errNotFetched marks a scale that has a recipe and no downloaded figures.
var errNotFetched = errors.New("pay scale not downloaded")

// fetchCommand is what downloads a scale.
func fetchCommand(id string) string { return "caddie scales fetch " + id }

func notFetched(id string) string {
	return "the official scale for this employer is known but not downloaded, run `" + fetchCommand(id) + "`"
}

// LoadRecipe reads what a recipe says about its scale; how to fetch it is
// read by internal/scales. A recipe of an unavailable scale is the whole
// scale: there are no figures to download.
func LoadRecipe(dir, id string) (*Scale, error) {
	if !scaleID.MatchString(id) {
		return nil, fmt.Errorf("%w: %q is not a scale name", ErrNoScale, id)
	}
	path := filepath.Join(dir, id+".yml")
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", ErrNoScale, path)
	}
	if err != nil {
		return nil, fmt.Errorf("read pay scale recipe: %w", err)
	}
	s := &Scale{}
	if err := yaml.Unmarshal(data, s); err != nil {
		return nil, fmt.Errorf("%w: %s: %w", ErrBadScale, path, err)
	}
	s.ID = id
	if s.Name == "" {
		return nil, bad("%s: name is required", id)
	}
	if s.Status == StatusUnavailable {
		if err := s.validate(); err != nil {
			return nil, fmt.Errorf("%s: %w", id, err)
		}
	}
	return s, nil
}

// resolve is the scale a portal names: from its recipe when nothing is
// published, else from the downloaded file. With errNotFetched the returned
// scale is the recipe's, for its name.
func resolve(recipeDir, fetchedDir, id string) (*Scale, error) {
	recipe, noRecipe := LoadRecipe(recipeDir, id)
	switch {
	case noRecipe != nil && !errors.Is(noRecipe, ErrNoScale):
		return nil, noRecipe
	case noRecipe == nil && recipe.Status == StatusUnavailable:
		return recipe, nil
	}
	s, err := Load(fetchedDir, id)
	if errors.Is(err, ErrNoScale) && noRecipe == nil {
		return recipe, errNotFetched
	}
	return s, err
}
