// Copyright 2020 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package unreachable

// This file produces masses of errors from the type checker due to
// missing returns statements and other things.

type T int

var x interface{}
var c chan int

func external() int // ok

func _() {
}

func _() {
	print(1)
}

func _() {
	print(1)
	return
	println() //@ diag(re"unreachable code")
}

func _() {
L:
	print(1)
	goto L
	println() //@ diag(re"unreachable code")
}

func _() {
	print(1)
	panic(2)
	println() //@ diag(re"unreachable code")
}

// but only builtin panic
func _() {
	var panic = func(int) {}
	print(1)
	panic(2)
	println() // ok
}

func _() {
	{
		print(1)
		return
		println() //@ diag(re"unreachable code")
	}
	println() // ok
}

func _() {
	{
		print(1)
		return
	}
	println() //@ diag(re"unreachable code")
}

func _() {
L:
	{
		print(1)
		goto L
		println() //@ diag(re"unreachable code")
	}
	println() // ok
}

func _() {
L:
	{
		print(1)
		goto L
	}
	println() //@ diag(re"unreachable code")
}

func _() {
	print(1)
	{
		panic(2)
	}
}

func _() {
	print(1)
	{
		panic(2)
		println() //@ diag(re"unreachable code")
	}
}

func _() {
	print(1)
	{
		panic(2)
	}
	println() //@ diag(re"unreachable code")
}

func _() {
	print(1)
	return
	{ //@ diag(re"unreachable code")
	}
}

func _() {
L:
	print(1)
	goto L
	{ //@ diag(re"unreachable code")
	}
}

func _() {
	print(1)
	panic(2)
	{ //@ diag(re"unreachable code")
	}
}

func _() {
	{
		print(1)
		return
		{ //@ diag(re"unreachable code")
		}
	}
}

func _() {
L:
	{
		print(1)
		goto L
		{ //@ diag(re"unreachable code")
		}
	}
}

func _() {
	print(1)
	{
		panic(2)
		{ //@ diag(re"unreachable code")
		}
	}
}

func _() {
	{
		print(1)
		return
	}
	{ //@ diag(re"unreachable code")
	}
}

func _() {
L:
	{
		print(1)
		goto L
	}
	{ //@ diag(re"unreachable code")
	}
}

func _() {
	print(1)
	{
		panic(2)
	}
	{ //@ diag(re"unreachable code")
	}
}

func _() {
	print(1)
	if x == nil {
		panic(2)
	} else {
		panic(3)
	}
	println() //@ diag(re"unreachable code")
}

func _() {
L:
	print(1)
	if x == nil {
		panic(2)
	} else {
		goto L
	}
	println() //@ diag(re"unreachable code")
}

func _() {
L:
	print(1)
	if x == nil {
		panic(2)
	} else if x == 1 {
		return
	} else if x != 2 {
		panic(3)
	} else {
		goto L
	}
	println() //@ diag(re"unreachable code")
}

// if-else chain missing final else is not okay, even if the
// conditions cover every possible case.

func _() {
	print(1)
	if x == nil {
		panic(2)
	} else if x != nil {
		panic(3)
	}
	println() // ok
}

func _() {
	print(1)
	if x == nil {
		panic(2)
	}
	println() // ok
}

func _() {
	print(1)
	if x == nil {
		panic(2)
	} else if x == 1 {
		return
	} else if x != 1 {
		panic(3)
	}
	println() // ok
}

func _() {
	print(1)
	for {
	}
	println() //@ diag(re"unreachable code")
}

func _() {
	for {
		for {
			break
		}
	}
	println() //@ diag(re"unreachable code")
}

func _() {
	for {
		for {
			break
			println() //@ diag(re"unreachable code")
		}
	}
}

func _() {
	for {
		for {
			continue
			println() //@ diag(re"unreachable code")
		}
	}
}

func _() {
	for {
	L:
		for {
			break L
		}
	}
	println() //@ diag(re"unreachable code")
}

func _() {
	print(1)
	for {
		break
	}
	println() // ok
}

func _() {
	for {
		for {
		}
		break //@ diag(re"unreachable code")
	}
	println() // ok
}

func _() {
L:
	for {
		for {
			break L
		}
	}
	println() // ok
}

func _() {
	print(1)
	for x == nil {
	}
	println() // ok
}

func _() {
	for x == nil {
		for {
			break
		}
	}
	println() // ok
}

func _() {
	for x == nil {
	L:
		for {
			break L
		}
	}
	println() // ok
}

func _() {
	print(1)
	for true {
	}
	println() // ok
}

func _() {
	for true {
		for {
			break
		}
	}
	println() // ok
}

func _() {
	for true {
	L:
		for {
			break L
		}
	}
	println() // ok
}

func _() {
	print(1)
	select {}
	println() //@ diag(re"unreachable code")
}

func _() {
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
		println() //@ diag(re"unreachable code")
	}
}

func _() {
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
	}
	println() //@ diag(re"unreachable code")
}

func _() {
	print(1)
	select {
	case <-c:
		print(2)
		for {
		}
		println() //@ diag(re"unreachable code")
	}
}

func _() {
	print(1)
	select {
	case <-c:
		print(2)
		for {
		}
	}
	println() //@ diag(re"unreachable code")
}

func _() {
L:
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
		println() //@ diag(re"unreachable code")
	case c <- 1:
		print(2)
		goto L
		println() //@ diag(re"unreachable code")
	}
}

func _() {
L:
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
	case c <- 1:
		print(2)
		goto L
	}
	println() //@ diag(re"unreachable code")
}

func _() {
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
		println() //@ diag(re"unreachable code")
	default:
		select {}
		println() //@ diag(re"unreachable code")
	}
}

func _() {
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
	default:
		select {}
	}
	println() //@ diag(re"unreachable code")
}

func _() {
	print(1)
	select {
	case <-c:
		print(2)
	}
	println() // ok
}

func _() {
L:
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
		goto L //@ diag(re"unreachable code")
	case c <- 1:
		print(2)
	}
	println() // ok
}

func _() {
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
	default:
		print(2)
	}
	println() // ok
}

func _() {
	print(1)
	select {
	default:
		break
	}
	println() // ok
}

func _() {
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
		break //@ diag(re"unreachable code")
	}
	println() // ok
}

func _() {
	print(1)
L:
	select {
	case <-c:
		print(2)
		for {
			break L
		}
	}
	println() // ok
}

func _() {
	print(1)
L:
	select {
	case <-c:
		print(2)
		panic("abc")
	case c <- 1:
		print(2)
		break L
	}
	println() // ok
}

func _() {
	print(1)
	select {
	case <-c:
		print(1)
		panic("abc")
	default:
		select {}
		break //@ diag(re"unreachable code")
	}
	println() // ok
}

func _() {
	print(1)
	switch x {
	case 1:
		print(2)
		panic(3)
		println() //@ diag(re"unreachable code")
	default:
		return
		println() //@ diag(re"unreachable code")
	}
}

func _() {
	print(1)
	switch x {
	case 1:
		print(2)
		panic(3)
	default:
		return
	}
	println() //@ diag(re"unreachable code")
}

func _() {
	print(1)
	switch x {
	default:
		return
		println() //@ diag(re"unreachable code")
	case 1:
		print(2)
		panic(3)
		println() //@ diag(re"unreachable code")
	}
}

func _() {
	print(1)
	switch x {
	default:
		return
	case 1:
		print(2)
		panic(3)
	}
	println() //@ diag(re"unreachable code")
}

func _() {
	print(1)
	switch x {
	case 1:
		print(2)
		fallthrough
	default:
		return
		println() //@ diag(re"unreachable code")
	}
}

func _() {
	print(1)
	switch x {
	case 1:
		print(2)
		fallthrough
	default:
		return
	}
	println() //@ diag(re"unreachable code")
}

func _() {
	print(1)
	switch {
	}
	println() // ok
}

func _() {
	print(1)
	switch x {
	case 1:
		print(2)
		panic(3)
	case 2:
		return
	}
	println() // ok
}

func _() {
	print(1)
	switch x {
	case 2:
		return
	case 1:
		print(2)
		panic(3)
	}
	println() // ok
}

func _() {
	print(1)
	switch x {
	case 1:
		print(2)
		fallthrough
	case 2:
		return
	}
	println() // ok
}

func _() {
	print(1)
	switch x {
	case 1:
		print(2)
		panic(3)
	}
	println() // ok
}

func _() {
	print(1)
L:
	switch x {
	case 1:
		print(2)
		panic(3)
		break L //@ diag(re"unreachable code")
	default:
		return
	}
	println() // ok
}

func _() {
	print(1)
	switch x {
	default:
		return
		break //@ diag(re"unreachable code")
	case 1:
		print(2)
		panic(3)
	}
	println() // ok
}

func _() {
	print(1)
L:
	switch x {
	case 1:
		print(2)
		for {
			break L
		}
	default:
		return
	}
	println() // ok
}

func _() {
	print(1)
	switch x.(type) {
	case int:
		print(2)
		panic(3)
		println() //@ diag(re"unreachable code")
	default:
		return
		println() //@ diag(re"unreachable code")
	}
}

func _() {
	print(1)
	switch x.(type) {
	case int:
		print(2)
		panic(3)
	default:
		return
	}
	println() //@ diag(re"unreachable code")
}

func _() {
	print(1)
	switch x.(type) {
	default:
		return
		println() //@ diag(re"unreachable code")
	case int:
		print(2)
		panic(3)
		println() //@ diag(re"unreachable code")
	}
}

func _() {
	print(1)
	switch x.(type) {
	default:
		return
	case int:
		print(2)
		panic(3)
	}
	println() //@ diag(re"unreachable code")
}

func _() {
	print(1)
	switch x.(type) {
	case int:
		print(2)
		return
	default:
		return
		println() //@ diag(re"unreachable code")
	}
}

func _() {
	print(1)
	switch x.(type) {
	case int:
		print(2)
		return
	default:
		return
	}
	println() //@ diag(re"unreachable code")
}

func _() {
	print(1)
	switch {
	}
	println() // ok
}

func _() {
	print(1)
	switch x.(type) {
	case int:
		print(2)
		panic(3)
	case float64:
		return
	}
	println() // ok
}

func _() {
	print(1)
	switch x.(type) {
	case float64:
		return
	case int:
		print(2)
		panic(3)
	}
	println() // ok
}

func _() {
	print(1)
	switch x.(type) {
	case int:
		print(2)
		return
	case float64:
		return
	}
	println() // ok
}

func _() {
	print(1)
	switch x.(type) {
	case int:
		print(2)
		panic(3)
	}
	println() // ok
}

func _() {
	print(1)
L:
	switch x.(type) {
	case int:
		print(2)
		panic(3)
		break L //@ diag(re"unreachable code")
	default:
		return
	}
	println() // ok
}

func _() {
	print(1)
	switch x.(type) {
	default:
		return
		break //@ diag(re"unreachable code")
	case int:
		print(2)
		panic(3)
	}
	println() // ok
}

func _() {
	print(1)
L:
	switch x.(type) {
	case int:
		print(2)
		for {
			break L
		}
	default:
		return
	}
	println() // ok
}

// again, but without the leading print(1).
// testing that everything works when the terminating statement is first.

func _() {
	println() // ok
}

func _() {
	return
	println() //@ diag(re"unreachable code")
}

func _() {
L:
	goto L
	println() //@ diag(re"unreachable code")
}

func _() {
	panic(2)
	println() //@ diag(re"unreachable code")
}

// but only builtin panic
func _() {
	var panic = func(int) {}
	panic(2)
	println() // ok
}

func _() {
	{
		return
		println() //@ diag(re"unreachable code")
	}
}

func _() {
	{
		return
	}
	println() //@ diag(re"unreachable code")
}

func _() {
L:
	{
		goto L
		println() //@ diag(re"unreachable code")
	}
}

func _() {
L:
	{
		goto L
	}
	println() //@ diag(re"unreachable code")
}

func _() {
	{
		panic(2)
		println() //@ diag(re"unreachable code")
	}
}

func _() {
	{
		panic(2)
	}
	println() //@ diag(re"unreachable code")
}

func _() {
	return
	{ //@ diag(re"unreachable code")
	}
	println() // ok
}

func _() {
L:
	goto L
	{ //@ diag(re"unreachable code")
	}
	println() // ok
}

func _() {
	panic(2)
	{ //@ diag(re"unreachable code")
	}
	println() // ok
}

func _() {
	{
		return
		{ //@ diag(re"unreachable code")
		}
	}
	println() // ok
}

func _() {
L:
	{
		goto L
		{ //@ diag(re"unreachable code")
		}
	}
	println() // ok
}

func _() {
	{
		panic(2)
		{ //@ diag(re"unreachable code")
		}
	}
	println() // ok
}

func _() {
	{
		return
	}
	{ //@ diag(re"unreachable code")
	}
	println() // ok
}

func _() {
L:
	{
		goto L
	}
	{ //@ diag(re"unreachable code")
	}
	println() // ok
}

func _() {
	{
		panic(2)
	}
	{ //@ diag(re"unreachable code")
	}
	println() // ok
}

// again, with func literals

var _ = func() {
}

var _ = func() {
	print(1)
}

var _ = func() {
	print(1)
	return
	println() //@ diag(re"unreachable code")
}

var _ = func() {
L:
	print(1)
	goto L
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	print(1)
	panic(2)
	println() //@ diag(re"unreachable code")
}

// but only builtin panic
var _ = func() {
	var panic = func(int) {}
	print(1)
	panic(2)
	println() // ok
}

var _ = func() {
	{
		print(1)
		return
		println() //@ diag(re"unreachable code")
	}
	println() // ok
}

var _ = func() {
	{
		print(1)
		return
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
L:
	{
		print(1)
		goto L
		println() //@ diag(re"unreachable code")
	}
	println() // ok
}

var _ = func() {
L:
	{
		print(1)
		goto L
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	print(1)
	{
		panic(2)
	}
}

var _ = func() {
	print(1)
	{
		panic(2)
		println() //@ diag(re"unreachable code")
	}
}

var _ = func() {
	print(1)
	{
		panic(2)
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	print(1)
	return
	{ //@ diag(re"unreachable code")
	}
}

var _ = func() {
L:
	print(1)
	goto L
	{ //@ diag(re"unreachable code")
	}
}

var _ = func() {
	print(1)
	panic(2)
	{ //@ diag(re"unreachable code")
	}
}

var _ = func() {
	{
		print(1)
		return
		{ //@ diag(re"unreachable code")
		}
	}
}

var _ = func() {
L:
	{
		print(1)
		goto L
		{ //@ diag(re"unreachable code")
		}
	}
}

var _ = func() {
	print(1)
	{
		panic(2)
		{ //@ diag(re"unreachable code")
		}
	}
}

var _ = func() {
	{
		print(1)
		return
	}
	{ //@ diag(re"unreachable code")
	}
}

var _ = func() {
L:
	{
		print(1)
		goto L
	}
	{ //@ diag(re"unreachable code")
	}
}

var _ = func() {
	print(1)
	{
		panic(2)
	}
	{ //@ diag(re"unreachable code")
	}
}

var _ = func() {
	print(1)
	if x == nil {
		panic(2)
	} else {
		panic(3)
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
L:
	print(1)
	if x == nil {
		panic(2)
	} else {
		goto L
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
L:
	print(1)
	if x == nil {
		panic(2)
	} else if x == 1 {
		return
	} else if x != 2 {
		panic(3)
	} else {
		goto L
	}
	println() //@ diag(re"unreachable code")
}

// if-else chain missing final else is not okay, even if the
// conditions cover every possible case.

var _ = func() {
	print(1)
	if x == nil {
		panic(2)
	} else if x != nil {
		panic(3)
	}
	println() // ok
}

var _ = func() {
	print(1)
	if x == nil {
		panic(2)
	}
	println() // ok
}

var _ = func() {
	print(1)
	if x == nil {
		panic(2)
	} else if x == 1 {
		return
	} else if x != 1 {
		panic(3)
	}
	println() // ok
}

var _ = func() {
	print(1)
	for {
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	for {
		for {
			break
		}
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	for {
		for {
			break
			println() //@ diag(re"unreachable code")
		}
	}
}

var _ = func() {
	for {
		for {
			continue
			println() //@ diag(re"unreachable code")
		}
	}
}

var _ = func() {
	for {
	L:
		for {
			break L
		}
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	print(1)
	for {
		break
	}
	println() // ok
}

var _ = func() {
	for {
		for {
		}
		break //@ diag(re"unreachable code")
	}
	println() // ok
}

var _ = func() {
L:
	for {
		for {
			break L
		}
	}
	println() // ok
}

var _ = func() {
	print(1)
	for x == nil {
	}
	println() // ok
}

var _ = func() {
	for x == nil {
		for {
			break
		}
	}
	println() // ok
}

var _ = func() {
	for x == nil {
	L:
		for {
			break L
		}
	}
	println() // ok
}

var _ = func() {
	print(1)
	for true {
	}
	println() // ok
}

var _ = func() {
	for true {
		for {
			break
		}
	}
	println() // ok
}

var _ = func() {
	for true {
	L:
		for {
			break L
		}
	}
	println() // ok
}

var _ = func() {
	print(1)
	select {}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
		println() //@ diag(re"unreachable code")
	}
}

var _ = func() {
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	print(1)
	select {
	case <-c:
		print(2)
		for {
		}
		println() //@ diag(re"unreachable code")
	}
}

var _ = func() {
	print(1)
	select {
	case <-c:
		print(2)
		for {
		}
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
L:
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
		println() //@ diag(re"unreachable code")
	case c <- 1:
		print(2)
		goto L
		println() //@ diag(re"unreachable code")
	}
}

var _ = func() {
L:
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
	case c <- 1:
		print(2)
		goto L
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
		println() //@ diag(re"unreachable code")
	default:
		select {}
		println() //@ diag(re"unreachable code")
	}
}

var _ = func() {
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
	default:
		select {}
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	print(1)
	select {
	case <-c:
		print(2)
	}
	println() // ok
}

var _ = func() {
L:
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
		goto L //@ diag(re"unreachable code")
	case c <- 1:
		print(2)
	}
	println() // ok
}

var _ = func() {
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
	default:
		print(2)
	}
	println() // ok
}

var _ = func() {
	print(1)
	select {
	default:
		break
	}
	println() // ok
}

var _ = func() {
	print(1)
	select {
	case <-c:
		print(2)
		panic("abc")
		break //@ diag(re"unreachable code")
	}
	println() // ok
}

var _ = func() {
	print(1)
L:
	select {
	case <-c:
		print(2)
		for {
			break L
		}
	}
	println() // ok
}

var _ = func() {
	print(1)
L:
	select {
	case <-c:
		print(2)
		panic("abc")
	case c <- 1:
		print(2)
		break L
	}
	println() // ok
}

var _ = func() {
	print(1)
	select {
	case <-c:
		print(1)
		panic("abc")
	default:
		select {}
		break //@ diag(re"unreachable code")
	}
	println() // ok
}

var _ = func() {
	print(1)
	switch x {
	case 1:
		print(2)
		panic(3)
		println() //@ diag(re"unreachable code")
	default:
		return
		println() //@ diag(re"unreachable code")
	}
}

var _ = func() {
	print(1)
	switch x {
	case 1:
		print(2)
		panic(3)
	default:
		return
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	print(1)
	switch x {
	default:
		return
		println() //@ diag(re"unreachable code")
	case 1:
		print(2)
		panic(3)
		println() //@ diag(re"unreachable code")
	}
}

var _ = func() {
	print(1)
	switch x {
	default:
		return
	case 1:
		print(2)
		panic(3)
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	print(1)
	switch x {
	case 1:
		print(2)
		fallthrough
	default:
		return
		println() //@ diag(re"unreachable code")
	}
}

var _ = func() {
	print(1)
	switch x {
	case 1:
		print(2)
		fallthrough
	default:
		return
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	print(1)
	switch {
	}
	println() // ok
}

var _ = func() {
	print(1)
	switch x {
	case 1:
		print(2)
		panic(3)
	case 2:
		return
	}
	println() // ok
}

var _ = func() {
	print(1)
	switch x {
	case 2:
		return
	case 1:
		print(2)
		panic(3)
	}
	println() // ok
}

var _ = func() {
	print(1)
	switch x {
	case 1:
		print(2)
		fallthrough
	case 2:
		return
	}
	println() // ok
}

var _ = func() {
	print(1)
	switch x {
	case 1:
		print(2)
		panic(3)
	}
	println() // ok
}

var _ = func() {
	print(1)
L:
	switch x {
	case 1:
		print(2)
		panic(3)
		break L //@ diag(re"unreachable code")
	default:
		return
	}
	println() // ok
}

var _ = func() {
	print(1)
	switch x {
	default:
		return
		break //@ diag(re"unreachable code")
	case 1:
		print(2)
		panic(3)
	}
	println() // ok
}

var _ = func() {
	print(1)
L:
	switch x {
	case 1:
		print(2)
		for {
			break L
		}
	default:
		return
	}
	println() // ok
}

var _ = func() {
	print(1)
	switch x.(type) {
	case int:
		print(2)
		panic(3)
		println() //@ diag(re"unreachable code")
	default:
		return
		println() //@ diag(re"unreachable code")
	}
}

var _ = func() {
	print(1)
	switch x.(type) {
	case int:
		print(2)
		panic(3)
	default:
		return
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	print(1)
	switch x.(type) {
	default:
		return
		println() //@ diag(re"unreachable code")
	case int:
		print(2)
		panic(3)
		println() //@ diag(re"unreachable code")
	}
}

var _ = func() {
	print(1)
	switch x.(type) {
	default:
		return
	case int:
		print(2)
		panic(3)
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	print(1)
	switch x.(type) {
	case int:
		print(2)
		return
	default:
		return
		println() //@ diag(re"unreachable code")
	}
}

var _ = func() {
	print(1)
	switch x.(type) {
	case int:
		print(2)
		return
	default:
		return
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	print(1)
	switch {
	}
	println() // ok
}

var _ = func() {
	print(1)
	switch x.(type) {
	case int:
		print(2)
		panic(3)
	case float64:
		return
	}
	println() // ok
}

var _ = func() {
	print(1)
	switch x.(type) {
	case float64:
		return
	case int:
		print(2)
		panic(3)
	}
	println() // ok
}

var _ = func() {
	print(1)
	switch x.(type) {
	case int:
		print(2)
		return
	case float64:
		return
	}
	println() // ok
}

var _ = func() {
	print(1)
	switch x.(type) {
	case int:
		print(2)
		panic(3)
	}
	println() // ok
}

var _ = func() {
	print(1)
L:
	switch x.(type) {
	case int:
		print(2)
		panic(3)
		break L //@ diag(re"unreachable code")
	default:
		return
	}
	println() // ok
}

var _ = func() {
	print(1)
	switch x.(type) {
	default:
		return
		break //@ diag(re"unreachable code")
	case int:
		print(2)
		panic(3)
	}
	println() // ok
}

var _ = func() {
	print(1)
L:
	switch x.(type) {
	case int:
		print(2)
		for {
			break L
		}
	default:
		return
	}
	println() // ok
}

// again, but without the leading print(1).
// testing that everything works when the terminating statement is first.

var _ = func() {
	println() // ok
}

var _ = func() {
	return
	println() //@ diag(re"unreachable code")
}

var _ = func() {
L:
	goto L
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	panic(2)
	println() //@ diag(re"unreachable code")
}

// but only builtin panic
var _ = func() {
	var panic = func(int) {}
	panic(2)
	println() // ok
}

var _ = func() {
	{
		return
		println() //@ diag(re"unreachable code")
	}
}

var _ = func() {
	{
		return
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
L:
	{
		goto L
		println() //@ diag(re"unreachable code")
	}
}

var _ = func() {
L:
	{
		goto L
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	{
		panic(2)
		println() //@ diag(re"unreachable code")
	}
}

var _ = func() {
	{
		panic(2)
	}
	println() //@ diag(re"unreachable code")
}

var _ = func() {
	return
	{ //@ diag(re"unreachable code")
	}
	println() // ok
}

var _ = func() {
L:
	goto L
	{ //@ diag(re"unreachable code")
	}
	println() // ok
}

var _ = func() {
	panic(2)
	{ //@ diag(re"unreachable code")
	}
	println() // ok
}

var _ = func() {
	{
		return
		{ //@ diag(re"unreachable code")
		}
	}
	println() // ok
}

var _ = func() {
L:
	{
		goto L
		{ //@ diag(re"unreachable code")
		}
	}
	println() // ok
}

var _ = func() {
	{
		panic(2)
		{ //@ diag(re"unreachable code")
		}
	}
	println() // ok
}

var _ = func() {
	{
		return
	}
	{ //@ diag(re"unreachable code")
	}
	println() // ok
}

var _ = func() {
L:
	{
		goto L
	}
	{ //@ diag(re"unreachable code")
	}
	println() // ok
}

var _ = func() {
	{
		panic(2)
	}
	{ //@ diag(re"unreachable code")
	}
	println() // ok
}
