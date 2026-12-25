package scales

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

const docs = "../../testdata/scales/documents/"

// web serves the fictional documents at the URLs of the real recipes; every
// other URL is a 404.
type web map[string]string

func (w web) Do(req *http.Request) (*http.Response, error) {
	body, ok := w[req.URL.String()]
	if !ok {
		return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}

// The URLs that serve the fictional documents.
const (
	unIndex    = "https://icsc.un.org/Home/DataSalaryScales"
	unScale    = "https://icsc.un.org/Resources/SAD/SalaryScales/sal202601.xml"
	paIndex    = "https://icsc.un.org/Home/DataPostAdjustment"
	paData     = "https://icsc.un.org/Resources/COLD/PostAdjustmentReports/Classifications/pac_DSID_xml.xml?edate=1212026"
	dutyData   = "https://icsc.un.org/Resources/HRPD/MobilityHardship/HARDSHIP_XML.xml"
	adbIndex   = "https://www.adb.org/work-with-us/careers/what-we-offer"
	adbFiles   = "https://www.adb.org/sites/default/files/page/1/"
	adbIntlPDF = adbFiles + "adb-international-staff-salary-structure-2026.pdf"
	adbHQPDF   = adbFiles + "adb-hq-local-staff-salary-structure-2026.pdf"
	wbPDF      = "https://thedocs.worldbank.org/en/doc/0f839f2120471a88529a3f5176b50bcf-0220012026/original/" +
		"FY27-WBG-Salary-Scales.pdf"
)

func doc(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(docs + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// site is the fictional web. Its "PDFs" are the text pdftotext would give.
func site(t *testing.T) web {
	t.Helper()
	return web{
		unIndex: doc(t, "un-scales-index.html"), unScale: scaleXML(),
		paIndex: doc(t, "post-adjustment-index.html"), paData: multiplierXML(t), dutyData: dutyXML(),
		adbIndex: doc(t, "adb-index.html"), adbIntlPDF: doc(t, "adb-international.txt"),
		adbHQPDF: doc(t, "adb-local.txt"), wbPDF: doc(t, "world-bank.txt"),
	}
}

func asText(_ context.Context, pdf []byte) (string, error) { return string(pdf), nil }

func fetcher(t *testing.T, w web) *Fetcher {
	t.Helper()
	return &Fetcher{Client: w, PDF: asText, Set: Set{Recipes: "../../pay-scales/sources", Dir: t.TempDir(),
		Today: time.Date(2026, time.December, 25, 0, 0, 0, 0, time.UTC)}}
}

// scaleXML is a fictional scale: grade n starts at (n+2) times ten thousand
// and rises by one thousand a step.
func scaleXML() string {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="utf-8"?><Report xmlns="Sal_Scales_data">` +
		`<table1><Detail_Collection>`)
	row := func(category, grade, step string, net int) {
		fmt.Fprintf(&b, `<Detail YEAR="2026" MONTH="1" CATEGORY_ID="%s" GRADE_ID="%s" STEP="%s" `+
			`GROSS_SAL="%d.000000" NET_SAL="%d.000000" />`, category, grade, step, net+10000, net)
	}
	row("USG", "-  ", "1", 190000)
	row("ASG", "-  ", "1", 180000)
	for i, g := range []string{"P  1  ", "P  2  ", "P  3  ", "P  4  ", "P  5  ", "D  1  ", "D  2  "} {
		steps := 13
		if i == 6 {
			steps = 10
		}
		for s := range steps {
			row(g[:3], g[3:], fmt.Sprint(s+1), 30000+10000*i+1000*s)
		}
		row(g[:3], g[3:], "PP1", 30000+10000*i+1000*steps)
	}
	b.WriteString(`</Detail_Collection></table1></Report>`)
	return b.String()
}

// multipliers are fictional; a station not named here has 10.
var multipliers = map[string]float64{
	"Switzerland": 80, "USA, New York": 70, "Austria": 40, "Denmark": 60, "Kenya": 35, "Thailand": 30,
	"Italy, Rome": 20, "France, Paris": 50, "USA, Washington D.C.": 55, "Congo, Dem. Rep.": 45,
	"Philippines": 25, "Jordan": 15, "Egypt": 5, "Congo": 65, "Guinea-Bissau": 12, "Timor-Leste": 22,
	"Cote d Ivoire": 32, "Haiti": 42, "France, Lyon and Elsewhere": 52, "Korea, Republic of": 62,
	"South Sudan, Republic of": 72, "Georgia, Republic of": 2,
}

// multiplierXML lists every station an alias of the recipe points at, those
// of multipliers, and invented ones up to 200. One name has a footnote mark.
func multiplierXML(t *testing.T) string {
	t.Helper()
	r, err := load("../../pay-scales/sources", "un-common-system")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, to := range r.PostAdjustment.Aliases {
		names = append(names, to)
	}
	for name := range multipliers {
		names = append(names, name)
	}
	slices.Sort(names)
	names = slices.Compact(names)
	for i := 1; len(names) < 200; i++ {
		names = append(names, fmt.Sprintf("Testland %c%c", 'A'+i/26, 'A'+i%26))
	}
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><root><dataroot>`)
	for _, name := range names {
		m, ok := multipliers[name]
		if !ok {
			m = 10
		}
		if name == "Switzerland" {
			name += " 2/"
		}
		fmt.Fprintf(&b, "<dataXML><asofdate>1/Dec/2026</asofdate><originalcount>%s </originalcount>"+
			"<Multiplier>%v</Multiplier></dataXML>", strings.ReplaceAll(name, "&", "&amp;"), m)
	}
	b.WriteString(`</dataroot></root>`)
	return b.String()
}

// dutyXML is a fictional list of duty stations of 150 countries. Tripoli and
// Hyderabad are in two of them.
func dutyXML() string {
	countries := [][]string{{"SOUTH SUDAN", "Juba", "Wau"}, {"SUDAN", "Khartoum"}, {"LIBYA", "Tripoli"},
		{"LEBANON", "Beirut", "Tripoli"}, {"INDIA", "Hyderabad"}, {"PAKISTAN", "Hyderabad"},
		{"HAITI", "Port-au-Prince"}, {"KOREA, REPUBLIC OF", "Seoul"}}
	for i := len(countries); i < 150; i++ {
		countries = append(countries, []string{fmt.Sprintf("TESTLAND %03d", i), fmt.Sprintf("Testville %03d", i)})
	}
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="utf-8"?><Report Textbox2="HARDSHIP CLASSIFICATION ` +
		`&#xD;&#xA;ICSC/CIRC/HC/99/Rev.1&#xD;&#xA;Date: October 2026" xmlns="Consolidated_wIntro">` +
		`<table4><Detail_Collection>`)
	for _, c := range countries {
		for _, city := range c[1:] {
			fmt.Fprintf(&b, `<Detail COUNTRY_NAME_3="%s" ds_name2="%s" />`, c[0], city)
		}
	}
	b.WriteString(`</Detail_Collection></table4><table3><Detail_Collection>` +
		`<Detail COUNTRY_NAME="Korea, Republic of" DS_NAME_1="Incheon" DS_NAME_2="Seoul" />` +
		`</Detail_Collection></table3></Report>`)
	return b.String()
}
