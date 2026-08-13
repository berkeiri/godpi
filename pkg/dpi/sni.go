package dpi

import (
	"bytes"
	"encoding/binary"
	"errors"
)

// TLS Record and Handshake constants
const (
	TLSRecordHandshake = 0x16
	TLSHandshakeClientHello = 0x01
	TLSExtensionServerName  = 0x0000
)

// ClientHelloInfo contains details about a parsed TLS ClientHello packet.
type ClientHelloInfo struct {
	ServerName     string
	SNIOffset      int // Byte offset in the raw packet where the SNI hostname begins
	SNILength      int // Length of the SNI hostname in bytes
	PayloadLength  int // Total length of the ClientHello record
	IsTLS          bool
}

var (
	ErrNotTLS           = errors.New("not a TLS handshake packet")
	ErrIncompletePacket = errors.New("incomplete TLS packet")
	ErrSNINotFound      = errors.New("SNI extension not found")
)

// ParseClientHello parses a byte buffer and extracts TLS ClientHello SNI information.
func ParseClientHello(data []byte) (*ClientHelloInfo, error) {
	if len(data) < 5 {
		return nil, ErrIncompletePacket
	}

	// Check TLS record header: Record Type == 0x16 (Handshake)
	if data[0] != TLSRecordHandshake {
		return nil, ErrNotTLS
	}

	// TLS Record Version: data[1], data[2] (e.g. 0x03, 0x01 or 0x03, 0x03)
	recordLen := int(binary.BigEndian.Uint16(data[3:5]))
	if len(data) < 5+recordLen {
		// Even if truncated, we may still be able to parse if we have enough bytes
	}

	pos := 5
	if len(data) <= pos {
		return nil, ErrIncompletePacket
	}

	// Handshake Type == 0x01 (ClientHello)
	if data[pos] != TLSHandshakeClientHello {
		return nil, ErrNotTLS
	}
	pos++

	if len(data) < pos+3 {
		return nil, ErrIncompletePacket
	}
	// Handshake length (3 bytes)
	_ = int(data[pos])<<16 | int(data[pos+1])<<8 | int(data[pos+2])
	pos += 3

	// Client Version (2 bytes)
	pos += 2

	// Random (32 bytes)
	pos += 32
	if len(data) < pos+1 {
		return nil, ErrIncompletePacket
	}

	// Session ID length (1 byte)
	sessionIDLen := int(data[pos])
	pos += 1 + sessionIDLen
	if len(data) < pos+2 {
		return nil, ErrIncompletePacket
	}

	// Cipher Suites length (2 bytes)
	cipherSuitesLen := int(binary.BigEndian.Uint16(data[pos : pos+2]))
	pos += 2 + cipherSuitesLen
	if len(data) < pos+1 {
		return nil, ErrIncompletePacket
	}

	// Compression Methods length (1 byte)
	compLen := int(data[pos])
	pos += 1 + compLen
	if len(data) < pos+2 {
		return nil, ErrIncompletePacket
	}

	// Extensions length (2 bytes)
	extLen := int(binary.BigEndian.Uint16(data[pos : pos+2]))
	pos += 2

	extEnd := pos + extLen
	if extEnd > len(data) {
		extEnd = len(data)
	}

	// Iterate through TLS extensions
	for pos+4 <= extEnd {
		extType := binary.BigEndian.Uint16(data[pos : pos+2])
		extDataLen := int(binary.BigEndian.Uint16(data[pos+2 : pos+4]))
		pos += 4

		if extType == TLSExtensionServerName {
			// SNI extension structure:
			// 2 bytes: Server Name List Length
			// 1 byte:  Server Name Type (0 = host_name)
			// 2 bytes: Host Name Length
			// N bytes: Host Name
			if pos+5 <= extEnd {
				_ = binary.BigEndian.Uint16(data[pos : pos+2]) // list length
				nameType := data[pos+2]
				if nameType == 0 { // host_name
					nameLen := int(binary.BigEndian.Uint16(data[pos+3 : pos+5]))
					nameStart := pos + 5
					if nameStart+nameLen <= len(data) {
						serverName := string(data[nameStart : nameStart+nameLen])
						return &ClientHelloInfo{
							ServerName:    serverName,
							SNIOffset:     nameStart,
							SNILength:     nameLen,
							PayloadLength: len(data),
							IsTLS:         true,
						}, nil
					}
				}
			}
		}

		pos += extDataLen
	}

	return &ClientHelloInfo{
		ServerName:    "",
		SNIOffset:     0,
		SNILength:     0,
		PayloadLength: len(data),
		IsTLS:         true,
	}, ErrSNINotFound
}

// IsHTTP checks if the payload appears to be a plaintext HTTP request.
func IsHTTP(data []byte) bool {
	methods := [][]byte{
		[]byte("GET "),
		[]byte("POST "),
		[]byte("HEAD "),
		[]byte("PUT "),
		[]byte("DELETE "),
		[]byte("OPTIONS "),
		[]byte("CONNECT "),
		[]byte("TRACE "),
		[]byte("PATCH "),
	}
	for _, m := range methods {
		if bytes.HasPrefix(data, m) {
			return true
		}
	}
	return false
}
