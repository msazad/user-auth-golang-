package repository

type ISQLRepository interface {
	Insert(req interface{}) error
	FindOneWhere(out interface{}, query string, args ...interface{}) error
}
