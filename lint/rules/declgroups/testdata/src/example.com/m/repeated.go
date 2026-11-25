package m

import "fmt" // want `should only use grouped 'import' declarations`
import "os"  // want `should only use a single 'import' declaration, 2 found` `grouper\(related information\): found here`

const limit = 3  // want `should only use grouped global 'const' declarations`
const name = "m" // want `should only use a single global 'const' declaration, 2 found` `grouper\(related information\): found here`

type Row struct{ N int } // want `should only use grouped global 'type' declarations`
type Table []Row         // want `should only use a single global 'type' declaration, 2 found` `grouper\(related information\): found here`

var count = 1 // want `should only use grouped global 'var' declarations`
var total = 2 // want `should only use a single global 'var' declaration, 2 found` `grouper\(related information\): found here`

func Show() { fmt.Println(os.Args, limit, name, count, total, Table{}) }
