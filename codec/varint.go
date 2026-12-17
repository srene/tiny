package codec

import "errors"

var ErrVarint = errors.New("codec: bad varint")

// ReadUvarint reads an unsigned varint from b and returns the value and the bytes used.
func ReadUvarint(b []byte) (uint64, int, error) {
	var x uint64
	var s uint
	for i, c := range b {
		if i == 10 {
			return 0, 0, ErrVarint
		}
		if c < 0x80 {
			return x | uint64(c)<<s, i + 1, nil
		}
		x |= uint64(c&0x7f) << s
		s += 7
	}
	return 0, 0, ErrVarint
}
