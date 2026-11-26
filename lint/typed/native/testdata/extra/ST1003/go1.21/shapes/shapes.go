package shapes

import "unsafe"

const ALL_CAPS = 1
const ALLCAPS = 2
const A_B = 3
const AB_C = 4
const kWh = 5
const LastInsertId = 6

var userId, httpUrl, xmlHttpRequest, myJson int
var some_thing int
var _x_ int
var x_ int
var __ int
var a__b int
var v1_2 int
var v1__2 int
var ünicode_name int
var IdOfIP int
var Utf8Text int
var getHttp int

type xml_doc struct {
	field_one int
	FieldId   int
	_         int
}

type ApiClient interface {
	Do(request_id int) (result_id int)
	Embedded
	method_name()
}

type Embedded interface{}

func (c *xml_doc) Method_name(arg_one int) (res_one int) { return 0 }

func func_name(a_b, c_d int, _ string) {
	local_var := 1
	var other_var = 2
	for idx_one, val_one := range []int{1} {
		_, _ = idx_one, val_one
	}
	var assigned_k, assigned_v int
	for assigned_k, assigned_v = range []int{1} {
	}
	_, _ = assigned_k, assigned_v
	x_y, z := 1, 2
	z, w_v := 3, 4
	_, _, _, _, _ = local_var, other_var, x_y, z, w_v
	_ = struct{ inner_field int }{}
	_ = func(lit_param int) {}
	type local_type int
	const local_const = 1
}

//export exported_name
func exported_name() {}

//export other_name
func exported_mismatch() {}

//go:linkname linked_name runtime.nanotime
func linked_name() int64

//go:linkname linked_body runtime.nanotime
func linked_body() int64 { return 0 }

func Example_bad() {}

func Test_bad() {}

var _ = unsafe.Sizeof(0)
