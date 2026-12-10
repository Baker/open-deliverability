package mailboxes

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"log"
	"math/big"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/backend"
	"github.com/emersion/go-imap/backend/memory"
	imapclient "github.com/emersion/go-imap/client"
	"github.com/emersion/go-imap/server"
)

func TestIMAPFindsAMessageByIDAndBySubject(t *testing.T) {
	account := accountFor(t, startIMAP(t))
	account.Folders = map[string]string{"spam": "Junk", "inbox": "INBOX"}

	located, err := (IMAP{}).Find(context.Background(), account, Query{MessageID: "<0000000@localhost/>"})
	if err != nil {
		t.Fatal(err)
	}
	if !located.Found || located.Folder != "INBOX" || located.Hint != "inbox" {
		t.Fatalf("located = %+v", located)
	}
	if len(located.Headers["Subject"]) == 0 || located.Size == 0 || len(located.Flags) == 0 || located.InternalDate.IsZero() {
		t.Fatalf("message metadata = %+v", located)
	}

	bySubject, err := (IMAP{}).Find(context.Background(), account, Query{
		MessageID: "<missing@example.com>",
		Subject:   "A little message, just for you",
		From:      "contact@example.org",
		Since:     time.Now().Add(-48 * time.Hour),
	})
	if err != nil || !bySubject.Found {
		t.Fatalf("subject fallback: found=%v err=%v", bySubject.Found, err)
	}

	missing, err := (IMAP{}).Find(context.Background(), account, Query{MessageID: "<nope@example.com>"})
	if err != nil || missing.Found {
		t.Fatalf("missing message: found=%v err=%v", missing.Found, err)
	}
	if err := (IMAP{}).Ping(context.Background(), account); err != nil {
		t.Fatal(err)
	}
}

func TestIMAPReportsLoginFolderAndDialFailures(t *testing.T) {
	account := accountFor(t, startIMAP(t))
	account.Password = "wrong"
	if err := (IMAP{}).Ping(context.Background(), account); err == nil {
		t.Fatal("bad password should fail")
	}

	account.Password = "password"
	account.Folders = map[string]string{"inbox": "DoesNotExist"}
	if _, err := (IMAP{}).Find(context.Background(), account, Query{MessageID: "<0000000@localhost/>"}); err == nil {
		t.Fatal("a missing folder should fail when nothing else can be searched")
	}

	account.Folders = nil
	located, err := (IMAP{}).Find(context.Background(), account, Query{MessageID: "<0000000@localhost/>"})
	if err != nil || !located.Found || located.Folder != "INBOX" {
		t.Fatalf("default inbox: found=%v folder=%s err=%v", located.Found, located.Folder, err)
	}

	refused := Account{Host: "127.0.0.1", Port: closedPort(t), Encryption: "none", Username: "username", Password: "password"}
	if err := (IMAP{}).Ping(context.Background(), refused); err == nil {
		t.Fatal("a closed port should fail")
	}

	account.Encryption = "starttls"
	if err := (IMAP{}).Ping(context.Background(), account); err == nil {
		t.Fatal("STARTTLS against a plain server should fail")
	}
	account.Encryption = "tls"
	if err := (IMAP{}).Ping(context.Background(), account); err == nil {
		t.Fatal("TLS against a plain server should fail")
	}

	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (IMAP{}).Find(cancelled, account, Query{}); err == nil {
		t.Fatal("a cancelled search should fail")
	}
}

func startIMAP(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return serveIMAP(t, listener, nil)
}

func accountFor(t *testing.T, addr string) Account {
	t.Helper()
	host, portText, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	return Account{Host: host, Port: port, Encryption: "none", Username: "username", Password: "password"}
}

func TestIMAPFailureBranches(t *testing.T) {
	account := accountFor(t, startIMAP(t))
	account.Password = "wrong"
	if _, err := (IMAP{}).Find(context.Background(), account, Query{MessageID: "<0000000@localhost/>"}); err == nil {
		t.Fatal("bad password")
	}
	account.Password = "password"
	account.Port = closedPort(t)
	if _, err := (IMAP{}).Find(context.Background(), account, Query{}); err == nil {
		t.Fatal("closed port")
	}
	account = accountFor(t, startIMAP(t))
	account.Encryption = "starttls"
	account.Port = closedPort(t)
	if err := (IMAP{}).Ping(context.Background(), account); err == nil {
		t.Fatal("STARTTLS dial")
	}

	live := accountFor(t, startIMAP(t))
	ctx := &expireAfter{Context: context.Background(), after: 1}
	if _, err := (IMAP{}).Find(ctx, live, Query{MessageID: "<0000000@localhost/>"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled during the folder walk: %v", err)
	}

	conn := dialed(t, live)
	if _, err := conn.Select("INBOX", true); err != nil {
		t.Fatal(err)
	}
	if _, err := searchIDs(conn, "Subject", []string{"", "no such subject"}, time.Time{}); err != nil {
		t.Fatal(err)
	}
	conn.Logout()
	if _, err := searchIDs(conn, "Subject", []string{"hello"}, time.Time{}); err == nil {
		t.Fatal("search on a closed connection")
	}
	if _, _, err := searchFolder(conn, "inbox", "INBOX", Query{MessageID: "<x@example.com>"}); err == nil {
		t.Fatal("folder search on a closed connection")
	}

	conn = dialed(t, live)
	if _, err := conn.Select("INBOX", true); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := fetchOne(conn, 99, "inbox", "INBOX"); err != nil || ok {
		t.Fatalf("missing sequence: ok=%v err=%v", ok, err)
	}
	conn.Logout()

	if _, err := readHeaders(nil); err != nil {
		t.Fatal(err)
	}
	if headers, err := readHeaders(strings.NewReader("not a header block")); err != nil || len(headers) != 0 {
		t.Fatalf("unparsed headers: %v %v", headers, err)
	}
	if _, err := readHeaders(badReader{}); err == nil {
		t.Fatal("header read error")
	}
}

func TestIMAPUsesTLSWhenTheServerOffersIt(t *testing.T) {
	cert, pool := localCert(t)
	previous := clientTLS
	t.Cleanup(func() { clientTLS = previous })
	clientTLS = func(host string) *tls.Config {
		return &tls.Config{ServerName: host, RootCAs: pool}
	}

	plainListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	plain := serveIMAP(t, plainListener, &tls.Config{Certificates: []tls.Certificate{cert}})
	account := accountFor(t, plain)
	account.Encryption = "starttls"
	if err := (IMAP{}).Ping(context.Background(), account); err != nil {
		t.Fatal(err)
	}

	implicit := startImplicitTLS(t, cert)
	account = accountFor(t, implicit)
	account.Encryption = "tls"
	if err := (IMAP{}).Ping(context.Background(), account); err != nil {
		t.Fatal(err)
	}
}

type expireAfter struct {
	context.Context
	after int
	calls int
}

func (c *expireAfter) Err() error {
	c.calls++
	if c.calls > c.after {
		return context.Canceled
	}
	return nil
}

type badReader struct{}

func (badReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func dialed(t *testing.T, account Account) *imapclient.Client {
	t.Helper()
	conn, err := dial(context.Background(), account)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Logout() })
	if err := conn.Login(account.Username, account.Password); err != nil {
		t.Fatal(err)
	}
	return conn
}

func serveIMAP(t *testing.T, listener net.Listener, tlsConfig *tls.Config) string {
	t.Helper()
	imapServer := server.New(memory.New())
	imapServer.AllowInsecureAuth = true
	imapServer.ErrorLog = log.New(io.Discard, "", 0)
	imapServer.TLSConfig = tlsConfig
	go imapServer.Serve(listener)
	t.Cleanup(func() {
		imapServer.Close()
		listener.Close()
	})
	return listener.Addr().String()
}

func startImplicitTLS(t *testing.T, cert tls.Certificate) string {
	t.Helper()
	listener, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatal(err)
	}
	imapServer := server.New(memory.New())
	imapServer.ErrorLog = log.New(io.Discard, "", 0)
	imapServer.TLSConfig = &tls.Config{Certificates: []tls.Certificate{cert}}
	go imapServer.Serve(listener)
	t.Cleanup(func() {
		imapServer.Close()
		listener.Close()
	})
	return listener.Addr().String()
}

func localCert(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(parsed)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, pool
}

func TestIMAPReportsSearchFetchAndGreetingFailures(t *testing.T) {
	account := accountFor(t, startIMAP(t))
	account.Folders = map[string]string{"spam": "Junk"}
	if _, err := (IMAP{}).Find(context.Background(), account, Query{MessageID: "<missing@example.com>"}); err == nil {
		t.Fatal("every folder failed to open")
	}

	account = accountFor(t, serveScript(t, "subject-error"))
	if _, err := (IMAP{}).Find(context.Background(), account, Query{
		MessageID: "<missing@example.com>",
		Subject:   "hello",
		Since:     time.Now().Add(-48 * time.Hour),
	}); err == nil || !strings.Contains(err.Error(), "bad search") {
		t.Fatalf("subject search error = %v", err)
	}

	account = accountFor(t, serveScript(t, "fetch-error"))
	if _, err := (IMAP{}).Find(context.Background(), account, Query{MessageID: "<hit@example.com>"}); err == nil {
		t.Fatal("fetch should fail")
	}

	account = accountFor(t, serveScript(t, "skip-first"))
	located, err := (IMAP{}).Find(context.Background(), account, Query{MessageID: "<hit@example.com>"})
	if err != nil || !located.Found || located.Folder != "INBOX" {
		t.Fatalf("located = %+v err=%v", located, err)
	}

	plain, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go acceptAndClose(plain)
	t.Cleanup(func() { plain.Close() })
	account = accountFor(t, plain.Addr().String())
	account.Encryption = "starttls"
	if err := (IMAP{}).Ping(context.Background(), account); err == nil {
		t.Fatal("a closed greeting should fail STARTTLS")
	}

	cert, pool := localCert(t)
	previous := clientTLS
	clientTLS = func(host string) *tls.Config {
		return &tls.Config{ServerName: host, RootCAs: pool}
	}
	t.Cleanup(func() { clientTLS = previous })
	secured, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		conn, err := secured.Accept()
		if err != nil {
			return
		}
		_, _ = conn.Write([]byte("nope\r\n"))
		time.Sleep(200 * time.Millisecond)
		conn.Close()
	}()
	t.Cleanup(func() { secured.Close() })
	account = accountFor(t, secured.Addr().String())
	account.Encryption = "tls"
	if err := (IMAP{}).Ping(context.Background(), account); err == nil || strings.Contains(err.Error(), "connection reset") {
		t.Fatalf("implicit TLS greeting error = %v", err)
	}
}

func acceptAndClose(listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
		conn.Close()
	}
}

func serveScript(t *testing.T, mode string) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	imapServer := server.New(scriptBackend{mode: mode})
	imapServer.AllowInsecureAuth = true
	imapServer.ErrorLog = log.New(io.Discard, "", 0)
	go imapServer.Serve(listener)
	t.Cleanup(func() {
		imapServer.Close()
		listener.Close()
	})
	return listener.Addr().String()
}

type scriptBackend struct{ mode string }

func (b scriptBackend) Login(*imap.ConnInfo, string, string) (backend.User, error) {
	return &scriptUser{box: &scriptBox{mode: b.mode}}, nil
}

type scriptUser struct{ box *scriptBox }

func (u *scriptUser) Username() string { return "username" }
func (u *scriptUser) ListMailboxes(bool) ([]backend.Mailbox, error) {
	return []backend.Mailbox{u.box}, nil
}
func (u *scriptUser) GetMailbox(name string) (backend.Mailbox, error) {
	if name != "INBOX" {
		return nil, backend.ErrNoSuchMailbox
	}
	return u.box, nil
}
func (u *scriptUser) CreateMailbox(string) error         { return errors.New("unsupported") }
func (u *scriptUser) DeleteMailbox(string) error         { return errors.New("unsupported") }
func (u *scriptUser) RenameMailbox(string, string) error { return errors.New("unsupported") }
func (u *scriptUser) Logout() error                      { return nil }

type scriptBox struct {
	mode    string
	fetches int
}

func (b *scriptBox) Name() string { return "INBOX" }
func (b *scriptBox) Info() (*imap.MailboxInfo, error) {
	return &imap.MailboxInfo{Delimiter: "/", Name: "INBOX"}, nil
}
func (b *scriptBox) Status(items []imap.StatusItem) (*imap.MailboxStatus, error) {
	status := imap.NewMailboxStatus("INBOX", items)
	status.Flags = []string{}
	status.PermanentFlags = []string{"\\*"}
	status.UnseenSeqNum = 0
	status.Messages = 2
	status.UidNext = 3
	status.UidValidity = 1
	return status, nil
}
func (b *scriptBox) SetSubscribed(bool) error { return nil }
func (b *scriptBox) Check() error             { return nil }
func (b *scriptBox) SearchMessages(_ bool, criteria *imap.SearchCriteria) ([]uint32, error) {
	if b.mode == "subject-error" {
		if criteria != nil && len(criteria.Header["Subject"]) > 0 {
			return nil, errors.New("bad search")
		}
		return nil, nil
	}
	if b.mode == "skip-first" {
		return []uint32{1, 2}, nil
	}
	return []uint32{1}, nil
}
func (b *scriptBox) ListMessages(_ bool, _ *imap.SeqSet, items []imap.FetchItem, ch chan<- *imap.Message) error {
	defer close(ch)
	if b.mode == "fetch-error" {
		return errors.New("fetch failed")
	}
	if b.mode == "skip-first" {
		b.fetches++
		if b.fetches == 1 {
			return nil
		}
		ch <- hitMessage(2, items)
	}
	return nil
}
func (b *scriptBox) CreateMessage([]string, time.Time, imap.Literal) error { return nil }
func (b *scriptBox) UpdateMessagesFlags(bool, *imap.SeqSet, imap.FlagsOp, []string) error {
	return nil
}
func (b *scriptBox) CopyMessages(bool, *imap.SeqSet, string) error { return nil }
func (b *scriptBox) Expunge() error                                { return nil }

func hitMessage(seq uint32, items []imap.FetchItem) *imap.Message {
	msg := imap.NewMessage(seq, items)
	msg.Flags = []string{imap.SeenFlag}
	msg.InternalDate = time.Now()
	msg.Size = 48
	for _, item := range items {
		section, err := imap.ParseBodySectionName(item)
		if err != nil {
			continue
		}
		msg.Body[section] = strings.NewReader("Message-ID: <hit@example.com>\r\nSubject: hi\r\n\r\n")
	}
	return msg
}

func closedPort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	return port
}
