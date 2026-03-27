package main

import (
	"fmt"
	"httpTrainer/httppackage"
	"httpTrainer/library"
)

func main() {
	library := library.NewLibrary()
	httpHandlers := httppackage.NewHTTPHandlers(library)
	httpServer := httppackage.NewHTTPServer(httpHandlers)

	if err := httpServer.StartServer(); err != nil {
		fmt.Println("failed to start http server:", err)
	}
}
