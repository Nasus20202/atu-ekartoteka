package email

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"math/big"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type capturedMail struct {
	From, To, Data string
	AuthLine       string
}

type fakeServer struct {
	t         *testing.T
	listener  net.Listener
	implicit  bool
	starttls  bool
	advertise string
	rejectRcp bool
	cert      tls.Certificate
	mu        sync.Mutex
	mails     []capturedMail
	commands  []string
}

func selfSigned(t *testing.T) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		DNSNames: []string{"localhost"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func startFakeServer(t *testing.T, configure func(*fakeServer)) *fakeServer {
	t.Helper()
	s := &fakeServer{t: t, cert: selfSigned(t), advertise: "AUTH PLAIN LOGIN"}
	configure(s)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	s.listener = listener
	t.Cleanup(func() { _ = listener.Close() })
	go s.accept()
	return s
}

func (s *fakeServer) port() int { return s.listener.Addr().(*net.TCPAddr).Port }

func (s *fakeServer) accept() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		go s.serve(conn)
	}
}

func (s *fakeServer) record(line string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.commands = append(s.commands, line)
}

func (s *fakeServer) received() []capturedMail {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]capturedMail(nil), s.mails...)
}

func (s *fakeServer) seen(prefix string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.commands {
		if strings.HasPrefix(c, prefix) {
			return true
		}
	}
	return false
}

func (s *fakeServer) serve(raw net.Conn) {
	defer func() { _ = raw.Close() }()
	conn := raw
	if s.implicit {
		conn = tls.Server(raw, &tls.Config{Certificates: []tls.Certificate{s.cert}, MinVersion: tls.VersionTLS12})
	}
	r, w := bufio.NewReader(conn), conn
	reply := func(text string) { _, _ = w.Write([]byte(text + "\r\n")) }
	reply("220 fake ESMTP")
	var mail capturedMail
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		s.record(line)
		switch strings.ToUpper(strings.Fields(line + " x")[0]) {
		case "EHLO":
			lines := []string{"250-fake", "250-8BITMIME"}
			if s.starttls {
				if _, ok := conn.(*tls.Conn); !ok {
					lines = append(lines, "250-STARTTLS")
				}
			}
			if s.advertise != "" {
				lines = append(lines, "250-"+s.advertise)
			}
			lines[len(lines)-1] = "250 " + strings.TrimPrefix(lines[len(lines)-1], "250-")
			reply(strings.Join(lines, "\r\n"))
		case "STARTTLS":
			reply("220 go ahead")
			secured := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{s.cert}, MinVersion: tls.VersionTLS12})
			conn, r, w = secured, bufio.NewReader(secured), secured
		case "AUTH":
			mail.AuthLine = line
			reply("235 ok")
		case "MAIL":
			mail.From = line
			reply("250 ok")
		case "RCPT":
			if s.rejectRcp {
				reply("550 no such user")
				continue
			}
			mail.To = line
			reply("250 ok")
		case "DATA":
			reply("354 go")
			var data strings.Builder
			for {
				l, err := r.ReadString('\n')
				if err != nil || l == ".\r\n" {
					break
				}
				data.WriteString(strings.TrimPrefix(l, "."))
			}
			mail.Data = data.String()
			s.mu.Lock()
			s.mails = append(s.mails, mail)
			s.mu.Unlock()
			mail = capturedMail{}
			reply("250 queued")
		case "QUIT":
			reply("221 bye")
			return
		default:
			reply("250 ok")
		}
	}
}

func plainCredentials(user, pass string) string {
	return base64.StdEncoding.EncodeToString([]byte("\x00" + user + "\x00" + pass))
}
