package bjet

import . "github.com/go-jet/jet/v2/postgres"

func F() SelectStatement {
	return SELECT(STAR).FROM(nil)
}
