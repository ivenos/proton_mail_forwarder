package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"errors"
	"io"
	"log"
	"net"
	"os"
	"sync"
	"time"

	"github.com/ProtonMail/go-proton-api"
	"github.com/emersion/go-sasl"
	"github.com/emersion/go-smtp"
	"golang.org/x/net/netutil"
)

const (
	checkInterval  = time.Hour
	maxConnections = 100
	maxMessages    = 10
)

var (
	errAuthRequired = &smtp.SMTPError{Code: 530, EnhancedCode: smtp.EnhancedCode{5, 7, 0}, Message: "Authentication required"}
	errStopping     = &smtp.SMTPError{Code: 421, EnhancedCode: smtp.EnhancedCode{4, 3, 2}, Message: "Shutting down, try again later"}
	errUnread       = &smtp.SMTPError{Code: 451, EnhancedCode: smtp.EnhancedCode{4, 4, 2}, Message: "The message did not arrive in full, try again later"}
)

func serve(ctx context.Context, cfg config, m *proton.Manager) error {
	defer m.Close()

	listener, err := net.Listen("tcp", cfg.listen)
	if err != nil {
		return err
	}
	return serveOn(ctx, cfg, m, listener)
}

func serveOn(ctx context.Context, cfg config, m *proton.Manager, listener net.Listener) error {
	mb := newMailbox(m, cfg)
	mb.setStatus(errors.New("starting"))
	lockWait := 3 * time.Second
	defer func() {
		close(mb.stopping)
		closing, cancel := context.WithTimeout(context.Background(), lockWait)
		defer cancel()
		if mb.acquire(closing) == nil {
			mb.disconnect()
			mb.release()
		}
	}()

	b := &backend{mb: mb, cfg: cfg, messages: make(chan struct{}, maxMessages)}
	server := smtp.NewServer(b)
	server.Domain, _ = os.Hostname()
	server.MaxMessageBytes = cfg.maxSize
	server.MaxLineLength = int(cfg.maxSize)
	server.MaxRecipients = 50
	server.ReadTimeout = cfg.readTimeout
	server.WriteTimeout = time.Minute
	server.AllowInsecureAuth = true
	server.EnableSMTPUTF8 = true

	background, stop := context.WithCancel(ctx)
	defer stop()
	mb.resumeRemovals()
	go keepSignedIn(background, mb, cfg)

	served := make(chan error, 1)
	go func() { served <- server.Serve(noChunking{netutil.LimitListener(listener, maxConnections)}) }()
	log.Printf("proton_mail_forwarder %s listening on %s", version, listener.Addr())

	select {
	case <-ctx.Done():
	case err := <-served:
		if errors.Is(err, smtp.ErrServerClosed) {
			return nil
		}
		return err
	}

	// Docker kills the container 10 s after SIGTERM.
	stopped := time.Now()
	shutdown, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	drained := b.drain(shutdown)
	server.Close()
	<-served

	if drained {
		removed := make(chan struct{})
		go func() { mb.removals.Wait(); close(removed) }()
		select {
		case <-removed:
		case <-shutdown.Done():
		}
	}
	lockWait = min(lockWait, 9*time.Second-time.Since(stopped))
	return nil
}

func keepSignedIn(ctx context.Context, mb *mailbox, cfg config) {
	for {
		err := mb.check(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("check session: %v", err)
		}

		// Timers stand still while the machine sleeps and don't follow a corrected clock.
		start, wait := time.Now(), nextCheck(err, cfg)
		for time.Since(start) < wait && time.Now().Round(0).Sub(start.Round(0)) < wait {
			select {
			case <-ctx.Done():
				return
			case <-time.After(min(wait-time.Since(start), time.Minute)):
			}
		}
	}
}

func nextCheck(err error, cfg config) time.Duration {
	if err == nil || errors.Is(err, errTokenRefused) {
		return cfg.checkEvery
	}
	return cfg.retryEvery
}

// noChunking leaves CHUNKING out of the EHLO reply: go-smtp takes a chunk cut off by a lost connection for complete (emersion/go-smtp#333).
type noChunking struct{ net.Listener }

func (l noChunking) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return noChunkingConn{conn}, nil
}

type noChunkingConn struct{ net.Conn }

func (c noChunkingConn) Write(p []byte) (int, error) {
	if string(p) == "250-CHUNKING\r\n" {
		return len(p), nil
	}
	return c.Conn.Write(p)
}

type backend struct {
	mb       *mailbox
	cfg      config
	messages chan struct{}

	mu       sync.Mutex
	stopping bool
}

func (b *backend) NewSession(c *smtp.Conn) (smtp.Session, error) {
	s := &smtpSession{backend: b, conn: c}
	if b.cfg.username == "" {
		return s, nil
	}
	return &smtpAuthSession{smtpSession: s}, nil
}

// drain refuses new messages and waits until the sessions in the middle of one have replied.
func (b *backend) drain(ctx context.Context) bool {
	b.mu.Lock()
	b.stopping = true
	b.mu.Unlock()

	for {
		if len(b.messages) == 0 {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(50 * time.Millisecond):
		}
	}
}

type smtpSession struct {
	backend    *backend
	conn       *smtp.Conn
	authed     bool
	busy       bool
	recipients []string
}

func (s *smtpSession) Mail(_ string, _ *smtp.MailOptions) error {
	if s.backend.cfg.username != "" && !s.authed {
		return errAuthRequired
	}
	s.backend.mu.Lock()
	busy := s.busy
	s.backend.mu.Unlock()
	if busy {
		return nil
	}
	s.backend.messages <- struct{}{}
	s.backend.mu.Lock()
	defer s.backend.mu.Unlock()
	if s.backend.stopping {
		<-s.backend.messages
		return errStopping
	}
	s.busy = true
	return nil
}

func (s *smtpSession) Rcpt(to string, _ *smtp.RcptOptions) error {
	s.recipients = append(s.recipients, to)
	return nil
}

func (s *smtpSession) Data(r io.Reader) error {
	literal, err := io.ReadAll(&readDeadline{r: r, conn: s.conn.Conn(), timeout: s.backend.cfg.readTimeout})
	if err != nil {
		if errors.As(err, new(*smtp.SMTPError)) {
			return err
		}
		return errUnread
	}
	literal = unstuff(literal)

	ctx, cancel := context.WithTimeout(context.Background(), s.backend.cfg.deliveryTimeout)
	defer cancel()

	id, err := s.backend.mb.deliver(ctx, s.recipients, literal)
	if err != nil {
		log.Printf("deliver: %v", err)
		return smtpError(err)
	}

	log.Printf("sent message %s", id)
	return nil
}

// unstuff drops the dot that Python's smtplib adds to a line after a bare line feed, too. go-smtp drops it only after CRLF.
func unstuff(literal []byte) []byte {
	out := make([]byte, 0, len(literal))
	for i, c := range literal {
		if c == '.' && bytes.HasSuffix(literal[:i], []byte("\n.")) && !bytes.HasSuffix(literal[:i], []byte("\r\n.")) {
			continue
		}
		out = append(out, c)
	}
	return out
}

// go-smtp sets one read deadline for the whole DATA transfer.
type readDeadline struct {
	r       io.Reader
	conn    net.Conn
	timeout time.Duration
}

func (d *readDeadline) Read(p []byte) (int, error) {
	if len(p) > 4096 {
		p = p[:4096]
	}
	if d.timeout > 0 {
		d.conn.SetReadDeadline(time.Now().Add(d.timeout))
	}
	return d.r.Read(p)
}

func (s *smtpSession) Reset() {
	s.idle()
	s.recipients = nil
}

func (s *smtpSession) Logout() error {
	s.idle()
	return nil
}

func (s *smtpSession) idle() {
	s.backend.mu.Lock()
	defer s.backend.mu.Unlock()
	if s.busy {
		s.busy = false
		<-s.backend.messages
	}
}

type smtpAuthSession struct {
	*smtpSession
}

func (s *smtpAuthSession) AuthMechanisms() []string { return []string{sasl.Plain} }

func (s *smtpAuthSession) Auth(mech string) (sasl.Server, error) {
	if mech != sasl.Plain {
		return nil, smtp.ErrAuthUnknownMechanism
	}
	return sasl.NewPlainServer(func(_, username, password string) error {
		userOK := subtle.ConstantTimeCompare([]byte(username), []byte(s.backend.cfg.username))
		passOK := subtle.ConstantTimeCompare([]byte(password), []byte(s.backend.cfg.password))
		if userOK&passOK != 1 {
			return &smtp.SMTPError{Code: 535, EnhancedCode: smtp.EnhancedCode{5, 7, 8}, Message: "Invalid credentials"}
		}
		s.authed = true
		return nil
	}), nil
}

func smtpError(err error) error {
	switch {
	case errors.Is(err, errRefused):
		return &smtp.SMTPError{Code: 554, EnhancedCode: smtp.EnhancedCode{5, 6, 0}, Message: "Proton Mail refused the message"}
	case errors.Is(err, errNotSignedIn):
		return &smtp.SMTPError{Code: 451, EnhancedCode: smtp.EnhancedCode{4, 3, 0}, Message: "Not signed in to Proton Mail"}
	case errors.Is(err, errTokenRefused):
		return &smtp.SMTPError{Code: 451, EnhancedCode: smtp.EnhancedCode{4, 7, 0}, Message: "Proton Mail refused the SMTP token"}
	case errors.Is(err, errEnvelopeRefused):
		return &smtp.SMTPError{Code: 451, EnhancedCode: smtp.EnhancedCode{4, 7, 0}, Message: "Proton Mail refused the sender or the recipient"}
	default:
		return &smtp.SMTPError{Code: 451, EnhancedCode: smtp.EnhancedCode{4, 3, 0}, Message: "Delivery failed, try again later"}
	}
}
