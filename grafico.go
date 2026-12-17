package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders preservation scores per record, deterministic byte-for-byte.
func ChartSVG(records []Record) string {
	s, _ := Audit(records)
	colors := map[string]string{"good": "#818cf8", "attention": "#a5b4fc", "risk": "#f59e0b", "critical": "#f43f5e"}
	var b strings.Builder
	h := 120 + len(s.Reports)*52
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 %d" role="img" aria-label="Preservation score by museum record">`+"\n", h))
	b.WriteString(fmt.Sprintf(`<rect width="880" height="%d" fill="#0b0a1f"/><text x="40" y="46" font-family="monospace" font-size="23" font-weight="700" fill="#eef0ff">ARA 1312 — Preservation score by record (0–100)</text>`+"\n", h))
	for _, th := range []struct {
		v int
		l string
	}{{40, "risk 40"}, {65, "attention 65"}, {85, "good 85"}} {
		x := 250 + float64(th.v)/100*540
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="66" x2="%.1f" y2="%d" stroke="#6366f1" stroke-dasharray="5 5" opacity="0.7"/><text x="%.1f" y="%d" font-family="monospace" font-size="13" fill="#a5b4fc">%s</text>`+"\n", x, x, h-34, x-34, h-12, th.l))
	}
	for i, r := range s.Reports {
		y := 80 + i*52
		w := float64(r.Score) / 100 * 540
		label := r.ID
		if label == "" {
			label = "(no id)"
		}
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#d9dbff">%s · %s</text>`, y+22, label, r.Format))
		b.WriteString(fmt.Sprintf(`<rect x="250" y="%d" width="%.1f" height="32" rx="9" fill="%s"/>`, y, w, colors[r.Grade]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="16" font-weight="700" fill="#ffffff">%d</text>`+"\n", 262+w, y+22, r.Score))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
