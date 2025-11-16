package internal

import (
	"strings"
	"time"
)

type Movie struct {
	MovieID int       // Hash key AKA partition key
	Year    time.Time // Range key AKA sort key

	name     string
	studio   string
	director string   `dynamo:" ,omitempty"`
	genres   []string `dynamo:",set"`
	budget   int
	earnings int
}

func (film Movie) String() string {
	return film.name + ", " + film.Year.String() + "(" + film.studio + "; Dir: " + film.director + "; genres: " + strings.Join(film.genres, ", ") + ")"
}
