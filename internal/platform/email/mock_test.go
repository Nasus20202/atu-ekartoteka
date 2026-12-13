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

	"github.com/stretchr/testify/require"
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
	t.Parallel()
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
		got := svc.Send(context.Background(), Message{Type: TypeOther, To: to, Content: content})
		require.True(t, got.OK, "case %d: %+v", i, got)
		mails := fetchMock(t, httpPort, to)
		require.Equal(t, 1, len(mails), "case %d: %d mails", i, len(mails))
		m := mails[0]
		require.Equal(t, content.Subject, m.Subject, "case %d: parsed differs\nsubject %q vs %q\nfrom %q\nhtml equal=%v", i, m.Subject, content.Subject, m.From, m.HTML == content.HTML)
		require.Equal(t, crlfToLF(content.HTML), crlfToLF(m.HTML), "case %d: parsed differs\nsubject %q vs %q\nfrom %q\nhtml equal=%v", i, m.Subject, content.Subject, m.From, m.HTML == content.HTML)
		require.Equal(t, crlfToLF(content.Text), crlfToLF(m.Text), "case %d: parsed differs\nsubject %q vs %q\nfrom %q\nhtml equal=%v", i, m.Subject, content.Subject, m.From, m.HTML == content.HTML)
		require.Equal(t, `"ATU Ekartoteka" <`+mockSender+`>`, m.From, "case %d: parsed differs\nsubject %q vs %q\nfrom %q\nhtml equal=%v", i, m.Subject, content.Subject, m.From, m.HTML == content.HTML)
		m.To = nil
		dump = append(dump, m)
	}
	if path := os.Getenv("EMAIL_MOCK_DUMP"); path != "" {
		data, _ := json.MarshalIndent(dump, "", " ")
		err := os.WriteFile(path, data, 0o600)
		require.NoError(t, err)
	}
	t.Logf("%d messages round-tripped through the mock", len(contents))
}

func fetchMock(t *testing.T, port int, to string) []mockMail {
	t.Helper()
	url := fmt.Sprintf("http://127.0.0.1:%d/mail?to=%s", port, to)
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	var mails []mockMail
	err = json.Unmarshal(body, &mails)
	require.NoError(t, err, "decode %s: %v", body, err)
	return mails
}

func crlfToLF(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }
