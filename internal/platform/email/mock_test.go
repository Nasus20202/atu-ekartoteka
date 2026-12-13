package email

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	mockHTTPEnv   = "EMAIL_MOCK_HTTP_PORT"
	mockSMTPEnv   = "EMAIL_MOCK_SMTP_PORT"
	mockPrefixEnv = "EMAIL_MOCK_PREFIX"
	mockSender    = "noreply@ekartoteka.test"
	dialTimeout   = time.Second
)

type mockMail struct {
	To      []string `json:"to"`
	From    string   `json:"from"`
	Subject string   `json:"subject"`
	HTML    string   `json:"html"`
	Text    string   `json:"text"`
}

// mockSubjects are sent in addition to the rendered messages to cover header encoding.
var mockSubjects = []string{
	"Zażółć gęślą jaźń – ŁÓŻĆ", "ASCII only", "😀 emoji and ąę " + strings.Repeat("długi temat ", 12), "",
}

func mockPorts(t *testing.T) (httpPort, smtpPort int) {
	t.Helper()
	httpPort, _ = strconv.Atoi(os.Getenv(mockHTTPEnv))
	smtpPort, _ = strconv.Atoi(os.Getenv(mockSMTPEnv))
	if httpPort == 0 || smtpPort == 0 {
		t.Skipf("%s and %s not set", mockHTTPEnv, mockSMTPEnv)
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(smtpPort)), dialTimeout)
	if err != nil {
		t.Skipf("mock SMTP not reachable: %v", err)
	}
	_ = conn.Close()
	return httpPort, smtpPort
}

func mockContents(t *testing.T) []Content {
	t.Helper()
	var out []Content
	for _, subject := range mockSubjects {
		out = append(out, Content{Subject: subject, HTML: "<p>ą</p>", Text: "ą"})
	}
	return out
}

// TestMockInbox sends a message through the service to the mock SMTP
// server and checks what the mock parsed. With EMAIL_MOCK_DUMP it also writes the
// parsed messages to a file.
func TestMockInbox(t *testing.T) {
	httpPort, smtpPort := mockPorts(t)
	prefix := os.Getenv(mockPrefixEnv)
	if prefix == "" {
		prefix = "go"
	}
	cfg := Config{From: mockSender, FromName: "ATU Ekartoteka", Host: "127.0.0.1", Port: smtpPort}
	svc, _, _ := testService(cfg)
	contents := mockContents(t)
	var dump []mockMail
	for i, content := range contents {
		to := fmt.Sprintf("%s-%d@example.com", prefix, i)
		if got := svc.Send(context.Background(), Message{Type: TypeOther, To: to, Content: content}); !got.OK {
			t.Fatalf("case %d: %+v", i, got)
		}
		mails := fetchMock(t, httpPort, to)
		if len(mails) != 1 {
			t.Fatalf("case %d: %d mails", i, len(mails))
		}
		m := mails[0]
		if m.Subject != content.Subject || crlfToLF(m.HTML) != crlfToLF(content.HTML) || crlfToLF(m.Text) != crlfToLF(content.Text) || m.From != `"ATU Ekartoteka" <`+mockSender+`>` {
			t.Fatalf("case %d: parsed differs\nsubject %q vs %q\nfrom %q\nhtml equal=%v", i, m.Subject, content.Subject, m.From, m.HTML == content.HTML)
		}
		m.To = nil
		dump = append(dump, m)
	}
	if path := os.Getenv("EMAIL_MOCK_DUMP"); path != "" {
		data, _ := json.MarshalIndent(dump, "", " ")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("%d messages round-tripped through the mock", len(contents))
}

func fetchMock(t *testing.T, port int, to string) []mockMail {
	t.Helper()
	url := fmt.Sprintf("http://127.0.0.1:%d/mail?to=%s", port, to)
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	var mails []mockMail
	if err := json.Unmarshal(body, &mails); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	return mails
}

func crlfToLF(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }
