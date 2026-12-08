// Package direct connects two devices straight to each other over UDP,
// across their routers: each learns its public address with STUN, they
// swap addresses through the rendezvous Worker, both send to each other
// at once so their routers let the other in (hole punching), and they
// talk QUIC over the opened path. The channel on top is still the Noise
// one: QUIC's TLS here only frames the stream and isn't trusted.
//
// It fails on networks whose routers give every destination a different
// port (symmetric NAT, common on mobile carriers' CGNAT); then the
// devices can't reach each other away from the local network.
package direct

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"math/big"
	"net"
	"strconv"
	"sync"
	"time"

	"github.com/quic-go/quic-go"
)

// alpn names the protocol inside QUIC.
const alpn = "gocode-remote/1"

// IncludeLoopback adds 127.0.0.1 to the candidates, for tests on one
// machine.
var IncludeLoopback = false

// Endpoint is a UDP socket that does STUN, punching and QUIC.
type Endpoint struct {
	conn *net.UDPConn
	tr   *quic.Transport
	// stun gets STUN answers, read from the socket between QUIC packets.
	stunMu sync.Mutex
	stun   map[[12]byte]chan *net.UDPAddr
	stop   context.CancelFunc
}

// Open makes an endpoint on a free UDP port.
func Open() (*Endpoint, error) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	e := &Endpoint{conn: conn, tr: &quic.Transport{Conn: conn}, stun: map[[12]byte]chan *net.UDPAddr{}, stop: cancel}
	go e.readOthers(ctx)
	return e, nil
}

// Close closes the socket and every connection on it.
func (e *Endpoint) Close() error {
	e.stop()
	err := e.tr.Close()
	e.conn.Close()
	return err
}

// readOthers takes the packets that aren't QUIC: STUN answers, and the
// other device's punches, which only open the way and are dropped.
func (e *Endpoint) readOthers(ctx context.Context) {
	buf := make([]byte, 1500)
	for {
		n, _, err := e.tr.ReadNonQUICPacket(ctx, buf)
		if err != nil {
			return
		}
		if !isSTUN(buf[:n]) {
			continue
		}
		id := [12]byte(buf[8:20])
		e.stunMu.Lock()
		reply := e.stun[id]
		e.stunMu.Unlock()
		if addr, ok := parseSTUN(buf[:n], id); ok && reply != nil {
			select {
			case reply <- addr:
			default:
			}
		}
	}
}

// Candidates are the addresses the other device may reach this one at:
// on its local networks, and its public address if STUN finds it.
func (e *Endpoint) Candidates(ctx context.Context) []string {
	port := e.conn.LocalAddr().(*net.UDPAddr).Port
	var out []string
	if public, err := e.public(ctx); err == nil {
		out = append(out, public.String())
	}
	for _, ip := range localIPs() {
		out = append(out, net.JoinHostPort(ip, strconv.Itoa(port)))
	}
	if IncludeLoopback {
		out = append(out, net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	}
	return out
}

// public asks the STUN servers for this socket's public address.
func (e *Endpoint) public(ctx context.Context) (*net.UDPAddr, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	for _, server := range stunServers {
		addr, err := net.ResolveUDPAddr("udp4", server)
		if err != nil {
			continue
		}
		msg, id := stunRequest()
		reply := make(chan *net.UDPAddr, 1)
		e.stunMu.Lock()
		e.stun[id] = reply
		e.stunMu.Unlock()
		_, _ = e.tr.WriteTo(msg, addr)
		select {
		case got := <-reply:
			e.forget(id)
			return got, nil
		case <-time.After(700 * time.Millisecond):
			e.forget(id)
		case <-ctx.Done():
			e.forget(id)
			return nil, ctx.Err()
		}
	}
	return nil, errors.New("no STUN server answered")
}

func (e *Endpoint) forget(id [12]byte) {
	e.stunMu.Lock()
	delete(e.stun, id)
	e.stunMu.Unlock()
}

// Punch sends a few packets to each of the other device's candidates, so
// this side's router lets its packets in.
func (e *Endpoint) Punch(candidates []string) {
	var addrs []*net.UDPAddr
	for _, c := range candidates {
		if addr, err := net.ResolveUDPAddr("udp4", c); err == nil {
			addrs = append(addrs, addr)
		}
	}
	go func() {
		for range 5 {
			for _, addr := range addrs {
				_, _ = e.tr.WriteTo([]byte("gocode-punch"), addr)
			}
			time.Sleep(150 * time.Millisecond)
		}
	}()
}

// Listen accepts the other devices' connections, each as one stream.
func (e *Endpoint) Listen() (*Listener, error) {
	tlsConf, err := selfSigned()
	if err != nil {
		return nil, err
	}
	ln, err := e.tr.Listen(tlsConf, &quic.Config{KeepAlivePeriod: 15 * time.Second})
	if err != nil {
		return nil, err
	}
	return &Listener{ln: ln}, nil
}

// Listener takes connections punched through to this endpoint.
type Listener struct{ ln *quic.Listener }

// Accept waits for the next device and returns its stream.
// A connection that opens no stream soon is dropped, so it can't hold up
// the devices behind it.
func (l *Listener) Accept(ctx context.Context) (io.ReadWriteCloser, error) {
	for {
		conn, err := l.ln.Accept(ctx)
		if err != nil {
			return nil, err
		}
		sctx, cancel := context.WithTimeout(ctx, streamWait)
		stream, err := conn.AcceptStream(sctx)
		cancel()
		if err == nil {
			return &streamConn{stream: stream, conn: conn}, nil
		}
		conn.CloseWithError(0, "")
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
}

// streamWait bounds the wait for a new connection's first stream.
const streamWait = 10 * time.Second

// Close stops accepting.
func (l *Listener) Close() error { return l.ln.Close() }

// Dial connects to the first of candidates that answers.
func (e *Endpoint) Dial(ctx context.Context, candidates []string) (io.ReadWriteCloser, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make(chan dialResult, len(candidates))
	tlsConf := &tls.Config{InsecureSkipVerify: true, NextProtos: []string{alpn}} //nolint:gosec // Noise authenticates the peer
	tries := 0
	for _, c := range candidates {
		addr, err := net.ResolveUDPAddr("udp4", c)
		if err != nil {
			continue
		}
		tries++
		go func() {
			conn, err := e.tr.Dial(ctx, addr, tlsConf, &quic.Config{KeepAlivePeriod: 15 * time.Second})
			results <- dialResult{conn, err}
		}()
	}
	var last error = errors.New("no address to try")
	for ; tries > 0; tries-- {
		r := <-results
		if r.err != nil {
			last = r.err
			continue
		}
		cancel() // the others stop trying
		go drain(results, tries-1)
		stream, err := r.conn.OpenStreamSync(context.Background())
		if err != nil {
			r.conn.CloseWithError(0, "")
			return nil, err
		}
		return &streamConn{stream: stream, conn: r.conn}, nil
	}
	return nil, last
}

// dialResult is one candidate's dial.
type dialResult struct {
	conn *quic.Conn
	err  error
}

// drain closes the connections that won after another already did.
func drain(results <-chan dialResult, left int) {
	for ; left > 0; left-- {
		if r := <-results; r.conn != nil {
			r.conn.CloseWithError(0, "")
		}
	}
}

// streamConn is a QUIC stream as a plain stream; closing it closes its
// connection.
type streamConn struct {
	stream *quic.Stream
	conn   *quic.Conn
}

func (s *streamConn) Read(p []byte) (int, error)  { return s.stream.Read(p) }
func (s *streamConn) Write(p []byte) (int, error) { return s.stream.Write(p) }
func (s *streamConn) Close() error {
	s.stream.Close()
	return s.conn.CloseWithError(0, "")
}

// selfSigned makes a throwaway certificate: QUIC needs one, but devices
// trust each other through the Noise handshake, not TLS.
func selfSigned() (*tls.Config, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour),
		NotAfter: time.Now().Add(365 * 24 * time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	return &tls.Config{NextProtos: []string{alpn},
		Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}, nil
}

// localIPs are this device's private IPv4 addresses.
func localIPs() []string {
	var out []string
	ifaces, _ := net.Interfaces()
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.To4() != nil && ipnet.IP.IsPrivate() {
				out = append(out, ipnet.IP.String())
			}
		}
	}
	return out
}
