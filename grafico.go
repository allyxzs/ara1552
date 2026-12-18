package main

import "fmt"

func ChartSVG() string {
	r, _ := Analyze(DemoPayload())
	bars := ""
	for i, a := range r.ByArea {
		y := 70 + i*46
		w := int(a.ExecutionPct * 4.4)
		if w > 500 {
			w = 500
		}
		bars += fmt.Sprintf(`<text x="30" y="%d" fill="#e2e8f0" font-size="15">%s</text><rect x="190" y="%d" width="500" height="24" rx="8" fill="#1e293b"/><rect x="190" y="%d" width="%d" height="24" rx="8" fill="#60a5fa"/><text x="705" y="%d" fill="#60a5fa" font-size="15">%.1f%%</text>`,
			y+18, a.Area, y, y, w, y+18, a.ExecutionPct)
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 800 380"><rect width="800" height="380" fill="#0b1020"/><text x="30" y="42" fill="#eef2ff" font-size="22" font-family="sans-serif">ARA 1552 · Budget execution by area</text>%s<text x="30" y="362" fill="#94a3b8" font-size="14">overall %.1f%% · demo 2026-12-18 · not an official source</text></svg>`+"\n", bars, r.ExecutionPct)
}
