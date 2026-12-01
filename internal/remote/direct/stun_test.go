package direct

import (
	"encoding/binary"
	"testing"
)

func TestParseXorMappedAddress(t *testing.T) {
	_, id := stunRequest()
	msg := make([]byte, 32)
	binary.BigEndian.PutUint16(msg[0:], stunBindSuccess)
	binary.BigEndian.PutUint16(msg[2:], 12)
	binary.BigEndian.PutUint32(msg[4:], stunMagic)
	copy(msg[8:], id[:])
	binary.BigEndian.PutUint16(msg[20:], attrXorMapped)
	binary.BigEndian.PutUint16(msg[22:], 8)
	msg[25] = 0x01
	binary.BigEndian.PutUint16(msg[26:], 54321^(stunMagic>>16))
	ip := []byte{203, 0, 113, 7}
	cookie := make([]byte, 4)
	binary.BigEndian.PutUint32(cookie, stunMagic)
	for i := range ip {
		msg[28+i] = ip[i] ^ cookie[i]
	}
	addr, ok := parseSTUN(msg, id)
	if !ok || addr.String() != "203.0.113.7:54321" {
		t.Fatalf("got %v %v", addr, ok)
	}
	var other [12]byte
	if _, ok := parseSTUN(msg, other); ok {
		t.Error("accepted an answer to another request")
	}
}
