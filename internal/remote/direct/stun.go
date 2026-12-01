package direct

import (
	"crypto/rand"
	"encoding/binary"
	"net"
)

// STUN (RFC 8489) binding requests tell a device the public address its
// UDP socket has behind the router, which the other device punches to.

// stunServers are asked in order; Cloudflare's first.
var stunServers = []string{"stun.cloudflare.com:3478", "stun.l.google.com:19302"}

const (
	stunMagic       = 0x2112A442
	stunBindRequest = 0x0001
	stunBindSuccess = 0x0101
	attrMapped      = 0x0001
	attrXorMapped   = 0x0020
)

// stunRequest returns a binding request and its transaction ID.
func stunRequest() ([]byte, [12]byte) {
	var id [12]byte
	_, _ = rand.Read(id[:])
	msg := make([]byte, 20)
	binary.BigEndian.PutUint16(msg[0:], stunBindRequest)
	binary.BigEndian.PutUint32(msg[4:], stunMagic)
	copy(msg[8:], id[:])
	return msg, id
}

// isSTUN reports whether a packet looks like a STUN message: its first
// two bits are 0 and it carries the magic cookie.
func isSTUN(b []byte) bool {
	return len(b) >= 20 && b[0]&0xC0 == 0 && binary.BigEndian.Uint32(b[4:]) == stunMagic
}

// parseSTUN reads the mapped address from a binding success answering
// the request with id.
func parseSTUN(b []byte, id [12]byte) (*net.UDPAddr, bool) {
	if !isSTUN(b) || binary.BigEndian.Uint16(b[0:]) != stunBindSuccess || [12]byte(b[8:20]) != id {
		return nil, false
	}
	length := int(binary.BigEndian.Uint16(b[2:]))
	attrs := b[20:min(len(b), 20+length)]
	for len(attrs) >= 4 {
		kind, size := binary.BigEndian.Uint16(attrs[0:]), int(binary.BigEndian.Uint16(attrs[2:]))
		if len(attrs) < 4+size {
			break
		}
		value := attrs[4 : 4+size]
		if (kind == attrXorMapped || kind == attrMapped) && size >= 8 && value[1] == 0x01 { // IPv4
			port := binary.BigEndian.Uint16(value[2:])
			ip := net.IP(append([]byte(nil), value[4:8]...))
			if kind == attrXorMapped {
				port ^= stunMagic >> 16
				cookie := make([]byte, 4)
				binary.BigEndian.PutUint32(cookie, stunMagic)
				for i := range ip {
					ip[i] ^= cookie[i]
				}
			}
			return &net.UDPAddr{IP: ip, Port: int(port)}, true
		}
		attrs = attrs[4+(size+3)/4*4:]
	}
	return nil, false
}
