package httppackage

import (
	"encoding/json"
	"errors"
	"fmt"
	"httpTrainer/library"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type HTTPHandlers struct {
	library *library.Library
}

func NewHTTPHandlers(library *library.Library) *HTTPHandlers {
	return &HTTPHandlers{
		library: library,
	}
}

func (h *HTTPHandlers) PingResourse(w http.ResponseWriter, r *http.Request) {

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("message : pong")); err != nil {
		fmt.Println("ошбибка записи нового сообщения")
	}

}

func (h *HTTPHandlers) SendJSONResponse(w http.ResponseWriter, source map[int]library.Book, code int) error {

	b, err := json.MarshalIndent(source, "", "    ")
	if err != nil {
		fmt.Println("ошибка перевода в json", err)
		return err
	}

	w.WriteHeader(code)
	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
		return err
	}

	return nil
}

func (h *HTTPHandlers) sendError(w http.ResponseWriter, message string, status int) {
	errorDTO := ErrorDTO{
		Message: message,
		Time:    time.Now(),
	}
	http.Error(w, errorDTO.ErrorToString(), status)
}

/*
endpoint: /books
method: GET
info: -

succeed:
- status code: 200 OK
- response body: JSON representedfound books

failed:
- status code: 400, 500...
- response body: JSON with error + time
*/
func (h *HTTPHandlers) handleGetAllBooks(w http.ResponseWriter, r *http.Request) {

	genre := r.URL.Query().Get("genre")
	available := r.URL.Query().Get("available")

	availableBool, availableErr := strconv.ParseBool(available)
	var books map[int]library.Book

	if genre == "" && available == "" {
		books = h.library.ShowAllBooks()
	} else if genre != "" && available != "" {
		if availableErr != nil {
			h.sendError(w, "available must be true or false", http.StatusBadRequest)
			return
		}
		books = h.library.GetBooksByGenreAndAvailable(genre, availableBool)
	} else if genre != "" {
		books = h.library.FilteredByGengre(genre)
	} else {
		if availableErr != nil {
			h.sendError(w, "available must be true or false", http.StatusBadRequest)
			return
		}
		books = h.library.FilteredByAvailable(availableBool)
	}

	if err := h.SendJSONResponse(w, books, http.StatusOK); err != nil {
		h.sendError(w, "bobo", http.StatusInternalServerError)
		return
	}

}

/*
endpoint: /books/{id}
method: GET
info: pattern

succeed:
- status code: 200 OK
- response body: JSON representedfound books

failed:
- status code: 400, 500...
- response body: JSON with error + time
*/
func (h *HTTPHandlers) handleGetBookByID(w http.ResponseWriter, r *http.Request) {

	path := r.URL.Path

	idStr := strings.TrimPrefix(path, "/books/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.sendError(w, "invalid book id"+err.Error(), http.StatusBadRequest)
		return
	}

	book, err := h.library.FindBookByID(id)
	if err != nil {
		status := http.StatusInternalServerError
		message := "Internal server error"

		if err == library.ErrBookNotFound {
			status = http.StatusNotFound
			message = "Book not found"
		}

		h.sendError(w, message, status)
		return
	}

	tmpMap := map[int]library.Book{book.ID: book}

	if err := h.SendJSONResponse(w, tmpMap, http.StatusOK); err != nil {
		fmt.Println("ошибка в показе всех книг genre", err)
	}

}

/*
endpoint: /books
method: POST
info: JSON

succeed:
- status code: 201 Created
- response body: JSON representedfound book

failed:
- status code: 400, 500...
- response body: JSON with error + time
*/
func (h *HTTPHandlers) handleCreateBook(w http.ResponseWriter, r *http.Request) {

	var bookdto CreateBookDTO

	if err := json.NewDecoder(r.Body).Decode(&bookdto); err != nil {
		h.sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	book, err := h.library.CreateBook(bookdto.Title, bookdto.Author, bookdto.Year, bookdto.Genre, bookdto.Available)
	if err != nil {
		code := http.StatusConflict
		if !errors.Is(err, library.ErrBookAlreadyExists) {
			code = http.StatusBadRequest
		}
		h.sendError(w, string(err.Error()), code)
		return
	}

	b, err := json.MarshalIndent(book, "", "    ")
	if err != nil {
		h.sendError(w, "json marshal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	if _, err := w.Write(b); err != nil {
		h.sendError(w, "cannot send json to client", http.StatusInternalServerError)
		return
	}
}

/*
endpoint: /books/{id}
method: DELETE
info: pattern

succeed:
- status code: 204 Created
- response body: -

failed:
- status code: 400, 500...
- response body: JSON with error + time
*/
func (h *HTTPHandlers) handleDeleteBook(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	idStr := strings.TrimPrefix(path, "/books/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.sendError(w, "invalid book id"+err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.library.DeleteBook(id); err != nil {
		status := http.StatusInternalServerError
		message := "Internal server error"

		if errors.Is(err, library.ErrBookNotFound) {
			status = http.StatusNotFound
			message = "Book not found"
		}

		h.sendError(w, message, status)
		return
	}

	w.WriteHeader(204)
}

/*
endpoint: /books/{id}
method: PUT
info: pattern + JSON

succeed:
- status code: 200 OK
- response body: JSON represented updated book

failed:
- status code: 400, 500...
- response body: JSON with error + time
*/
func (h *HTTPHandlers) handleUpdateAllBook(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	var bookdto CreateBookDTO

	idStr := strings.TrimPrefix(path, "/books/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.sendError(w, "invalid book id"+err.Error(), http.StatusBadRequest)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&bookdto); err != nil {
		h.sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.library.UpdateAllBook(bookdto.Title, bookdto.Author, bookdto.Year, bookdto.Genre, bookdto.Available, id); err != nil {
		status := http.StatusBadRequest
		message := err.Error()

		if errors.Is(err, library.ErrBookNotFound) {
			status = http.StatusNotFound
			message = "Book not found"
		}

		h.sendError(w, message, status)
		return
	}

	b, err := json.MarshalIndent(bookdto, "", "    ")
	if err != nil {
		h.sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		h.sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

/*
endpoint: /books/{id}
method: PATCH
info: pattern

succeed:
- status code: 200 OK
- response body: JSON represented changed book

failed:
- status code: 400, 500...
- response body: JSON with error + time
*/
func (h *HTTPHandlers) handlePatchBook(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	idStr := strings.TrimPrefix(path, "/books/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.sendError(w, "invalid book id"+err.Error(), http.StatusBadRequest)
		return
	}

	book, err := h.library.ChangeStatusAvailableBook(id)
	if err != nil {
		h.sendError(w, err.Error(), http.StatusNotFound)
		return
	}

	b, err := json.MarshalIndent(book, "", "    ")
	if err != nil {
		h.sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		h.sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *HTTPHandlers) handleFindBookByID(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	idStr := strings.TrimPrefix(path, "/books/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.sendError(w, "invalid book id"+err.Error(), http.StatusBadRequest)
		return
	}

	book, err := h.library.FindBookByID(id)
	if err != nil {
		status := http.StatusInternalServerError
		message := "Internal server error"

		if errors.Is(err, library.ErrBookNotFound) {
			status = http.StatusNotFound
			message = "Book not found"
		}

		h.sendError(w, message, status)
		return
	}

	b, err := json.MarshalIndent(book, "", "    ")
	if err != nil {
		h.sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		h.sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
