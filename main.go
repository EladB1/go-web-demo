package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	internal "piedpiper.com/go-web-demo/internal/service"
)

func hello(writer http.ResponseWriter, request *http.Request) {
	fmt.Fprintf(writer, "Hello, you've request: %s\n", request.URL.Path)
}

func logging(handlerFunc http.HandlerFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		log.Println(request.URL.Path)
		handlerFunc(writer, request)
	}
}

func main() {
	router := mux.NewRouter()
	client := internal.CreateDBClient()
	router.HandleFunc("/books/{title}/page/{page}", func(writer http.ResponseWriter, request *http.Request) {
		vars := mux.Vars(request)
		title := vars["title"]
		page := vars["page"]

		fmt.Fprintf(writer, "You've requested the book: %s on page %s\n", title, page)
	})
	http.HandleFunc("/", logging(hello))
	router.HandleFunc("/dynamo", func(writer http.ResponseWriter, request *http.Request) {
		output, err := client.ListTables()
		if err != nil {
			fmt.Fprintf(writer, "Failed to read tables with error %v\n", err)
			return
		}
		fmt.Fprintf(writer, "Tables: %v\n", output)
	})

	http.ListenAndServe(":80", router)
}
