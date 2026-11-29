package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestProviderCounts(t *testing.T) {
	const sample = " café\r\n🙂\n"
	file := filepath.Join(t.TempDir(), "with spaces.md")
	if err := os.WriteFile(file, []byte(sample), 0600); err != nil {
		t.Fatal(err)
	}
	original := client.Transport
	t.Cleanup(func() { client.Transport = original })
	for _, tc := range []struct{ model, header, url, payload, response string }{
		{"gpt-6.2-astra", "Authorization", openai.endpoint, `{"model":"gpt-6.2-astra","input":" café\r\n🙂\n"}`, `{"input_tokens":9,"object":"response.input_tokens"}`},
		{"claude-haiku-5-5", "x-api-key", anthropic.endpoint, `{"model":"claude-haiku-5-5","messages":[{"role":"user","content":" café\r\n🙂\n"}]}`, `{"input_tokens":9}`},
		{"gemini-4-carbon", "x-goog-api-key", google.endpoint + "gemini-4-carbon:countTokens", `{"contents":[{"parts":[{"text":" café\r\n🙂\n"}],"role":"user"}]}`, `{"totalTokens":9}`},
	} {
		t.Run(tc.model, func(t *testing.T) {
			t.Setenv(models[tc.model].key, "test")
			client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
				if r.Method != "POST" || r.URL.String() != tc.url || r.Header.Get(tc.header) == "" {
					t.Fatal("unexpected request", r.URL)
				}
				var got, want any
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(tc.payload), &want); err != nil {
					t.Fatal(err)
				}
				if fmt.Sprint(got) != fmt.Sprint(want) {
					t.Fatalf("payload %v, want %v", got, want)
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tc.response))}, nil
			})
			var out bytes.Buffer
			if err := Run([]string{"--model", tc.model, file}, &out, io.Discard); err != nil {
				t.Fatal(err)
			}
			if out.String() != "9\n" {
				t.Fatalf("unexpected output %q", out.String())
			}
		})
	}
}
