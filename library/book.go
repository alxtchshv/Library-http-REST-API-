package library

import (
	"strconv"
	"time"
)

type Book struct {
	ID         int       `json:"id"`
	Title      string    `json:"title"`
	Author     string    `json:"author"`
	Year       int       `json:"year"`
	Genre      string    `json:"genre"`
	Available  bool      `json:"available"`
	Created_at time.Time `json:"created_at"`
	SecretKey  string    `json:"-"`
}

var nextId = 0

func NewBook(title string, author string, year int, genre string, available bool) Book {
	nextId++
	return Book{
		ID:         nextId,
		Title:      title,
		Author:     author,
		Year:       year,
		Genre:      genre,
		Available:  available,
		Created_at: time.Now(),
		SecretKey:  strconv.Itoa(nextId) + title,
	}
}

func (b *Book) ChangeStatusAvailable() {
	b.Available = !b.Available
}
