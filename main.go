package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1312 — Museum Archive (demo, 2026-12-17)",
		"pt": "ARA 1312 — Arquivo de Museus (demo, 2026-12-17)",
		"es": "ARA 1312 — Archivo de Museos (demo, 2026-12-17)",
	}
	fmt.Println(titles[lang])
	for _, r := range s.Reports {
		fmt.Printf("- %-9s %-6s score %3d  %-9s completeness %5.1f%%  risk %-7s %s\n",
			r.ID, r.Format, r.Score, r.Grade, r.Completeness, r.FormatRisk, strings.Join(r.Issues, ","))
	}
	fmt.Printf("records %d · mean score %.1f · mean completeness %.1f%% · duplicates %v · missing checksum %d · unknown rights %d · high format risk %d\n",
		s.Count, s.MeanScore, s.MeanCompleteness, s.DuplicateIDs, s.MissingChecksum, s.UnknownRights, s.HighFormatRisk)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1312 1.0.0")
	case "demo":
		s, err := Audit(DemoRecords())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "audit", "auditar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1312 audit exemplo/registros.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req auditRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Audit(req.Records)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoRecords())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | audit <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
