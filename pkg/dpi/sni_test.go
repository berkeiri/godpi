package dpi

import (
	"bytes"
	"testing"
)

// Helper to construct a minimal valid TLS 1.3 ClientHello with SNI extension
func buildSampleClientHello(serverName string) []byte {
	var body bytes.Buffer

	// Client Version
	body.Write([]byte{0x03, 0x03})
	// Random (32 bytes)
	body.Write(make([]byte, 32))
	// Session ID length: 0
	body.WriteByte(0x00)
	// Cipher Suites: length 2, value 0x1301 (TLS_AES_128_GCM_SHA256)
	body.Write([]byte{0x00, 0x02, 0x13, 0x01})
	// Compression: length 1, value 0x00
	body.Write([]byte{0x01, 0x00})

	// Extensions
	var exts bytes.Buffer
	// SNI Extension
	// Type: 0x0000
	exts.Write([]byte{0x00, 0x00})
	sniLen := len(serverName)
	// Extension Data length = 2 (list len) + 1 (type) + 2 (name len) + sniLen
	extDataLen := 2 + 1 + 2 + sniLen
	exts.WriteByte(byte(extDataLen >> 8))
	exts.WriteByte(byte(extDataLen & 0xFF))
	// Server Name List Length
	listLen := 1 + 2 + sniLen
	exts.WriteByte(byte(listLen >> 8))
	exts.WriteByte(byte(listLen & 0xFF))
	// Name type: 0 (host_name)
	exts.WriteByte(0x00)
	// Host name length
	exts.WriteByte(byte(sniLen >> 8))
	exts.WriteByte(byte(sniLen & 0xFF))
	// Host name
	exts.WriteString(serverName)

	// Append extension length and body to handshake
	extBytes := exts.Bytes()
	body.WriteByte(byte(len(extBytes) >> 8))
	body.WriteByte(byte(len(extBytes) & 0xFF))
	body.Write(extBytes)

	// Handshake header
	handshakeBody := body.Bytes()
	var handshake bytes.Buffer
	handshake.WriteByte(TLSHandshakeClientHello)
	hLen := len(handshakeBody)
	handshake.WriteByte(byte(hLen >> 16))
	handshake.WriteByte(byte((hLen >> 8) & 0xFF))
	handshake.WriteByte(byte(hLen & 0xFF))
	handshake.Write(handshakeBody)

	// TLS Record header
	handshakeBytes := handshake.Bytes()
	var record bytes.Buffer
	record.WriteByte(TLSRecordHandshake)
	record.Write([]byte{0x03, 0x01}) // Legacy version
	rLen := len(handshakeBytes)
	record.WriteByte(byte(rLen >> 8))
	record.WriteByte(byte(rLen & 0xFF))
	record.Write(handshakeBytes)

	return record.Bytes()
}

func TestParseClientHello(t *testing.T) {
	testDomains := []string{
		"discord.com",
		"www.instagram.com",
		"youtube.com",
		"subdomain.deep.nested.example.org",
	}

	for _, domain := range testDomains {
		pkt := buildSampleClientHello(domain)
		info, err := ParseClientHello(pkt)
		if err != nil {
			t.Fatalf("Failed to parse ClientHello for %s: %v", domain, err)
		}
		if !info.IsTLS {
			t.Errorf("Expected IsTLS=true for %s", domain)
		}
		if info.ServerName != domain {
			t.Errorf("Expected ServerName=%s, got %s", domain, info.ServerName)
		}
		if info.SNIOffset <= 0 {
			t.Errorf("Expected positive SNIOffset, got %d", info.SNIOffset)
		}
		if info.SNILength != len(domain) {
			t.Errorf("Expected SNILength=%d, got %d", len(domain), info.SNILength)
		}

		// Verify byte slice at SNIOffset contains domain
		extracted := string(pkt[info.SNIOffset : info.SNIOffset+info.SNILength])
		if extracted != domain {
			t.Errorf("Slice at SNIOffset does not match domain: expected %s, got %s", domain, extracted)
		}
	}
}

func TestManipulateHTTP(t *testing.T) {
	rawHTTP := []byte("GET /index.html HTTP/1.1\r\nHost: example.com\r\nUser-Agent: curl/7.68.0\r\n\r\n")
	opts := DefaultOptions()

	mod := ManipulateHTTP(rawHTTP, opts)
	modStr := string(mod)

	if !bytes.Contains(mod, []byte("GET  /index.html")) {
		t.Errorf("Expected extra space in method, got:\n%s", modStr)
	}
	if !bytes.Contains(mod, []byte("hoSt: example.com")) {
		t.Errorf("Expected modified host header, got:\n%s", modStr)
	}
}
