package store

type Store struct {
	Data map[string]string
}

func CreateStore() *Store {
	return &Store{
		Data: make(map[string]string),
	}
}

func (s *Store) Set(key, value string) {
	s.Data[key] = value
}

func (s Store) Get(key string) (string, bool) {
	val, ok := s.Data[key]

	return val, ok
}
