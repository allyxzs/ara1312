package main

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestFormatRisk(t *testing.T) {
	cases := map[string]string{"tiff": "low", ".PDF/A": "low", "pdf": "medium", "docx": "medium",
		"wmv": "high", "swf": "high", "xyz123": "unknown", "": "unknown"}
	for in, want := range cases {
		if got := FormatRisk(in); got != want {
			t.Errorf("FormatRisk(%q)=%s want %s", in, got, want)
		}
	}
}

func TestAuditDemo(t *testing.T) {
	s, err := Audit(DemoRecords())
	if err != nil || s.Count != 8 {
		t.Fatalf("%+v %v", s, err)
	}
	if len(s.DuplicateIDs) != 1 || s.DuplicateIDs[0] != "MUS-0006" {
		t.Fatalf("duplicates %v", s.DuplicateIDs)
	}
	if s.MissingChecksum != 3 || s.UnknownRights != 2 || s.HighFormatRisk != 3 {
		t.Fatalf("checksum=%d rights=%d risk=%d", s.MissingChecksum, s.UnknownRights, s.HighFormatRisk)
	}
	if s.Reports[0].ID != "MUS-0005" || s.Reports[0].Grade != "critical" {
		t.Fatalf("worst first: %+v", s.Reports[0])
	}
	last := s.Reports[len(s.Reports)-1]
	if last.Score != 100 || last.Completeness != 100 || s.Reports[len(s.Reports)-2].ID != "MUS-0001" {
		t.Fatalf("best last: %+v", last)
	}
	for i := 1; i < len(s.Reports); i++ {
		if s.Reports[i].Score < s.Reports[i-1].Score {
			t.Fatal("reports not sorted by score")
		}
	}
}

func TestAuditScoringRules(t *testing.T) {
	full := Record{"A1", "T", "C", 2000, "tiff", strings.Repeat("a", 64), "Reserve A", "museum owned"}
	s, _ := Audit([]Record{full})
	if s.Reports[0].Score != 100 || len(s.Reports[0].Issues) != 0 {
		t.Fatalf("perfect record: %+v", s.Reports[0])
	}
	weak := full
	weak.Checksum = "abc"
	weak.Rights = "desconhecido"
	weak.Year = 3000
	s, _ = Audit([]Record{weak})
	joined := strings.Join(s.Reports[0].Issues, ",")
	for _, want := range []string{"weak_checksum", "unknown_rights", "invalid_year"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing issue %s in %s", want, joined)
		}
	}
	if s.Reports[0].Score != 100-7-10-10 {
		t.Errorf("score %d", s.Reports[0].Score)
	}
	s, _ = Audit([]Record{{}, {}})
	if s.Reports[0].Score != 0 || s.Reports[0].Completeness != 0 {
		t.Errorf("empty record should clamp at 0: %+v", s.Reports[0])
	}
}

func TestAuditErrors(t *testing.T) {
	if _, err := Audit(nil); err == nil {
		t.Fatal("empty should fail")
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoRecords()), ChartSVG(DemoRecords())
	if a != b || !strings.Contains(a, "MUS-0005") || !strings.Contains(a, "#6366f1") {
		t.Fatal("chart")
	}
}

var dictRe = regexp.MustCompile(`(?s)\b(en|pt|es):\{(.*?)\}(?:,|\};)`)
var keyRe = regexp.MustCompile(`([A-Za-z_][A-Za-z0-9_]*):"`)

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1312-lang",
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "document.documentElement.lang"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	sets := map[string][]string{}
	for _, m := range dictRe.FindAllStringSubmatch(pageHTML, -1) {
		var keys []string
		for _, k := range keyRe.FindAllStringSubmatch(m[2], -1) {
			keys = append(keys, k[1])
		}
		sort.Strings(keys)
		sets[m[1]] = keys
	}
	if len(sets) != 3 {
		t.Fatalf("dictionaries found: %v", sets)
	}
	en := strings.Join(sets["en"], ",")
	if len(sets["en"]) < 30 {
		t.Fatalf("too few keys: %d", len(sets["en"]))
	}
	for _, lang := range []string{"pt", "es"} {
		if strings.Join(sets[lang], ",") != en {
			t.Errorf("%s keys differ from en:\n%s\n%s", lang, sets[lang], sets["en"])
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md",
			"assets/demo.gif", "assets/logo.svg", "assets/print.png", "assets/grafico.svg", "13120"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
