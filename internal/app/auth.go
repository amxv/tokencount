package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/zalando/go-keyring"
	"golang.org/x/term"
)

var keyringService = "tokencount"

const authUsage = "tokencount auth set|remove openai|anthropic|google"

func (p provider) apiKey() (string, error) {
	if key := os.Getenv(p.key); key != "" {
		return key, nil
	}
	if p == google {
		if key := os.Getenv("GOOGLE_API_KEY"); key != "" {
			return key, nil
		}
	}
	key, err := keyring.Get(keyringService, p.name)
	if errors.Is(err, keyring.ErrNotFound) || (err == nil && key == "") {
		return "", fmt.Errorf("save your key with 'tokencount auth set %s' or set %s", p.name, p.key)
	}
	if err != nil {
		return "", fmt.Errorf("reading the %s credential store entry: %w (or set %s)", p.name, err, p.key)
	}
	return key, nil
}

func runAuth(args []string, stdin *os.File, stdout, stderr io.Writer) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(stdout, authUsage)
		return nil
	}
	if len(args) != 2 {
		return errors.New(authUsage)
	}
	name := args[1]
	switch name {
	case openai.name, anthropic.name, google.name:
	default:
		return errors.New(authUsage)
	}
	switch args[0] {
	case "set":
		var data []byte
		var err error
		if term.IsTerminal(int(stdin.Fd())) {
			fmt.Fprintf(stderr, "%s API key (hidden): ", name)
			data, err = term.ReadPassword(int(stdin.Fd()))
			fmt.Fprintln(stderr)
		} else {
			data, err = io.ReadAll(stdin)
		}
		if err != nil {
			return err
		}
		key := strings.TrimSpace(string(data))
		if key == "" || strings.ContainsAny(key, " \t\r\n") {
			return errors.New("enter one nonempty API key")
		}
		if err := keyring.Set(keyringService, name, key); err != nil {
			return fmt.Errorf("saving %s key in the OS credential store: %w", name, err)
		}
		fmt.Fprintf(stdout, "Saved %s key in the OS credential store.\n", name)
	case "remove":
		err := keyring.Delete(keyringService, name)
		if err != nil && !errors.Is(err, keyring.ErrNotFound) {
			return fmt.Errorf("removing saved %s key: %w", name, err)
		}
		fmt.Fprintf(stdout, "Cleared saved %s key.\n", name)
	default:
		return errors.New(authUsage)
	}
	return nil
}
