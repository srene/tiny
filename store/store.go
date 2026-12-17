package store

import "github.com/srene/tiny/codec"

// Store keeps the last value of each key.
type Store struct {
	values map[string][]byte
}

func New() *Store {
	return &Store{values: make(map[string][]byte)}
}

// Apply decodes all frames in b and stores them. Callers use it from many goroutines.
func (s *Store) Apply(b []byte) error {
	for len(b) > 0 {
		f, n, err := codec.Decode(b)
		if err != nil {
			return err
		}
		s.values[f.Key] = f.Value
		b = b[n:]
	}
	return nil
}

func (s *Store) Get(key string) []byte {
	return s.values[key]
}
