// https://github.com/gostaticanalysis/forcetypeassert/issues/18
package issue

type M struct{}

func (M) F() (bool, bool) { return true, true }

var _, ok = any(nil).(M).F() //@ diag(re`right hand must be only type assertion`)
func Test(x any) bool {
	_, ok := x.(M).F() //@ diag(re`right hand must be only type assertion`)
	return ok
}
