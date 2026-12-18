package main

import "fmt"

func chartSVG(r Result) string {
	mx := 0.0
	for _, x := range r.Items {
		if x.Score > mx {
			mx = x.Score
		}
	}
	if mx == 0 {
		mx = 1
	}
	out := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 470">` +
		`<rect width="760" height="470" fill="#0d1424"/>` +
		`<text x="24" y="40" fill="#ffffff" font-size="23" font-weight="bold">ARA 1892 · stage difficulty (km + climb/100)</text>`
	for i, x := range r.Items {
		y := 66 + i*64
		w := 500 * x.Score / mx
		out += fmt.Sprintf(`<text x="24" y="%d" fill="#e8eef7" font-size="17">%s</text>`+
			`<rect x="24" y="%d" width="%.2f" height="20" rx="9" fill="#d6c48f"/>`+
			`<text x="%.2f" y="%d" fill="#a3e635" font-size="16">%.1f</text>`,
			y+22, x.Name, y+30, w, 34+w, y+46, x.Score)
	}
	return out + "</svg>\n"
}
