package dpi

import (
	"bytes"
	"net"
	"strings"
	"time"
)

// Mode defines the DPI evasion strategy.
type Mode int

const (
	// ModeChunked splits the entire ClientHello into small TCP chunks (Recommended default).
	ModeChunked Mode = iota
	// ModeSNISplit splits the packet at the TLS header AND inside the SNI domain name.
	ModeSNISplit
	// ModeHeaderSplit splits only the first 2-5 bytes of the TLS record.
	ModeHeaderSplit
)

// Options holds configuration for packet splitting and manipulation.
type Options struct {
	Mode         Mode
	SplitOffset  int           // Custom split offset (if > 0)
	ChunkSize    int           // Chunk size for chunked mode (default: 20)
	Delay        time.Duration // Delay between chunk writes (e.g., 2ms)
	FakePacket   bool          // Whether to send a fake HTTP/TLS segment first
	HTTPModHost  bool          // Whether to randomize HTTP Host header case (e.g., hOsT)
	HTTPAddSpace bool          // Add extra space in HTTP request line (GET  / HTTP/1.1)
}

// DefaultOptions returns the recommended default evasion settings.
func DefaultOptions() Options {
	return Options{
		Mode:         ModeChunked,
		SplitOffset:  0,
		ChunkSize:    20,
		Delay:        2 * time.Millisecond,
		FakePacket:   false,
		HTTPModHost:  true,
		HTTPAddSpace: true,
	}
}

// SplitAndSendTLS splits a TLS ClientHello packet and writes it to the remote TCP connection.
func SplitAndSendTLS(conn net.Conn, data []byte, opts Options) error {
	// Enable TCP_NODELAY to ensure packets are flushed immediately without Nagle buffering
	if tcpConn, ok := conn.(*net.TCPConn); ok {
		_ = tcpConn.SetNoDelay(true)
	}

	// If fake packet injection is enabled, send fake TLS record with wrong version/data first
	if opts.FakePacket {
		fake := []byte{0x16, 0x03, 0x01, 0x00, 0x05, 0x00, 0x00, 0x00, 0x00, 0x00}
		_, _ = conn.Write(fake)
		if opts.Delay > 0 {
			time.Sleep(opts.Delay)
		}
	}

	// Custom split offset override
	if opts.SplitOffset > 0 && opts.SplitOffset < len(data) {
		if _, err := conn.Write(data[:opts.SplitOffset]); err != nil {
			return err
		}
		if opts.Delay > 0 {
			time.Sleep(opts.Delay)
		}
		_, err := conn.Write(data[opts.SplitOffset:])
		return err
	}

	switch opts.Mode {
	case ModeChunked:
		chunkSize := opts.ChunkSize
		if chunkSize <= 0 {
			chunkSize = 20
		}
		return sendInChunks(conn, data, chunkSize, opts.Delay)

	case ModeHeaderSplit:
		split := 2
		if len(data) > split {
			if _, err := conn.Write(data[:split]); err != nil {
				return err
			}
			if opts.Delay > 0 {
				time.Sleep(opts.Delay)
			}
			_, err := conn.Write(data[split:])
			return err
		}

	case ModeSNISplit:
		info, err := ParseClientHello(data)
		if err == nil && info.IsTLS && info.SNIOffset > 0 && info.SNILength > 1 {
			// Multi-split: split first 2 bytes (record), then middle of SNI, then rest
			p1 := 2
			p2 := info.SNIOffset + (info.SNILength / 2)

			if p1 < p2 && p2 < len(data) {
				if _, err := conn.Write(data[:p1]); err != nil {
					return err
				}
				if opts.Delay > 0 {
					time.Sleep(opts.Delay)
				}
				if _, err := conn.Write(data[p1:p2]); err != nil {
					return err
				}
				if opts.Delay > 0 {
					time.Sleep(opts.Delay)
				}
				_, err := conn.Write(data[p2:])
				return err
			}
		}
		// Fallback to chunked
		return sendInChunks(conn, data, 20, opts.Delay)
	}

	return sendInChunks(conn, data, 20, opts.Delay)
}

func sendInChunks(conn net.Conn, data []byte, chunkSize int, delay time.Duration) error {
	if chunkSize <= 0 {
		chunkSize = 20
	}
	for i := 0; i < len(data); i += chunkSize {
		end := i + chunkSize
		if end > len(data) {
			end = len(data)
		}
		if _, err := conn.Write(data[i:end]); err != nil {
			return err
		}
		if delay > 0 && end < len(data) {
			time.Sleep(delay)
		}
	}
	return nil
}

// ManipulateHTTP modifies HTTP plaintext headers to evade HTTP DPI filters.
func ManipulateHTTP(data []byte, opts Options) []byte {
	if !IsHTTP(data) {
		return data
	}

	reqStr := string(data)

	// Modify "Host:" header to mixed case (e.g. "hoSt:")
	if opts.HTTPModHost {
		lines := strings.Split(reqStr, "\r\n")
		for i, line := range lines {
			if strings.HasPrefix(strings.ToLower(line), "host:") {
				val := strings.TrimSpace(line[5:])
				lines[i] = "hoSt: " + val
				break
			}
		}
		reqStr = strings.Join(lines, "\r\n")
	}

	// Add extra space after HTTP method: "GET / HTTP/1.1" -> "GET  / HTTP/1.1"
	if opts.HTTPAddSpace {
		if strings.HasPrefix(reqStr, "GET /") {
			reqStr = strings.Replace(reqStr, "GET /", "GET  /", 1)
		} else if strings.HasPrefix(reqStr, "POST /") {
			reqStr = strings.Replace(reqStr, "POST /", "POST  /", 1)
		} else if strings.HasPrefix(reqStr, "HEAD /") {
			reqStr = strings.Replace(reqStr, "HEAD /", "HEAD  /", 1)
		}
	}

	return []byte(reqStr)
}

// SplitAndSendHTTP sends HTTP data with evasion modifications.
func SplitAndSendHTTP(conn net.Conn, data []byte, opts Options) error {
	if tcpConn, ok := conn.(*net.TCPConn); ok {
		_ = tcpConn.SetNoDelay(true)
	}

	modified := ManipulateHTTP(data, opts)

	// Split HTTP request after the method line
	splitPoint := bytes.Index(modified, []byte("\r\n"))
	if splitPoint > 0 && splitPoint+2 < len(modified) {
		if _, err := conn.Write(modified[:splitPoint+2]); err != nil {
			return err
		}
		if opts.Delay > 0 {
			time.Sleep(opts.Delay)
		}
		_, err := conn.Write(modified[splitPoint+2:])
		return err
	}

	_, err := conn.Write(modified)
	return err
}
