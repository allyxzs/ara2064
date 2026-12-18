package main

import "fmt"

// Deterministic SVG chart of demo readiness components.
func chartSVG() string {
	r, _ := plan(demoInput())
	bars := []struct {
		label string
		val   float64
	}{
		{"Tutor coverage", r.Coverage}, {"Device access", 86},
		{"Teacher training", 67}, {"Readiness", r.Score},
	}
	rows := ""
	for i, b := range bars {
		y := 70 + i*64
		w := b.val * 5.2
		rows += fmt.Sprintf("<text x=\"30\" y=\"%d\" fill=\"#eef1f8\" font-size=\"19\" font-family=\"sans-serif\">%s</text>", y+22, b.label)
		rows += fmt.Sprintf("<rect x=\"270\" y=\"%d\" width=\"520\" height=\"30\" rx=\"15\" fill=\"#ffffff22\"/>", y)
		rows += fmt.Sprintf("<rect x=\"270\" y=\"%d\" width=\"%.1f\" height=\"30\" rx=\"15\" fill=\"#818cf8\"/>", y, w)
		rows += fmt.Sprintf("<text x=\"%.0f\" y=\"%d\" fill=\"#818cf8\" font-size=\"19\" font-family=\"sans-serif\">%.0f%%</text>", 280+w, y+22, b.val)
	}
	return "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 900 360\">" +
		"<rect width=\"900\" height=\"360\" rx=\"24\" fill=\"#0a0d14\"/>" +
		"<text x=\"30\" y=\"42\" fill=\"#818cf8\" font-size=\"25\" font-weight=\"bold\" font-family=\"sans-serif\">ARA 2064 - demo readiness (640 students)</text>" +
		rows + "</svg>\n"
}
