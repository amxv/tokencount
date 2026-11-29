package app

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"unicode/utf8"

	"github.com/amxv/tokencount/internal/autoupdate"
	"github.com/amxv/tokencount/internal/buildinfo"
	"github.com/amxv/tokencount/internal/upgrade"
)

const help = `Usage:
  tokencount --model MODEL [--json] [FILE|-]
  tokencount --model MODEL [--json] --text STRING
  tokencount models
  tokencount --version
  tokencount upgrade [--check]
  tokencount auto-update on|off|status

Reads UTF-8 text from stdin when FILE is omitted or "-".
Sends the full text to the selected provider and prints its input token count.
Use "models" to list model IDs and required API key variables.
`

func Run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(stdout, help)
		return nil
	}
	switch args[0] {
	case "--help", "-h", "help":
		fmt.Fprint(stdout, help)
		return nil
	case "--version":
		fmt.Fprintln(stdout, "tokencount", buildinfo.CurrentVersion())
		return nil
	case "models":
		if len(args) > 1 {
			return errors.New("usage: tokencount models")
		}
		for _, model := range slices.Sorted(maps.Keys(models)) {
			fmt.Fprintln(stdout, model, models[model].key)
		}
		return nil
	case "upgrade":
		return upgrade.Run(args[1:], stdout)
	case "auto-update":
		return autoupdate.Run(args[1:], stdout)
	}
	flags := flag.NewFlagSet("tokencount", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprint(stderr, help) }
	model := flags.String("model", "", "model ID")
	literal := flags.String("text", "", "literal text")
	asJSON := flags.Bool("json", false, "print JSON")
	if err := flags.Parse(args); err != nil {
		return err
	}
	p, ok := models[*model]
	if !ok {
		return fmt.Errorf("select a supported --model (run tokencount models)")
	}
	hasText := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "text" {
			hasText = true
		}
	})
	if flags.NArg() > 1 || (hasText && flags.NArg() != 0) {
		return errors.New("supply one file, stdin, or --text")
	}
	key := os.Getenv(p.key)
	if key == "" && p == google {
		key = os.Getenv("GOOGLE_API_KEY")
	}
	if key == "" {
		return fmt.Errorf("set %s to count with %s", p.key, *model)
	}
	input := *literal
	if !hasText {
		var data []byte
		var err error
		if flags.NArg() == 0 || flags.Arg(0) == "-" {
			data, err = io.ReadAll(os.Stdin)
		} else {
			data, err = os.ReadFile(flags.Arg(0))
		}
		if err != nil {
			return err
		}
		input = string(data)
	}
	if !utf8.ValidString(input) {
		return errors.New("input must be UTF-8 text")
	}
	n, err := p.count(*model, input, key)
	if err != nil {
		return err
	}
	if *asJSON {
		return json.NewEncoder(stdout).Encode(map[string]any{"model": *model, "input_tokens": n})
	}
	_, err = fmt.Fprintln(stdout, n)
	return err
}
