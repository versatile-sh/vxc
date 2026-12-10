// Command vxplay is the WebAssembly build of vxfmt and vxlint behind the playground of the documentation site; it targets GOOS=js GOARCH=wasm.
package main

import "context"

func main() { serve(context.Background()) }
