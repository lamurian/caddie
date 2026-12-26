package scales

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/lamurian/caddie/internal/salary"
)

// ErrNoRecipe means no recipe of that name exists.
var ErrNoRecipe = errors.New("no pay scale recipe")

// The formats a recipe can name.
const (
	formatICSC      = "icsc"
	formatWorldBank = "world-bank"
	formatADB       = "adb"
)

// Recipe is one pay-scales/sources/<id>.yml: what the fetched file takes
// over as it stands, and how to read the official document. It holds no
// figure of a scale.
type Recipe struct {
	salary.Scale `yaml:",inline"`
	Fetch        *Fetch `yaml:"fetch"`
}

// Fetch says where the documents are and what they must hold.
type Fetch struct {
	Format string `yaml:"format"`
	// URL is the document, where no index page lists the newest one.
	URL string `yaml:"url"`
	// Index is the official page that lists the newest document.
	Index string `yaml:"index"`
	// File is the name of the document on the index, without "-<year>.pdf".
	File string `yaml:"file"`
	// Country names the rows to read of a table of many countries.
	Country string `yaml:"country"`
	// Title, Unit and States are words the document must hold.
	Title  string `yaml:"title"`
	Unit   string `yaml:"unit"`
	States string `yaml:"states"`
	// Grades are the grades expected, lowest first: no other may appear.
	Grades []string `yaml:"grades"`
	// Steps bounds the number of steps of a grade.
	Steps          Count  `yaml:"steps"`
	PostAdjustment *Table `yaml:"post_adjustment"`
	DutyStations   *Table `yaml:"duty_stations"`
}

// Table is a further document of a scale, with the number of entries that is
// plausible.
type Table struct {
	Index string `yaml:"index"`
	URL   string `yaml:"url"`
	Count Count  `yaml:"count"`
}

// Count is a plausible number, both ends included.
type Count struct {
	Min int `yaml:"min"`
	Max int `yaml:"max"`
}

func (c Count) check(n int, what string) error {
	if n < c.Min || n > c.Max {
		return unexpected("%d %s; expected %d to %d", n, what, c.Min, c.Max)
	}
	return nil
}

// IDs lists the recipes in dir, sorted.
func IDs(dir string) ([]string, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.yml"))
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(paths))
	for _, p := range paths {
		ids = append(ids, strings.TrimSuffix(filepath.Base(p), ".yml"))
	}
	slices.Sort(ids)
	return ids, nil
}

// load reads one recipe and refuses unknown keys.
func load(dir, id string) (Recipe, error) {
	ids, err := IDs(dir)
	if err != nil {
		return Recipe{}, err
	}
	if !slices.Contains(ids, id) {
		return Recipe{}, fmt.Errorf("%w %q; there are: %s", ErrNoRecipe, id, strings.Join(ids, ", "))
	}
	data, err := os.ReadFile(filepath.Join(dir, id+".yml"))
	if err != nil {
		return Recipe{}, fmt.Errorf("read recipe: %w", err)
	}
	var r Recipe
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&r); err != nil {
		return r, fmt.Errorf("%w: recipe %s: %w", salary.ErrBadScale, id, err)
	}
	r.ID = id
	if err := r.check(); err != nil {
		return r, fmt.Errorf("%w: recipe %s: %w", salary.ErrBadScale, id, err)
	}
	return r, nil
}

func (r Recipe) check() error {
	switch {
	case r.Name == "":
		return errors.New("name is required")
	case r.Status == salary.StatusUnavailable:
		return nil
	case r.Fetch == nil:
		return errors.New("fetch is required")
	case len(r.Grades) > 0:
		return errors.New("a recipe must not hold figures")
	case len(r.Fetch.Grades) == 0:
		return errors.New("fetch.grades is required")
	case formats[r.Fetch.Format] == nil:
		return fmt.Errorf("unknown fetch.format %q", r.Fetch.Format)
	case r.Fetch.Format == formatICSC:
		return r.checkTables()
	}
	return nil
}

func (r Recipe) checkTables() error {
	pa := r.PostAdjustment
	if r.Fetch.PostAdjustment == nil || r.Fetch.DutyStations == nil || pa == nil ||
		pa.StationsFile == "" || pa.DutyStationsFile == "" {
		return errors.New("the icsc format needs post_adjustment and duty stations")
	}
	for _, name := range []string{pa.StationsFile, pa.DutyStationsFile} {
		if name != filepath.Base(name) {
			return fmt.Errorf("%q must be a file name", name)
		}
	}
	return nil
}
