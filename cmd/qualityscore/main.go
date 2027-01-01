package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mekala27-45/qualityscore/internal/eval"
	"github.com/mekala27-45/qualityscore/internal/export"
	"github.com/mekala27-45/qualityscore/internal/gates"
	"github.com/mekala27-45/qualityscore/internal/ingest"
	"github.com/mekala27-45/qualityscore/internal/model"
	"github.com/mekala27-45/qualityscore/internal/sample"
)

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	if len(args) == 0 {
		usage()
		return 2
	}
	switch args[0] {
	case "demo":
		base := sample.Baseline()
		card := gates.Score(sample.Current(), &base, sample.History(), model.DefaultThresholds())
		fmt.Print(export.Text(card))
		return 0
	case "eval":
		return eval.Run()
	case "score":
		return score(args[1:])
	default:
		usage()
		return 2
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: qualityscore demo | eval | score --input run.json [--baseline base.json] [--history history.json] [--config config.json] [--format text|markdown|html|json] [--out dir] [--strict]")
	fmt.Fprintln(os.Stderr, "CSV input: score --input cases.csv --feature name --version v1 [--date YYYY-MM-DD]")
}

func score(args []string) int {
	fs := flag.NewFlagSet("score", flag.ContinueOnError)
	input := fs.String("input", "", "run JSON or cases CSV")
	baselinePath := fs.String("baseline", "", "baseline run JSON")
	historyPath := fs.String("history", "", "history JSON list of runs")
	configPath := fs.String("config", "", "threshold config JSON")
	format := fs.String("format", "text", "text, markdown, html, or json")
	out := fs.String("out", "", "write report files into this directory")
	feature := fs.String("feature", "", "feature name for CSV input")
	version := fs.String("version", "", "version for CSV input")
	date := fs.String("date", "", "date for CSV input")
	strict := fs.Bool("strict", false, "exit 1 when the verdict is hold")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *input == "" {
		usage()
		return 2
	}
	thresholds := model.DefaultThresholds()
	if *configPath != "" {
		data, err := readFile(*configPath)
		if err != nil {
			return fail(err)
		}
		thresholds, err = ingest.ParseThresholds(data)
		if err != nil {
			return fail(err)
		}
	}
	runData, err := readFile(*input)
	if err != nil {
		return fail(err)
	}
	var current model.Run
	if strings.HasSuffix(strings.ToLower(*input), ".csv") {
		current, err = ingest.ParseCSV(runData, *feature, *version, *date)
	} else {
		current, err = ingest.ParseRun(runData)
	}
	if err != nil {
		return fail(err)
	}
	var baseline *model.Run
	if *baselinePath != "" {
		data, err := readFile(*baselinePath)
		if err != nil {
			return fail(err)
		}
		parsed, err := ingest.ParseRun(data)
		if err != nil {
			return fail(err)
		}
		if parsed.Feature != current.Feature {
			return fail(fmt.Errorf("refused: baseline feature %q does not match %q", parsed.Feature, current.Feature))
		}
		baseline = &parsed
	}
	var history []model.Run
	if *historyPath != "" {
		data, err := readFile(*historyPath)
		if err != nil {
			return fail(err)
		}
		history, err = ingest.ParseHistory(data)
		if err != nil {
			return fail(err)
		}
		if history[0].Feature != current.Feature {
			return fail(fmt.Errorf("refused: history feature %q does not match %q", history[0].Feature, current.Feature))
		}
	}
	card := gates.Score(current, baseline, history, thresholds)
	if *out != "" {
		if err := writeReports(*out, card); err != nil {
			return fail(err)
		}
		fmt.Printf("wrote scorecard reports to %s\n", *out)
	} else {
		text, err := render(card, *format)
		if err != nil {
			return fail(err)
		}
		fmt.Print(text)
	}
	if *strict && card.Verdict == "hold" {
		return 1
	}
	return 0
}

func render(card model.Scorecard, format string) (string, error) {
	switch format {
	case "text":
		return export.Text(card), nil
	case "markdown":
		return export.Markdown(card), nil
	case "html":
		return export.HTML(card), nil
	case "json":
		return export.JSON(card)
	default:
		return "", fmt.Errorf("refused: format must be text, markdown, html, or json")
	}
}

func writeReports(dir string, card model.Scorecard) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	jsonText, err := export.JSON(card)
	if err != nil {
		return err
	}
	files := map[string]string{
		"scorecard.txt":  export.Text(card),
		"scorecard.md":   export.Markdown(card),
		"scorecard.html": export.HTML(card),
		"scorecard.json": jsonText,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func readFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("refused: cannot read %s: %w", path, err)
	}
	return data, nil
}

func fail(err error) int {
	fmt.Fprintln(os.Stderr, err)
	return 2
}
