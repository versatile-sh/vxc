package concat

func F(t string) string {
	a := "SELECT * " + "FROM users" // want `avoid SELECT \* in concatenated query - explicitly specify needed columns`
	b := "SELECT * FROM " + t       // want `avoid SELECT \* in concatenated query - explicitly specify needed columns`
	return a + b
}
