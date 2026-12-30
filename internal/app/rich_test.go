package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-telegram/bot"
)

func TestRichSend(t *testing.T) {
	for _, tc := range []struct{ flag, format, body string }{
		{"--rich", "markdown", "# Test\n\n| A | B |\n|---|---|\n| 1 | 2 |\n"},
		{"--rich-html", "html", "<h1>Привет</h1>"},
	} {
		t.Run(tc.format, func(t *testing.T) {
			path := "-"
			if tc.format == "html" {
				path = filepath.Join(t.TempDir(), "test.html")
				if err := os.WriteFile(path, []byte(tc.body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			opts, err := parseCLI([]string{tc.flag, path, "--silent", "--retry", "0"})
			if err != nil {
				t.Fatal(err)
			}
			msg, err := opts.outgoing(strings.NewReader(tc.body))
			if err != nil || msg.retries != 0 {
				t.Fatalf("outgoing: %v, retries %d", err, msg.retries)
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var content map[string]string
				if r.URL.Path != "/botfake/sendRichMessage" || r.FormValue("chat_id") != "42" || r.FormValue("disable_notification") != "true" || r.FormValue("parse_mode") != "" || json.Unmarshal([]byte(r.FormValue("rich_message")), &content) != nil || len(content) != 1 || content[tc.format] != tc.body {
					t.Errorf("wrong request: %s %v", r.URL.Path, r.MultipartForm)
				}
				fmt.Fprint(w, `{"ok":true,"result":{"message_id":7,"rich_message":{"blocks":[{"type":"divider"}]}}}`)
			}))
			defer srv.Close()
			client, err := bot.New("fake", bot.WithSkipGetMe(), bot.WithServerURL(srv.URL))
			if err != nil {
				t.Fatal(err)
			}
			id, err := sendOutgoingAttempt(t.Context(), client, 42, msg)
			if err != nil || id != 7 {
				t.Fatalf("send: %d %v", id, err)
			}
		})
	}
}

func TestRichInput(t *testing.T) {
	for _, extra := range []string{"--text x", "--rich-html -", "--prompt", "--button x", "--image x", "--file x", "--learn", "--set-chat-id 42", "--parse-mode HTML", "--update", "--version"} {
		if _, err := parseCLI(append([]string{"--rich", "-"}, strings.Fields(extra)...)); err == nil {
			t.Errorf("accepted %s", extra)
		}
	}
	opts, err := parseCLI([]string{"--rich", "-", "--dry-run"})
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{" ", "\xff", strings.Repeat("x", 1<<20+1)} {
		if _, err := opts.outgoing(strings.NewReader(body)); err == nil {
			t.Error("accepted invalid input")
		}
	}
}
