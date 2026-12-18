// grafico.go — deterministic SVG chart from the demo arrows.
package main

import "fmt"

func GraficoSVG() string {
	r, _ := Analyze(DemoInput())
	labels, values := r.Hero.Labels, r.Hero.Values
	mx := 1
	for _, v := range values {
		if v > mx {
			mx = v
		}
	}
	bw := 760.0 / float64(len(values))
	bars := ""
	for i, v := range values {
		h := 24 + float64(v)/float64(mx)*250
		x := 30 + float64(i)*bw
		w := bw - 18
		bars += fmt.Sprintf(
			"<rect x=\"%.1f\" y=\"%.1f\" width=\"%.1f\" height=\"%.1f\" rx=\"10\" fill=\"#a78bfa\" opacity=\"%.2f\"/>"+
				"<text x=\"%.1f\" y=\"%.1f\" fill=\"#eef2f8\" font-size=\"17\" font-weight=\"700\" text-anchor=\"middle\">%d</text>"+
				"<text x=\"%.1f\" y=\"356\" fill=\"#9fb0c3\" font-size=\"14\" text-anchor=\"middle\">%s</text>",
			x, 330-h, w, h, 0.45+0.5*float64(v)/float64(mx),
			x+w/2, 318-h, v, x+w/2, labels[i])
	}
	return "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 820 380\" role=\"img\" aria-label=\"Arrow scores\">" +
		"<rect width=\"820\" height=\"380\" rx=\"24\" fill=\"#0b101c\"/>" +
		"<text x=\"30\" y=\"42\" fill=\"#eef2f8\" font-size=\"24\" font-weight=\"800\">ARA 1764 — Arrow scores</text>" +
		bars + "</svg>\n"
}
