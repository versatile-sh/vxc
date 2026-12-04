package a

func doRequestInHelperFunc() {
	_, _ = doRequestWithoutClose() //@ diag(re"response body must be closed")
}
