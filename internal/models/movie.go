package internal

import (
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
