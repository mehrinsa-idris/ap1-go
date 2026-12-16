package catalog

import "errors"

type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

var (
	ErrDuplicateID = errors.New("duplicate book ID")
	ErrNotFound    = errors.New("book not found")
)

func (b Book) Age(now int) int {
	return now - b.Year
}
