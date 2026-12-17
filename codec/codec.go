package codec

// MaxFrame is the largest payload that Decode should accept.
const MaxFrame = 1 << 20

// Frame is one key-value update.
type Frame struct {
	Key   string
	Value []byte
}

// Decode reads one frame: uvarint key length, key, uvarint value length, value.
func Decode(b []byte) (Frame, int, error) {
	klen, n, err := ReadUvarint(b)
	if err != nil {
		return Frame{}, 0, err
	}
	key := string(b[n : n+int(klen)])
	off := n + int(klen)

	vlen, m, err := ReadUvarint(b[off:])
	if err != nil {
		return Frame{}, 0, err
	}
	off += m
	value := make([]byte, vlen)
	copy(value, b[off:])
	return Frame{Key: key, Value: value}, off + int(vlen), nil
}
