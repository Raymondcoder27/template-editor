package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
)

func main() {

	port := ":3333"
	fmt.Println("Fake Docserver for Template Editor started on port", port)

	http.HandleFunc("POST /", MakeHandler(HandleTemplate))
	http.HandleFunc("POST /{name}", MakeHandler(HandleSaveTemplate))
	http.HandleFunc("GET /{name}", MakeHandler(HandleGetTemplate))
	http.HandleFunc("GET /", MakeHandler(HandleListTemplates))
	http.HandleFunc("GET /styles/{name}", MakeHandler(HandleGetStyles))
	http.HandleFunc("POST /styles/{name}", MakeHandler(HandleAddStyles))

	err := http.ListenAndServe(port, nil)
	if errors.Is(err, http.ErrServerClosed) {
		fmt.Printf("server closed\n")
	} else if err != nil {
		fmt.Printf("error starting server: %s\n", err)
		os.Exit(1)
	}
}
