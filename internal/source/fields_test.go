package source

import "testing"

func TestLabelGrade(t *testing.T) {
	for value, want := range map[string]string{
		"TI1": "TI1", "TI 1/2": "TI1/TI2", "TI1 / TI2": "TI1/TI2", "TI1-TI2": "TI1/TI2", "M2": "M2",
		"TL8": "TL8", "P4": "P-4", "P-3/4": "P-3/P-4", "P-3 or P-4": "P-3/P-4", "D2": "D-2", "G5": "G-5",
		"NOB": "NO-B", "NO-B/C": "NO-B/NO-C", "FS-6": "FS-6", "I-1": "I-1", "CON": "CON",
		"GF": "GF", "GF-GG": "GF/GG", "EC2": "EC2", "E3": "E3", "Grade P-2": "P-2",
		"P4 - 5 years": "P-4", "Senior": "", "General": "", "No grade": "", "": "",
	} {
		if got := LabelGrade(value); got != want {
			t.Errorf("LabelGrade(%q) = %q, want %q", value, got, want)
		}
	}
	for title, want := range map[string]string{
		"Officer, P3": "P-3", "Officer (P3/P4)": "P-3/P-4", "Head, G7 Engagement": "", "Officer": "",
	} {
		if got := TitleGrade(title); got != want {
			t.Errorf("TitleGrade(%q) = %q, want %q", title, got, want)
		}
	}
}

// A numeric closing date counts only when the page says its order.
func TestLabelledDate(t *testing.T) {
	for value, want := range map[string]string{
		"12/29/2026 (MM/DD/YYYY) at 11:59pm UTC": "2026-12-29",
		"05/01/2027 (DD/MM/YYYY)":                "2027-01-05",
		"13/29/2026 (MM/DD/YYYY)":                "",
		"05/01/2027":                             "",
		"Monday, January 4, 2027 11:59 p.m.":     "2027-01-04",
		"10-Jan-2027":                            "2027-01-10",
	} {
		if got := labelledDate(value); got != want {
			t.Errorf("labelledDate(%q) = %q, want %q", value, got, want)
		}
	}
}

// Only rows and "Label: value" lines are read; a header row is not one.
func TestFillLabelled(t *testing.T) {
	j := Job{Location: "Geneva", Contract: "full-time"}
	fillLabelled(&j, `<table><tr><th>Level</th><th>Location</th></tr></table>`+
		`<dl><dt>Grade</dt><dd>P4</dd></dl><p>Duty Station: Rome</p>`+
		`<p>Contract type: Temporary</p>`, `<p>Level: Senior</p>`)
	want := Job{Location: "Geneva", Grade: "P-4", Contract: "Temporary"}
	if j != want {
		t.Errorf("job = %+v", j)
	}
	j = Job{}
	fillLabelled(&j, `<p>Our team is growing. We offer a permanent team spirit.</p>`, "")
	if j != (Job{}) {
		t.Errorf("nothing is stated, got %+v", j)
	}
}

// The headquarters city is added only when the text places it there.
func TestExpandHeadquarters(t *testing.T) {
	p := Portal{Headquarters: "Manila, Philippines"}
	said := "You will be based at our Headquarters in Manila."
	for _, c := range []struct{ location, text, want string }{
		{"Bank Headquarters", said, "Bank Headquarters, Manila, Philippines"},
		{"Bank Headquarters", "Closing 2359 Manila time.", "Bank Headquarters"},
		{"Headquarters, Manila", said, "Headquarters, Manila"},
		{"Tbilisi", said, "Tbilisi"},
		{"", said, ""},
	} {
		if got := p.Expand(c.location, c.text); got != c.want {
			t.Errorf("Expand(%q) = %q, want %q", c.location, got, c.want)
		}
	}
}
