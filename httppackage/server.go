package httppackage

import (
	"errors"
	"net/http"
)

type HTTPServer struct {
	httpHandlers *HTTPHandlers
}

func NewHTTPServer(httpHandlers *HTTPHandlers) *HTTPServer {
	return &HTTPServer{
		httpHandlers: httpHandlers,
	}
}

func (s *HTTPServer) StartServer() error {

	mux := http.NewServeMux()

	mux.HandleFunc("GET /ping", s.httpHandlers.PingResourse)
	mux.HandleFunc("GET /books", s.httpHandlers.handleGetAllBooks)
	mux.HandleFunc("GET /books/", s.httpHandlers.handleFindBookByID)
	mux.HandleFunc("POST /books", s.httpHandlers.handleCreateBook)
	mux.HandleFunc("DELETE /books/", s.httpHandlers.handleDeleteBook)
	mux.HandleFunc("PUT /books/", s.httpHandlers.handleUpdateAllBook)
	mux.HandleFunc("PATCH /books/", s.httpHandlers.handlePatchBook)

	if err := http.ListenAndServe(":8080", mux); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err
	}

	return nil
}
