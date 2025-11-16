package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	internal "piedpiper.com/go-web-demo/internal/service"
)

/*func WriteMovie(ctx context.Context, db *dynamodb.Client, film movie.Movie) error {
	val, err := attributeValue.MarshalMap()
}*/

func hello(writer http.ResponseWriter, request *http.Request) {
	fmt.Fprintf(writer, "Hello, you've request: %s\n", request.URL.Path)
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
	http.HandleFunc("/", hello)
	router.HandleFunc("/dynamo", func(writer http.ResponseWriter, request *http.Request) {
		output, err := client.ListTables()
		if err != nil {
			fmt.Fprintf(writer, "Failed to read tables with error %v\n", err)
			return
		}
		fmt.Fprintf(writer, "Tables: %v\n", output)
	})
	fs := http.FileServer(http.Dir("static/"))
	http.Handle("/static/", http.StripPrefix("static/", fs))
	http.ListenAndServe(":80", router)
}
