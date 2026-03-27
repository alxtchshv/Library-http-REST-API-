package library

import (
	"errors"
	"strconv"
	"sync"
	"time"
)

type Library struct {
	Books map[int]Book
	mtx   sync.RWMutex
}

func NewLibrary() *Library {
	return &Library{
		Books: make(map[int]Book),
	}
}

func (l *Library) ShowAllBooks() map[int]Book {

	l.mtx.RLock()
	defer l.mtx.RUnlock()

	tmp := make(map[int]Book, len(l.Books))

	for k, v := range l.Books {
		tmp[k] = v
	}

	return tmp
}

func (l *Library) FilteredByGengre(genre string) map[int]Book {
	tmp := make(map[int]Book)

	l.mtx.RLock()
	for k, v := range l.Books {
		if v.Genre == genre {
			tmp[k] = v
		}
	}
	l.mtx.RUnlock()

	return tmp
}

func (l *Library) GetBooksByGenreAndAvailable(genre string, available bool) map[int]Book {
	l.mtx.RLock()
	defer l.mtx.RUnlock()

	result := make(map[int]Book)
	for id, book := range l.Books {
		if book.Genre == genre && book.Available == available {
			result[id] = book
		}
	}
	return result
}

func (l *Library) FilteredByAvailable(available bool) map[int]Book {
	tmp := make(map[int]Book)

	l.mtx.RLock()
	for k, v := range l.Books {
		if v.Available == available {
			tmp[k] = v
		}
	}
	l.mtx.RUnlock()

	return tmp
}

func (l *Library) FindBookByID(id int) (Book, error) {

	l.mtx.RLock()
	defer l.mtx.RUnlock()

	if tmpBook, ok := l.Books[id]; ok {
		return tmpBook, nil
	}

	return Book{}, ErrBookNotFound
}

func (l *Library) CreateBook(Title string, Author string, Year int, Genre string, Available bool) (Book, error) {

	if err := ValidateBook(Title, Author, Year, Genre, Available); err != nil {
		return Book{}, err
	}

	l.mtx.Lock()
	defer l.mtx.Unlock()

	for _, v := range l.Books {
		if v.Title == Title {
			return Book{}, ErrBookAlreadyExists
		}
	}

	tmpBook := NewBook(Title, Author, Year, Genre, Available)
	l.Books[tmpBook.ID] = tmpBook

	return tmpBook, nil

}

func (l *Library) UpdateAllBook(Title string, Author string, Year int, Genre string, Available bool, id int) error {

	if err := ValidateBook(Title, Author, Year, Genre, Available); err != nil {
		return err
	}

	l.mtx.Lock()
	defer l.mtx.Unlock()

	if _, ok := l.Books[id]; !ok {
		return ErrBookNotFound
	}

	l.Books[id] = Book{
		ID:         id,
		Title:      Title,
		Author:     Author,
		Year:       Year,
		Genre:      Genre,
		Available:  Available,
		Created_at: l.Books[id].Created_at,
		SecretKey:  strconv.Itoa(id) + Title,
	}

	return nil

}

func (l *Library) DeleteBook(id int) error {

	l.mtx.Lock()
	defer l.mtx.Unlock()

	if _, ok := l.Books[id]; !ok {
		return ErrBookNotFound
	}

	delete(l.Books, id)

	return nil
}

func (l *Library) ChangeStatusAvailableBook(id int) (Book, error) {

	l.mtx.Lock()
	defer l.mtx.Unlock()

	if _, ok := l.Books[id]; !ok {
		return Book{}, ErrBookNotFound
	}

	tmpBook := l.Books[id]
	tmpBook.ChangeStatusAvailable()
	l.Books[id] = tmpBook

	return l.Books[id], nil
}

func ValidateBook(Title string, Author string, Year int, Genre string, Available bool) error {
	if Title == "" {
		return errors.New("название книги не может быть пустым")
	}

	if Author == "" {
		return errors.New("автор не может быть пустым")
	}

	if Genre == "" {
		return errors.New("жанр не может быть пустым")
	}

	if Year < 0 {
		return errors.New("год не может быть отрицательным")
	}

	currentYear := time.Now().Year()
	if Year > currentYear {
		return errors.New("год не может быть больше текущего")
	}

	return nil
}
