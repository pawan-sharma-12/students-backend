package storage

type Storage interface {
	CreateStudent (name, email string, age int16) (int64, error)
}