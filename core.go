package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Record is one museum catalogue entry as exported from a collection system.
type Record struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Creator  string `json:"creator"`
	Year     int    `json:"year"`
	Format   string `json:"format"`
	Checksum string `json:"checksum"`
	Location string `json:"location"`
	Rights   string `json:"rights"`
}

type RecordReport struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Format       string   `json:"format"`
	Location     string   `json:"location"`
	Completeness float64  `json:"completeness"` // 0..100, share of the 8 fields filled
	FormatRisk   string   `json:"format_risk"`  // low|medium|high|unknown
	Score        int      `json:"score"`        // 0..100 preservation-readiness score
	Grade        string   `json:"grade"`        // good|attention|risk|critical
	Issues       []string `json:"issues"`
}

type Summary struct {
	Agent            string         `json:"agent"`
	Date             string         `json:"date"`
	Count            int            `json:"count"`
	MeanScore        float64        `json:"mean_score"`
	MeanCompleteness float64        `json:"mean_completeness"`
	DuplicateIDs     []string       `json:"duplicate_ids"`
	MissingChecksum  int            `json:"missing_checksum"`
	UnknownRights    int            `json:"unknown_rights"`
	HighFormatRisk   int            `json:"high_format_risk"`
	Grades           map[string]int `json:"grades"`
	Reports          []RecordReport `json:"reports"` // worst score first
}

var lowRiskFormats = map[string]bool{
	"tiff": true, "tif": true, "pdf/a": true, "jpeg": true, "jpg": true,
	"png": true, "wav": true, "flac": true, "mp4": true, "txt": true,
	"csv": true, "json": true, "xml": true, "svg": true, "md": true,
}

var mediumRiskFormats = map[string]bool{
	"pdf": true, "docx": true, "xlsx": true, "pptx": true, "mp3": true,
	"mov": true, "avi": true, "gif": true, "bmp": true, "odt": true,
	"ods": true, "dng": true, "psd": true, "ai": true,
}

var highRiskFormats = map[string]bool{
	"doc": true, "xls": true, "ppt": true, "wmv": true, "rm": true,
	"ra": true, "swf": true, "flv": true, "wma": true, "mid": true,
	"midi": true, "cdr": true, "max": true, "fla": true, "skp": true,
}

// FormatRisk classifies preservation risk of a file format (heuristic table).
func FormatRisk(format string) string {
	f := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(format), ".")))
	switch {
	case f == "":
		return "unknown"
	case lowRiskFormats[f]:
		return "low"
	case mediumRiskFormats[f]:
		return "medium"
	case highRiskFormats[f]:
		return "high"
	default:
		return "unknown"
	}
}

func rightsUnknown(rights string) bool {
	switch strings.ToLower(strings.TrimSpace(rights)) {
	case "", "?", "unknown", "desconhecido", "desconhecida", "desconocido", "desconocida", "n/a", "na", "tbd":
		return true
	}
	return false
}

func gradeOf(score int) string {
	switch {
	case score >= 85:
		return "good"
	case score >= 65:
		return "attention"
	case score >= 40:
		return "risk"
	default:
		return "critical"
	}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// Audit checks completeness, duplicate ids, format risk, checksums and rights.
// Score starts at 100 and loses points per documented issue (see README).
func Audit(records []Record) (Summary, error) {
	if len(records) == 0 {
		return Summary{}, fmt.Errorf("no records")
	}
	idCount := map[string]int{}
	for _, r := range records {
		if id := strings.TrimSpace(r.ID); id != "" {
			idCount[id]++
		}
	}
	s := Summary{Agent: "ara1312", Date: "2026-12-17", Count: len(records),
		DuplicateIDs: []string{}, Grades: map[string]int{"good": 0, "attention": 0, "risk": 0, "critical": 0}}
	for id, n := range idCount {
		if n > 1 {
			s.DuplicateIDs = append(s.DuplicateIDs, id)
		}
	}
	sort.Strings(s.DuplicateIDs)

	var scoreSum, compSum float64
	for _, r := range records {
		rep := RecordReport{ID: r.ID, Title: r.Title, Format: r.Format, Location: r.Location,
			FormatRisk: FormatRisk(r.Format), Issues: []string{}}
		score := 100
		filled := 0
		mark := func(ok bool, issue string, penalty int) {
			if ok {
				filled++
			} else {
				rep.Issues = append(rep.Issues, issue)
				score -= penalty
			}
		}
		mark(strings.TrimSpace(r.ID) != "", "missing_id", 25)
		mark(strings.TrimSpace(r.Title) != "", "missing_title", 20)
		mark(strings.TrimSpace(r.Creator) != "", "missing_creator", 10)
		mark(r.Year != 0, "missing_year", 10)
		mark(strings.TrimSpace(r.Format) != "", "missing_format", 15)
		mark(strings.TrimSpace(r.Checksum) != "", "missing_checksum", 15)
		mark(strings.TrimSpace(r.Location) != "", "missing_location", 10)
		mark(!rightsUnknown(r.Rights), "unknown_rights", 10)

		if strings.TrimSpace(r.ID) != "" && idCount[strings.TrimSpace(r.ID)] > 1 {
			rep.Issues = append(rep.Issues, "duplicate_id")
			score -= 20
		}
		if r.Year != 0 && (r.Year < 1000 || r.Year > 2026) {
			rep.Issues = append(rep.Issues, "invalid_year")
			score -= 10
		}
		if c := strings.TrimSpace(r.Checksum); c != "" && len(c) < 32 {
			rep.Issues = append(rep.Issues, "weak_checksum")
			score -= 7
		}
		switch rep.FormatRisk {
		case "high":
			rep.Issues = append(rep.Issues, "high_format_risk")
			score -= 15
			s.HighFormatRisk++
		case "medium":
			rep.Issues = append(rep.Issues, "medium_format_risk")
			score -= 7
		case "unknown":
			if strings.TrimSpace(r.Format) != "" {
				rep.Issues = append(rep.Issues, "unknown_format")
				score -= 10
			}
		}
		if strings.TrimSpace(r.Checksum) == "" {
			s.MissingChecksum++
		}
		if rightsUnknown(r.Rights) {
			s.UnknownRights++
		}
		if score < 0 {
			score = 0
		}
		rep.Score = score
		rep.Grade = gradeOf(score)
		rep.Completeness = round1(float64(filled) / 8 * 100)
		s.Grades[rep.Grade]++
		scoreSum += float64(score)
		compSum += rep.Completeness
		s.Reports = append(s.Reports, rep)
	}
	s.MeanScore = round1(scoreSum / float64(len(records)))
	s.MeanCompleteness = round1(compSum / float64(len(records)))
	sort.SliceStable(s.Reports, func(i, j int) bool {
		if s.Reports[i].Score != s.Reports[j].Score {
			return s.Reports[i].Score < s.Reports[j].Score
		}
		return s.Reports[i].ID < s.Reports[j].ID
	})
	return s, nil
}

// DemoRecords is a fixed, fictional museum catalogue (offline, deterministic).
func DemoRecords() []Record {
	return []Record{
		{"MUS-0001", "Harbor at Dawn (oil on canvas)", "L. Ferreira", 1912, "tiff",
			"9f2c41aa07b34d1e8c5f02a6b71d93e4c0a5f18b2d6e47a9031bc5d8f27e6a04", "Reserve A · Shelf 03", "public domain"},
		{"MUS-0002", "Glass-plate negative, market square", "Studio Andrade", 1934, "jpeg",
			"", "Reserve A · Shelf 07", "museum owned"},
		{"MUS-0003", "Oral history interview, tape 12", "M. Costa", 1988, "wav",
			"41bd90e27c5a4f06a18d3b72e95c04f6a7d21b83c509e64f1a28d7b35c90e612", "Reserve B · Shelf 01", "donor agreement 2019"},
		{"MUS-0004", "Exhibition walkthrough video", "Museum AV team", 2004, "wmv",
			"c8e17a", "Reserve B · Shelf 05", "unknown"},
		{"MUS-0005", "Interactive kiosk, old town model", "", 0, "swf",
			"", "", "?"},
		{"MUS-0006", "Restoration report, altarpiece", "Conservation dept.", 2016, "pdf",
			"7a03d5f19b624e80a4c17d2f90b63e58a1c47d09b3e652f84a10c9d73e56b284", "Reserve C · Shelf 02", "museum owned"},
		{"MUS-0006", "Restoration report (duplicate export)", "Conservation dept.", 2016, "doc",
			"", "Reserve C · Shelf 02", "museum owned"},
		{"MUS-0007", "Ceramic vessel, excavation lot 44", "", 0, "png",
			"d51f08a93c724b6e05a19d38f2c47b60e83a15d94f07c26b51a8e03d69f42c75", "", "excavation permit 2021"},
	}
}
