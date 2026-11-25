package shapes

func labelled(x int) {
	if x > 0 {
		goto L
	}
	work()
L:
	return
}

func labelledBreak(x int) {
	switch x {
	case 1:
		if x > 0 {
			goto M
		}
	M:
		break
	}
}
