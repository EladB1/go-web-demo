package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"

	"github.com/gorilla/mux"
	"github.com/gosimple/slug"
	models "piedpiper.com/go-web-demo/internal/models"
	service "piedpiper.com/go-web-demo/internal/service"
)

func logging(handlerFunc http.HandlerFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		log.Println(request.URL.Path)
		handlerFunc(writer, request)
	}
}

type MoviesHandler struct {
	store models.MovieStore
}

func NewMoviesHandler(store models.MovieStore) *MoviesHandler {
	return &MoviesHandler{
		store: store,
	}
}

var (
	MovieRegex       = regexp.MustCompile(`^/movies/*$`)
	MovieRegexWithID = regexp.MustCompile(`^/movies/([a-zA-Z0-9\-]+)`)
)

func (mh *MoviesHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	switch {
	case request.Method == http.MethodPost && MovieRegex.MatchString(request.URL.Path):
		mh.CreateMovie(writer, request)
		return
	case request.Method == http.MethodGet && MovieRegex.MatchString(request.URL.Path):
		mh.ListMovies(writer, request)
		return
	case request.Method == http.MethodGet && MovieRegexWithID.MatchString(request.URL.Path):
		mh.GetMovie(writer, request)
		return
	case request.Method == http.MethodPut && MovieRegexWithID.MatchString(request.URL.Path):
		mh.UpdateMovie(writer, request)
		return
	case request.Method == http.MethodDelete && MovieRegexWithID.MatchString(request.URL.Path):
		mh.DeleteMovie(writer, request)
		return
	default:
		return
	}
}

func (mh *MoviesHandler) CreateMovie(writer http.ResponseWriter, request *http.Request) {
	var movie models.Movie
	if err := json.NewDecoder(request.Body).Decode(&movie); err != nil {
		log.Fatal(err.Error())
		InternalServerErrorHandler(writer, request)
		return
	}
	resourceId := slug.Make(movie.Name) // make sure the name is URL friendly
	if err := mh.store.Add(resourceId, movie); err != nil {
		log.Fatal(err.Error())
		InternalServerErrorHandler(writer, request)
		return
	}
	writer.WriteHeader(http.StatusCreated)
}

func (mh *MoviesHandler) ListMovies(writer http.ResponseWriter, request *http.Request) {
	movies, err := mh.store.List()
	if err != nil {
		log.Fatal(err.Error())
		InternalServerErrorHandler(writer, request)
		return
	}
	jsonBytes, err := json.Marshal(movies)
	if err != nil {
		log.Fatal(err.Error())
		InternalServerErrorHandler(writer, request)
		return
	}
	writer.WriteHeader(http.StatusOK)
	writer.Write(jsonBytes)
}
func (mh *MoviesHandler) GetMovie(writer http.ResponseWriter, request *http.Request) {
	matches := MovieRegexWithID.FindStringSubmatch(request.URL.Path)
	if len(matches) < 2 {
		log.Fatalf("Improper url '%v' supplied", request.URL.Path)
		InternalServerErrorHandler(writer, request)
		return
	}
	movie, err := mh.store.Get(matches[1])
	if err != nil {
		NotFoundHandler(writer, request)
		return
	}
	jsonBytes, err := json.Marshal(movie)
	if err != nil {
		InternalServerErrorHandler(writer, request)
		return
	}

	writer.WriteHeader(http.StatusOK)
	writer.Write(jsonBytes)

}
func (mh *MoviesHandler) UpdateMovie(writer http.ResponseWriter, request *http.Request) {
	matches := MovieRegexWithID.FindStringSubmatch(request.URL.Path)
	if len(matches) < 2 {
		log.Fatalf("Improper url '%v' supplied", request.URL.Path)
		InternalServerErrorHandler(writer, request)
		return
	}

	var movie models.Movie
	if err := json.NewDecoder(request.Body).Decode(&movie); err != nil {
		InternalServerErrorHandler(writer, request)
		return
	}

	if err := mh.store.Update(matches[1], movie); err != nil {
		NotFoundHandler(writer, request)
		return
	}
	writer.WriteHeader(http.StatusOK)
}
func (mh *MoviesHandler) DeleteMovie(writer http.ResponseWriter, request *http.Request) {
	matches := MovieRegexWithID.FindStringSubmatch(request.URL.Path)
	if len(matches) < 2 {
		log.Fatalf("Improper URL '%v' supplied", matches)
		InternalServerErrorHandler(writer, request)
		return
	}

	if err := mh.store.Remove(matches[1]); err != nil {
		InternalServerErrorHandler(writer, request)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func InternalServerErrorHandler(writer http.ResponseWriter, request *http.Request) {
	writer.WriteHeader(http.StatusInternalServerError)
	writer.Write([]byte("500: Internal Server Error"))
}

func NotFoundHandler(writer http.ResponseWriter, request *http.Request) {
	writer.WriteHeader(http.StatusNotFound)
	writer.Write([]byte("404: Not Found"))
}

func main() {
	serverAddr := ":80"
	log.Printf("Running server at address: %v\n", serverAddr)
	defer log.Printf("Stopping server")
	router := mux.NewRouter()
	client := service.CreateDBClient()
	store := models.NewMemStore()
	moviesHandler := NewMoviesHandler(store)
	router.Handle("/movies", moviesHandler)
	router.Handle("/movies/", moviesHandler)

	router.HandleFunc("/dynamo", func(writer http.ResponseWriter, request *http.Request) {
		output, err := client.ListTables()
		if err != nil {
			fmt.Fprintf(writer, "Failed to read tables with error %v\n", err)
			return
		}
		fmt.Fprintf(writer, "Tables: %v\n", output)
	})

	http.ListenAndServe(serverAddr, router)
}
