package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders tradition threads by carriers, deterministic byte-for-byte.
// At-risk threads (single carrier) are drawn in pale coral.
func ChartSVG(s Summary) string {
	maxCarriers := 1
	for _, th := range s.Threads {
		if th.Carriers > maxCarriers {
			maxCarriers = th.Carriers
		}
	}
	height := 120 + len(s.Threads)*58
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 %d" role="img" aria-label="Cultural threads by carriers">`+"\n", height))
	b.WriteString(fmt.Sprintf(`<rect width="880" height="%d" fill="#1d0f14"/><text x="40" y="48" font-family="monospace" font-size="24" font-weight="700" fill="#ffe9e2">ARA 1384 — Cultural threads by carriers</text>`+"\n", height))
	b.WriteString(fmt.Sprintf(`<text x="40" y="76" font-family="monospace" font-size="14" fill="#f0a08e">%s · richness %d/100 · %d generations · %d-year span</text>`+"\n",
		s.Family, s.Richness, s.Generations, s.YearSpan))
	for i, th := range s.Threads {
		y := 100 + i*58
		w := float64(th.Carriers) / float64(maxCarriers) * 430
		color := "#ff6f61"
		label := fmt.Sprintf("%d carriers · %d gen", th.Carriers, th.Generations)
		if th.AtRisk {
			color = "#ffb59e"
			label += " · at risk"
		}
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#ffd9cf">%s</text>`, y+22, th.Tradition))
		b.WriteString(fmt.Sprintf(`<rect x="270" y="%d" width="%.1f" height="32" rx="10" fill="%s"/>`, y, w, color))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%s</text>`+"\n", 282+w, y+22, label))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
