package app

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestStoredKey(t *testing.T) {
	original := keyringService
	keyringService = fmt.Sprintf("tokencount.test.%d", os.Getpid())
	t.Cleanup(func() { keyringService = original })
	if os.Getenv("TOKENCOUNT_NATIVE_KEYRING_TEST") != "1" {
		keyring.MockInit()
	}
	t.Setenv(openai.key, "")
	input, err := os.CreateTemp(t.TempDir(), "test-input")
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	const secret = "dummy-test-value"
	if _, err := input.WriteString(secret + "\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := input.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := runAuth([]string{"set", "openai"}, input, &output, &output); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = keyring.Delete(keyringService, openai.name) })
	if strings.Contains(output.String(), secret) {
		t.Fatal("auth set printed the key")
	}
	if key, err := openai.apiKey(); err != nil || key != secret {
		t.Fatalf("saved key lookup failed: %v", err)
	}
	t.Setenv(openai.key, "override")
	if key, err := openai.apiKey(); err != nil || key != "override" {
		t.Fatal("expected environment override")
	}
	t.Setenv(openai.key, "")
	if err := runAuth([]string{"remove", "openai"}, input, &output, &output); err != nil {
		t.Fatal(err)
	}
	if _, err := openai.apiKey(); err == nil {
		t.Fatal("key still available after removal")
	}
}
