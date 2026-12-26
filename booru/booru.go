// Package booru holds the words of a booru both apps read: the ratings, the
// built-in categories and the files monbooru takes.
package booru

import "slices"

const (
	RatingGeneral      = "general"
	RatingSensitive    = "sensitive"
	RatingQuestionable = "questionable"
	RatingExplicit     = "explicit"
)

// RatingLevels runs low to high; highest-wins resolution and the rating
// ceiling rely on the order.
var RatingLevels = []string{RatingGeneral, RatingSensitive, RatingQuestionable, RatingExplicit}

func RatingRank(level string) int { return slices.Index(RatingLevels, level) }

var BuiltinCategories = []string{
	"general", "character", "artist", "copyright", "meta",
	"rating", "medium", "person", "year", "species",
}

// What monbooru stores: a push of anything else is rejected.
var IngestExtensions = []string{".jpg", ".jpeg", ".png", ".webp", ".avif", ".jxl", ".gif", ".mp4", ".m4v", ".webm", ".cbz", ".zip"}
