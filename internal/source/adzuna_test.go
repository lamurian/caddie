package source

import (
	"encoding/json"
	"testing"
)

func TestAdzunaPredictedFlagAsStringOrNumber(t *testing.T) {
	tests := []struct {
		name, flag string
		wantMin    int
	}{
		{"string stated", `"0"`, 60000},
		{"string predicted", `"1"`, 0},
		{"number stated", `0`, 60000},
		{"number predicted", `1`, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var resp adzunaResponse
			body := `{"results":[{"id":"1","salary_min":60000,"salary_is_predicted":` + tt.flag + `}]}`
			if err := json.Unmarshal([]byte(body), &resp); err != nil {
				t.Fatal(err)
			}
			jobs := (&adzuna{}).jobs("nl", resp)
			if len(jobs) != 1 || jobs[0].SalaryMin != tt.wantMin {
				t.Errorf("got %+v, want SalaryMin %d", jobs, tt.wantMin)
			}
		})
	}
}
