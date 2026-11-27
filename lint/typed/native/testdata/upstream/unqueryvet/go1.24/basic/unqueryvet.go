// Package testdata contains test cases for unqueryvet analyzer
package testdata

import (
	"database/sql"
	"fmt"
)

// Basic SELECT * detection in string literals
func basicSelectStar() {
	query := "SELECT * FROM users"           //@ diag(`avoid SELECT * - explicitly specify needed columns for better performance, maintainability and stability`)
	anotherQuery := "select * from products" //@ diag(`avoid SELECT * - explicitly specify needed columns for better performance, maintainability and stability`)
	_ = query
	_ = anotherQuery
}

// Acceptable patterns that should NOT trigger warnings
func acceptablePatterns() {
	// COUNT(*) is acceptable
	countQuery := "SELECT COUNT(*) FROM users"
	_ = countQuery

	// Information schema queries are acceptable (system tables)
	sysQuery := "SELECT * FROM information_schema.tables"
	_ = sysQuery

	// Catalog queries are acceptable
	pgQuery := "SELECT * FROM pg_catalog.pg_tables"
	_ = pgQuery
}

// SQL in function calls
func sqlInFunctionCalls() {
	db, _ := sql.Open("postgres", "")

	// This should trigger warning
	rows, _ := db.Query("SELECT * FROM orders") //@ diag(`avoid SELECT * - explicitly specify needed columns for better performance, maintainability and stability`)
	_ = rows

	// This should also trigger warning
	stmt, _ := db.Prepare("SELECT * FROM customers") //@ diag(`avoid SELECT * - explicitly specify needed columns for better performance, maintainability and stability`)
	_ = stmt
}

// Multiline SQL queries
func multilineSQL() {
	query := /* //@ diag(`avoid SELECT * - explicitly specify needed columns for better performance, maintainability and stability`) */ `
		SELECT * 
		FROM users 
		WHERE active = true`
	_ = query

	// With comments - should still detect
	queryWithComments := /* //@ diag(`avoid SELECT * - explicitly specify needed columns for better performance, maintainability and stability`) */ `
		-- Get all user data
		SELECT * FROM users  -- want SELECT \* usage detected
		WHERE id > 100
	`
	_ = queryWithComments
}

// Edge cases and complex scenarios
func edgeCases() {
	// String interpolation with SELECT *
	table := "users"
	query := fmt.Sprintf("SELECT * FROM %s", table) //@ diag(`avoid SELECT * in format string - explicitly specify needed columns`)
	_ = query

	// SELECT * in stored procedure calls
	procCall := "CALL get_user_data('SELECT * FROM users')" //@ diag(`avoid SELECT * - explicitly specify needed columns for better performance, maintainability and stability`)
	_ = procCall

	// Nested queries
	nestedQuery := /* //@ diag(`avoid SELECT * - explicitly specify needed columns for better performance, maintainability and stability`) */ `
		SELECT u.name 
		FROM users u 
		WHERE u.id IN (
			SELECT * FROM user_permissions  -- want SELECT \* usage detected
			WHERE role = 'admin'
		)
	`
	_ = nestedQuery
}

// Ignored patterns with nolint
func ignoredPatterns() {
	// This should be ignored due to nolint comment
	query1 := "SELECT * FROM users" //nolint:unqueryvet //@ diag(`avoid SELECT * - explicitly specify needed columns for better performance, maintainability and stability`)
	_ = query1

	// This should also be ignored
	//nolint:unqueryvet
	query2 := "SELECT * FROM products" //@ diag(`avoid SELECT * - explicitly specify needed columns for better performance, maintainability and stability`)
	_ = query2

	// General nolint should also work
	query3 := "SELECT * FROM orders" //nolint //@ diag(`avoid SELECT * - explicitly specify needed columns for better performance, maintainability and stability`)
	_ = query3
}

// Function arguments and variables
func functionArguments() {
	executeQuery("SELECT * FROM users") //@ diag(`avoid SELECT * - explicitly specify needed columns for better performance, maintainability and stability`)

	// Variable assignment
	var userQuery = "SELECT * FROM users" //@ diag(`avoid SELECT * - explicitly specify needed columns for better performance, maintainability and stability`)
	_ = userQuery
}

func executeQuery(query string) {
	fmt.Println("Executing:", query)
}

// Testing ignored functions
func ignoredFunctions() {
	// fmt.Printf should be ignored by default
	fmt.Printf("Query: SELECT * FROM debug_table") //@ diag(`avoid SELECT * in format string - explicitly specify needed columns`)

	// Custom debugging function (if configured to ignore)
	debugQuery("SELECT * FROM temp_data") //@ diag(`avoid SELECT * - explicitly specify needed columns for better performance, maintainability and stability`)
}

func debugQuery(query string) {
	fmt.Println("DEBUG:", query)
}
