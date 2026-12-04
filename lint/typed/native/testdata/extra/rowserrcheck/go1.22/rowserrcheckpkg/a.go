package rowserrcheckpkg

import "example.com/rowserrcheckpkg/db"

func Unchecked() {
	rows, _ := db.Query() // want "rows.Err must be checked"
	defer rows.Close()
	for rows.Next() {
	}
}
