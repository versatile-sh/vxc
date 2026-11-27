package global

func dontImportPackage() {
	header.Get("Test-HEader") //@ diag(re`use "Test-Header" instead of "Test-HEader"`)
}
