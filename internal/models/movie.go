package internal

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Movie struct {
	MovieID     int       // Hash key AKA partition key
	ReleaseDate time.Time // Range key AKA sort key

	Name     string
	Studio   string
	Director string   `dynamo:" ,omitempty"`
	Genres   []string `dynamo:",set"`
	Budget   int
	Earnings int
}

type MovieStore interface {
	Add(name string, film Movie) error
	Get(name string) (Movie, error)
	Update(name string, film Movie) error
	List() (map[string]Movie, error)
	Remove(name string) error
}

func (film Movie) String() string {
	return film.Name + ", " + film.ReleaseDate.Format("YYYY") + "(" + film.Studio + "; Dir: " + film.Director + "; genres: " + strings.Join(film.Genres, ", ") + ")"
}

type MemStore map[string]Movie

func (ms MemStore) Add(name string, film Movie) error {
	_, ok := ms[name]
	if ok {
		return fmt.Errorf("Movie with name: '%v' already exists", name)
	}
	ms[name] = film
	return nil
}

func (ms MemStore) Get(name string) (Movie, error) {
	mov, ok := ms[name]
	if !ok {
		return Movie{}, fmt.Errorf("unable to get movie with name '%v'", name)
	}
	return mov, nil
}

func (ms MemStore) Update(name string, film Movie) error {
	_, ok := ms[name]
	if !ok {
		return fmt.Errorf("could not update movie with name '%v'", name)
	}
	ms[name] = film
	return nil
}

func (ms MemStore) List() (map[string]Movie, error) {
	if ms == nil {
		return nil, errors.New("cannot list map because it's nil")
	}
	return map[string]Movie(ms), nil
}

func (ms MemStore) Remove(name string) error {
	_, ok := ms[name]
	if !ok {
		return fmt.Errorf("could not remove movie with name '%v' because it cannot be found", name)
	}
	delete(ms, name)
	return nil
}

func NewMemStore() MemStore {
	return make(map[string]Movie)
}
