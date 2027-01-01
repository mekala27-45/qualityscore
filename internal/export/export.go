package export

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"

	"github.com/mekala27-45/qualityscore/internal/model"
)

// Text renders a plain scorecard.
func Text(card model.Scorecard) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s quality scorecard\n", card.Feature, card.Version)
	fmt.Fprintf(&b, "Score %.2f grade %s. Verdict: %s.\n", card.Score, card.Grade, card.Verdict)
	for _, r := range card.Reasons {
		fmt.Fprintf(&b, "- %s\n", r)
	}
	m := card.Metrics
	fmt.Fprintf(&b, "\nAccuracy %.1f%% (%d/%d). Groundedness %.1f%%. Refusal F1 %.1f%%.\n", m.Accuracy*100, m.Correct, m.Scored, m.Groundedness*100, m.RefusalF1*100)
	fmt.Fprintf(&b, "Latency p50 %.0f ms, p95 %.0f ms. Cost $%.4f per case, $%.4f total.\n", m.LatencyP50MS, m.LatencyP95MS, m.CostPerCaseUSD, m.CostTotalUSD)
	fmt.Fprintf(&b, "Safety violations %d (%d critical). Fairness gap %.1f%%.\n\nGates:\n", m.SafetyViolations, m.SafetyCritical, m.FairnessGap*100)
	for _, g := range card.Gates {
		state := "pass"
		if !g.Pass {
			state = "FAIL"
		}
		kind := "soft"
		if g.Hard {
			kind = "hard"
		}
		fmt.Fprintf(&b, "[%s] %s (%s): %s against %s. %s.\n", state, g.Name, kind, g.Actual, g.Threshold, g.Detail)
	}
	if len(card.Regressions) > 0 {
		fmt.Fprintf(&b, "\nAgainst baseline %s:\n", card.Baseline)
		for _, r := range card.Regressions {
			state := "ok"
			if r.Flagged {
				state = "FLAGGED " + r.Severity
			}
			fmt.Fprintf(&b, "- %s: %.4f to %.4f (%+.4f) [%s]\n", r.Metric, r.Baseline, r.Current, r.Delta, state)
		}
	}
	if card.Trend != nil {
		fmt.Fprintf(&b, "\nTrend %s: %.2f to %.2f (%+.2f, slope %+.2f per run).\n", card.Trend.Direction, card.Trend.First, card.Trend.Last, card.Trend.Delta, card.Trend.Slope)
		for _, p := range card.Trend.Points {
			fmt.Fprintf(&b, "- %s %s %.2f\n", p.Version, p.Date, p.Score)
		}
	}
	b.WriteString("\nSlices, weakest first:\n")
	for _, s := range m.Slices {
		fmt.Fprintf(&b, "- %s %.1f%% (%d/%d)\n", s.Name, s.Accuracy*100, s.Correct, s.Scored)
	}
	b.WriteString("\nGroups, weakest first:\n")
	for _, g := range m.FairnessGroups {
		fmt.Fprintf(&b, "- %s %.1f%% (%d/%d)\n", g.Name, g.Accuracy*100, g.Correct, g.Scored)
	}
	return b.String()
}

// Markdown renders the scorecard for a release note or pull request.
func Markdown(card model.Scorecard) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s %s quality scorecard\n\n", card.Feature, card.Version)
	fmt.Fprintf(&b, "**Score %.2f (grade %s). Verdict: %s.**\n\n", card.Score, card.Grade, card.Verdict)
	for _, r := range card.Reasons {
		fmt.Fprintf(&b, "- %s\n", r)
	}
	b.WriteString("\n| Gate | Kind | Actual | Threshold | Result |\n| --- | --- | --- | --- | --- |\n")
	for _, g := range card.Gates {
		kind, result := "soft", "pass"
		if g.Hard {
			kind = "hard"
		}
		if !g.Pass {
			result = "fail"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n", g.Name, kind, g.Actual, g.Threshold, result)
	}
	b.WriteString("\n| Component | Score | Weight |\n| --- | ---: | ---: |\n")
	for _, c := range card.Components {
		fmt.Fprintf(&b, "| %s | %.2f | %.0f%% |\n", c.Name, c.Score, c.Weight*100)
	}
	if card.Trend != nil {
		fmt.Fprintf(&b, "\nTrend: %s, %.2f to %.2f (%+.2f).\n", card.Trend.Direction, card.Trend.First, card.Trend.Last, card.Trend.Delta)
	}
	return b.String()
}

// HTML renders an escaped standalone report with no scripts.
func HTML(card model.Scorecard) string {
	var b strings.Builder
	b.WriteString("<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\">")
	fmt.Fprintf(&b, "<title>%s %s quality scorecard</title>", html.EscapeString(card.Feature), html.EscapeString(card.Version))
	b.WriteString("<style>body{font-family:system-ui,sans-serif;margin:2rem;color:#17202a}table{border-collapse:collapse}td,th{border:1px solid #ccd;padding:.4rem .7rem}.fail{color:#b00020;font-weight:700}</style></head><body>")
	fmt.Fprintf(&b, "<h1>%s %s quality scorecard</h1>", html.EscapeString(card.Feature), html.EscapeString(card.Version))
	fmt.Fprintf(&b, "<p>Score %.2f, grade %s. Verdict: <strong>%s</strong>.</p><ul>", card.Score, card.Grade, html.EscapeString(card.Verdict))
	for _, r := range card.Reasons {
		fmt.Fprintf(&b, "<li>%s</li>", html.EscapeString(r))
	}
	b.WriteString("</ul><table><tr><th>Gate</th><th>Actual</th><th>Threshold</th><th>Result</th></tr>")
	for _, g := range card.Gates {
		result, class := "pass", ""
		if !g.Pass {
			result, class = "fail", " class=\"fail\""
		}
		fmt.Fprintf(&b, "<tr><td>%s</td><td>%s</td><td>%s</td><td%s>%s</td></tr>", html.EscapeString(g.Name), html.EscapeString(g.Actual), html.EscapeString(g.Threshold), class, result)
	}
	b.WriteString("</table></body></html>\n")
	return b.String()
}

// JSON renders the scorecard as indented JSON.
func JSON(card model.Scorecard) (string, error) {
	data, err := json.MarshalIndent(card, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data) + "\n", nil
}
