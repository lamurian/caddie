package harness

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"go.yaml.in/yaml/v3"
)

// Where the check's files lie in the repository.
const (
	expectedFile = "docs/harness-check/expected.yml"
	promptDir    = "docs/harness-check/prompts"
)

// Scenario is one fixed prompt and what a run of it must show. An absent
// key is not checked.
type Scenario struct {
	ID      string     `yaml:"id"` // also the prompt's file name
	Require []string   `yaml:"require"`
	Forbid  []string   `yaml:"forbid"` // "cmd sub [--flag]"
	Order   [][]string `yaml:"order"`

	Availability []string `yaml:"availability"` // any one of these
	Verdict      []string `yaml:"verdict"`
	Rule         []string `yaml:"rule"`
	NextRound    []string `yaml:"next_round"`
	Acceptance   []string `yaml:"acceptance"`

	Figures []string `yaml:"figures"` // each must be among the run's
	Stages  []string `yaml:"stages"`  // exactly these, in order
	Due     []string `yaml:"due"`     // exactly these
	Answers []string `yaml:"answers"` // each key must have been stored
	Drafts  []string `yaml:"drafts"`  // kinds that must exist
}

var scenarioID = regexp.MustCompile(`^[a-z0-9-]+$`)

// LoadExpected reads the scenarios of the repository at repo, in the order
// they are run.
func LoadExpected(repo string) ([]Scenario, error) {
	path := filepath.Join(repo, expectedFile)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file struct {
		Scenarios []Scenario `yaml:"scenarios"`
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	seen := map[string]bool{}
	for _, s := range file.Scenarios {
		if !scenarioID.MatchString(s.ID) || seen[s.ID] {
			return nil, fmt.Errorf("%s: scenario id %q is empty, repeated or not [a-z0-9-]+", path, s.ID)
		}
		seen[s.ID] = true
	}
	if len(seen) == 0 {
		return nil, fmt.Errorf("%s: no scenarios", path)
	}
	return file.Scenarios, nil
}

// Prompt is the fixed prompt of a scenario.
func Prompt(repo, id string) (string, error) {
	data, err := os.ReadFile(filepath.Join(repo, promptDir, id+".txt"))
	return string(data), err
}
