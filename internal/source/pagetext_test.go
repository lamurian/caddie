package source

import (
	"context"
	"testing"
)

func TestPageText(t *testing.T) {
	doc := `<html><head><title>T</title></head><body><form><div><span>This job</span> is <b>closed</b></div></form>` +
		`<script>var a = "script"</script><nav>nav</nav><aside>aside</aside><template>template</template>` +
		`<div hidden>hidden</div><p style="display: none">none</p><dialog>dialog</dialog><p>a<br>b</p></body></html>`
	if got, want := PageText(doc), "This job is closed\na\nb"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestGrade(t *testing.T) {
	cases := map[string]string{
		"Programme Management Officer, P3":   "P-3",
		"Director (D-2)":                     "D-2",
		"National Officer - NOB":             "NO-B",
		"Assistant, G5, Geneva":              "G-5",
		"Economist, P-4 / 260862":            "P-4",
		"Head, G7 Engagement":                "",
		"Engineer, 5G networks":              "",
		"P2P Platform Lead":                  "",
		"Senior Data Scientist":              "",
		"Officer, Fictional Affairs (FS-6) ": "FS-6",
		"Fictional Officer (P 3)":            "P-3",
		"National Officer, NO C":             "NO-C",
		"Head, G 7 Engagement":               "",
	}
	for title, want := range cases {
		if got := TitleGrade(title); got != want {
			t.Errorf("TitleGrade(%q) = %q, want %q", title, got, want)
		}
	}
}

func TestEmploymentType(t *testing.T) {
	url := "https://a.example/j"
	for in, want := range map[string]string{
		`"FULL_TIME"`: "full-time", `["CONTRACTOR","PART_TIME"]`: "contractor, part-time",
		`"OTHER"`: "", `"Fixed-term, 2 years"`: "Fixed-term, 2 years", `null`: "",
	} {
		doc := `<script type="application/ld+json">{"@type":"JobPosting","title":"X","employmentType":` +
			in + `}</script>`
		d := pageDetail(doc)
		if d.Job.Contract != want {
			t.Errorf("%s: %q, want %q", in, d.Job.Contract, want)
		}
	}
	d, err := Fetch(context.Background(), newFake(t, map[string]string{url: "page-jsonld.html"}), url)
	if err != nil || d.ValidThrough == "" || d.Text == "" {
		t.Errorf("%+v, %v", d, err)
	}
	if _, err := Fetch(context.Background(), newFake(t, nil), url); Status(err) != 404 {
		t.Errorf("status of %v", err)
	}
}
