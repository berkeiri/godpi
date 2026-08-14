package proxy

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"godpi/pkg/doh"
	"godpi/pkg/dpi"
)

var bufPool = sync.Pool{
	New: func() interface{} {
		b := make([]byte, 32*1024)
		return &b
	},
}

// Stats holds real-time proxy traffic statistics.
type Stats struct {
	TotalRequests     int64     `json:"totalRequests"`
	BypassedTLS       int64     `json:"bypassedTLS"`
	BypassedHTTP      int64     `json:"bypassedHTTP"`
	ActiveConnections int64     `json:"activeConnections"`
	LastActivity      time.Time `json:"lastActivity"`
}

// Server is the high-performance DPI-evasion proxy server.
type Server struct {
	Addr        string
	Resolver    *doh.Resolver
	DPIOpts     dpi.Options
	listener    net.Listener
	ctx         context.Context
	cancel      context.CancelFunc
	wg          sync.WaitGroup
	DialTimeout time.Duration

	statsMu sync.RWMutex
	stats   Stats
	OnEvent func(eventType string, target string, message string)
}

// NewServer creates a new proxy server instance.
func NewServer(addr string, resolver *doh.Resolver, dpiOpts dpi.Options) *Server {
	ctx, cancel := context.WithCancel(context.Background())
	return &Server{
		Addr:        addr,
		Resolver:    resolver,
		DPIOpts:     dpiOpts,
		ctx:         ctx,
		cancel:      cancel,
		DialTimeout: 6 * time.Second,
	}
}

// GetStats returns a snapshot of proxy traffic metrics.
func (s *Server) GetStats() Stats {
	s.statsMu.RLock()
	defer s.statsMu.RUnlock()
	return s.stats
}

func (s *Server) emitEvent(eventType, target, message string) {
	if s.OnEvent != nil {
		s.OnEvent(eventType, target, message)
	}
}

func (s *Server) incTotal() {
	s.statsMu.Lock()
	s.stats.TotalRequests++
	s.stats.LastActivity = time.Now()
	s.statsMu.Unlock()
}

func (s *Server) incTLS() {
	s.statsMu.Lock()
	s.stats.BypassedTLS++
	s.statsMu.Unlock()
}

func (s *Server) incHTTP() {
	s.statsMu.Lock()
	s.stats.BypassedHTTP++
	s.statsMu.Unlock()
}

func (s *Server) incActive() {
	s.statsMu.Lock()
	s.stats.ActiveConnections++
	s.statsMu.Unlock()
}

func (s *Server) decActive() {
	s.statsMu.Lock()
	if s.stats.ActiveConnections > 0 {
		s.stats.ActiveConnections--
	}
	s.statsMu.Unlock()
}

// Start begins listening and serving connections.
func (s *Server) Start() error {
	l, err := net.Listen("tcp", s.Addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", s.Addr, err)
	}
	s.listener = l

	log.Printf("[+] Proxy listening on http://%s", s.Addr)

	for {
		conn, err := l.Accept()
		if err != nil {
			select {
			case <-s.ctx.Done():
				return nil
			default:
				log.Printf("[-] Accept error: %v", err)
				continue
			}
		}

		s.wg.Add(1)
		go func(c net.Conn) {
			defer s.wg.Done()
			s.handleConnection(c)
		}(conn)
	}
}

// Close gracefully stops the proxy server.
func (s *Server) Close() error {
	s.cancel()
	if s.listener != nil {
		_ = s.listener.Close()
	}
	s.wg.Wait()
	return nil
}

func (s *Server) handleConnection(clientConn net.Conn) {
	defer clientConn.Close()
	s.incActive()
	defer s.decActive()

	// Read initial request with timeout
	_ = clientConn.SetReadDeadline(time.Now().Add(10 * time.Second))
	reader := bufio.NewReader(clientConn)

	req, err := http.ReadRequest(reader)
	if err != nil {
		return
	}
	_ = clientConn.SetReadDeadline(time.Time{}) // Reset deadline

	s.incTotal()

	if req.Method == http.MethodConnect {
		s.handleConnect(clientConn, reader, req)
	} else {
		s.handleDirectHTTP(clientConn, req)
	}
}

func (s *Server) handleConnect(clientConn net.Conn, clientReader *bufio.Reader, req *http.Request) {
	host, portStr, err := net.SplitHostPort(req.Host)
	if err != nil {
		host = req.Host
		portStr = "443"
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		port = 443
	}

	// Resolve target IP using DoH
	ctx, cancel := context.WithTimeout(s.ctx, s.DialTimeout)
	defer cancel()

	ip, err := s.Resolver.Resolve(ctx, host)
	if err != nil {
		log.Printf("[-] DNS resolution failed for %s: %v", host, err)
		s.emitEvent("dns_error", host, fmt.Sprintf("DNS failed: %v", err))
		_, _ = clientConn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
		return
	}

	targetAddr := net.JoinHostPort(ip, strconv.Itoa(port))
	remoteConn, err := net.DialTimeout("tcp", targetAddr, s.DialTimeout)
	if err != nil {
		log.Printf("[-] Dial failed to %s (%s): %v", host, targetAddr, err)
		s.emitEvent("dial_error", host, fmt.Sprintf("Dial failed: %v", err))
		_, _ = clientConn.Write([]byte("HTTP/1.1 504 Gateway Timeout\r\n\r\n"))
		return
	}
	defer remoteConn.Close()

	// Disable Nagle algorithm on both ends for minimal latency
	if tc, ok := remoteConn.(*net.TCPConn); ok {
		_ = tc.SetNoDelay(true)
	}
	if tc, ok := clientConn.(*net.TCPConn); ok {
		_ = tc.SetNoDelay(true)
	}

	// Send 200 Connection Established to client
	_, err = clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))
	if err != nil {
		return
	}

	// Read the first packet from the client (typically TLS ClientHello)
	_ = clientConn.SetReadDeadline(time.Now().Add(5 * time.Second))
	firstBuf := make([]byte, 4096)
	n, err := clientReader.Read(firstBuf)
	if err != nil {
		return
	}
	_ = clientConn.SetReadDeadline(time.Time{})

	initialData := firstBuf[:n]

	// Check if initialData is TLS ClientHello
	if n >= 5 && initialData[0] == dpi.TLSRecordHandshake {
		targetName := host
		info, parseErr := dpi.ParseClientHello(initialData)
		if parseErr == nil && info.ServerName != "" {
			targetName = info.ServerName
			log.Printf("[DPI-BYPASS] TLS Handshake -> %s (split applied)", info.ServerName)
		} else {
			log.Printf("[DPI-BYPASS] TLS Handshake -> %s (split applied)", host)
		}

		s.incTLS()
		s.emitEvent("bypass_tls", targetName, "TLS SNI fragmentation applied")

		// Apply packet fragmentation / evasion
		if err := dpi.SplitAndSendTLS(remoteConn, initialData, s.DPIOpts); err != nil {
			log.Printf("[-] Error sending fragmented TLS: %v", err)
			return
		}
	} else if dpi.IsHTTP(initialData) {
		log.Printf("[DPI-BYPASS] Plain HTTP -> %s (header manipulation applied)", host)
		s.incHTTP()
		s.emitEvent("bypass_http", host, "HTTP header evasion applied")
		if err := dpi.SplitAndSendHTTP(remoteConn, initialData, s.DPIOpts); err != nil {
			return
		}
	} else {
		// Passthrough first packet
		if _, err := remoteConn.Write(initialData); err != nil {
			return
		}
	}

	// Bidirectional zero-copy piping, ensuring any buffered bytes in clientReader are forwarded
	var clientIn io.Reader = clientConn
	if clientReader.Buffered() > 0 {
		clientIn = io.MultiReader(clientReader, clientConn)
	}

	pipeStreams(clientConn, clientIn, remoteConn, remoteConn)
}

func (s *Server) handleDirectHTTP(clientConn net.Conn, req *http.Request) {
	host := req.Host
	if !strings.Contains(host, ":") {
		host = net.JoinHostPort(host, "80")
	}

	hostname, port, _ := net.SplitHostPort(host)
	ctx, cancel := context.WithTimeout(s.ctx, s.DialTimeout)
	defer cancel()

	ip, err := s.Resolver.Resolve(ctx, hostname)
	if err != nil {
		_, _ = clientConn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
		return
	}

	remoteConn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, port), s.DialTimeout)
	if err != nil {
		_, _ = clientConn.Write([]byte("HTTP/1.1 504 Gateway Timeout\r\n\r\n"))
		return
	}
	defer remoteConn.Close()

	if tc, ok := remoteConn.(*net.TCPConn); ok {
		_ = tc.SetNoDelay(true)
	}

	// Write modified HTTP request
	var reqBuf strings.Builder
	req.URL.Scheme = ""
	req.URL.Host = ""
	_ = req.Write(&reqBuf)

	log.Printf("[DPI-BYPASS] Plain HTTP -> %s", req.Host)
	_ = dpi.SplitAndSendHTTP(remoteConn, []byte(reqBuf.String()), s.DPIOpts)

	pipeStreams(clientConn, clientConn, remoteConn, remoteConn)
}

func pipeStreams(c1 net.Conn, r1 io.Reader, c2 net.Conn, r2 io.Reader) {
	var wg sync.WaitGroup
	wg.Add(2)

	// Copy from client to remote
	go func() {
		defer wg.Done()
		bufPtr := bufPool.Get().(*[]byte)
		defer bufPool.Put(bufPtr)

		_, _ = io.CopyBuffer(c2, r1, *bufPtr)
		if tc, ok := c2.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()

	// Copy from remote to client
	go func() {
		defer wg.Done()
		bufPtr := bufPool.Get().(*[]byte)
		defer bufPool.Put(bufPtr)

		_, _ = io.CopyBuffer(c1, r2, *bufPtr)
		if tc, ok := c1.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()

	wg.Wait()
}
