package storage

type Storage struct {
	filename string
}

type Store interface {
	Save(data []byte) error
	Load() ([]byte, error)
	GetFileName() string
}

func (s *Storage) GetFileName() string {
	return s.filename
}
