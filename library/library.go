package library

import (
	"fmt"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}
type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{books: make(map[string]Book)}
}
func (l *Library) AddBook(b Book) error {
	_, exists := l.books[b.ID]
	if exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}
func (l *Library) BorrowBook(id string) error {
	b, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if b.IsBorrowed {
		return errors.New("book " + id + " is already borrowed")
	}
	b.IsBorrowed = true
	l.books[id] = b
	return nil
}
func (l *Library) ReturnBook(id string) error {
	b, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !b.IsBorrowed {
		return errors.New("book " + id + " is not borrowed")
	}
	b.IsBorrowed = false
	l.books[id] = b
	return nil
}
