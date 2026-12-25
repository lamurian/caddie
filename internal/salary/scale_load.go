package salary

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"go.yaml.in/yaml/v3"
)

var scaleID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Load reads and validates <dir>/<id>.yml, with its stations file if it names
// one.
func Load(dir, id string) (*Scale, error) {
	if !scaleID.MatchString(id) {
		return nil, fmt.Errorf("%w: %q is not a scale name", ErrNoScale, id)
	}
	s := &Scale{}
	if err := decode(filepath.Join(dir, id+".yml"), s); err != nil {
		return nil, err
	}
	s.ID = id
	if err := loadStations(dir, s.PostAdjustment); err != nil {
		return nil, fmt.Errorf("%s: %w", id, err)
	}
	if err := s.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", id, err)
	}
	return s, nil
}

// decode reads one YAML file and rejects unknown keys.
func decode(path string, into any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %s", ErrNoScale, path)
	}
	if err != nil {
		return fmt.Errorf("read pay scale: %w", err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(into); err != nil {
		return fmt.Errorf("%w: %s: %w", ErrBadScale, path, err)
	}
	return nil
}

func loadStations(dir string, pa *PostAdjustment) error {
	if pa == nil || pa.StationsFile == "" {
		return nil
	}
	if len(pa.Stations) > 0 {
		return bad("post_adjustment has both stations and stations_file")
	}
	if pa.StationsFile != filepath.Base(pa.StationsFile) {
		return bad("stations_file must be a file name beside the scale")
	}
	var file struct {
		Stations map[string]float64 `yaml:"stations"`
	}
	if err := decode(filepath.Join(dir, pa.StationsFile), &file); err != nil {
		if errors.Is(err, ErrNoScale) {
			return bad("stations_file %s is missing", pa.StationsFile)
		}
		return err
	}
	pa.Stations = file.Stations
	return nil
}

func bad(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrBadScale, fmt.Sprintf(format, args...))
}
