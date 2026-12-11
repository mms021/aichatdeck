// Package idgen generates IDs and tokens without pulling in an external uuid
// dependency — crypto/rand is all a v4 UUID or a random token needs.
package idgen

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
)

// appendUUIDv4 appends a random RFC-4122 v4 UUID to dst. Hex-encoding into a
// fixed buffer instead of fmt.Sprintf took New from 8 allocations to 1
// (see BenchmarkNew).
func appendUUIDv4(dst []byte) []byte {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10
	var s [36]byte
	hex.Encode(s[0:8], b[0:4])
	s[8] = '-'
	hex.Encode(s[9:13], b[4:6])
	s[13] = '-'
	hex.Encode(s[14:18], b[6:8])
	s[18] = '-'
	hex.Encode(s[19:23], b[8:10])
	s[23] = '-'
	hex.Encode(s[24:36], b[10:16])
	return append(dst, s[:]...)
}

// UUIDv4 returns a random RFC-4122 v4 UUID string.
func UUIDv4() string {
	var buf [36]byte
	return string(appendUUIDv4(buf[:0]))
}

// New returns a "prefix-uuid" identifier, e.g. "agent-<uuid>".
func New(prefix string) string {
	var sb strings.Builder
	sb.Grow(len(prefix) + 1 + 36)
	sb.WriteString(prefix)
	sb.WriteByte('-')
	var buf [36]byte
	sb.Write(appendUUIDv4(buf[:0]))
	return sb.String()
}

// Token returns a random 32-byte credential token, hex-encoded.
func Token() string {
	var b [32]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
