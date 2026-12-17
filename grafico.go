package main

import "fmt"

// Deterministic SVG: attainment % per item.
func GraficoSVG() string {
	res, _ := Panel(Demo)
	s := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 900 380"><rect width="900" height="380" fill="#0c1405"/>` +
		`<text x="40" y="48" fill="#fff8ec" font-family="sans-serif" font-size="28" font-weight="700">ARA 1252 — goal attainment %</text>`
	for i, row := range res.Items {
		h := int(row.AttainmentPct / 120 * 220)
		if h > 240 {
			h = 240
		}
		x := 90 + i*190
		s += fmt.Sprintf(`<rect x="%d" y="%d" width="110" height="%d" rx="10" fill="#a3e635"/>`+
			`<text x="%d" y="330" text-anchor="middle" fill="#fff8ec" font-family="sans-serif" font-size="17">%s</text>`+
			`<text x="%d" y="%d" text-anchor="middle" fill="#a3e635" font-family="sans-serif" font-size="18">%.1f%%</text>`,
			x, 300-h, h, x+55, row.Name, x+55, 286-h, row.AttainmentPct)
	}
	return s + "</svg>\n"
}
