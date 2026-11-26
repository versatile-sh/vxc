package h

import (
	"net/http"
	"testing"
)

var testId, testRoot int

func TestH(t *testing.T) {
	http.Error(nil, "x", 418)
	http.Error(nil, "x", 301)
}
