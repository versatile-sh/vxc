module github.com/versatile-sh/vxc/bench

go 1.27.3

require (
	github.com/kisielk/errcheck v1.30.0
	github.com/versatile-sh/bench-engine v0.0.0-20261122065002-580a8618d6d2
	github.com/versatile-sh/vxc/kit v0.0.0
	github.com/versatile-sh/vxc/lint v0.0.0
	golang.org/x/tools v0.53.0
)

require (
	go.yaml.in/yaml/v3 v3.0.4 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
)

replace (
	github.com/versatile-sh/vxc/kit => ../kit
	github.com/versatile-sh/vxc/lint => ../lint
)
