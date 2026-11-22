module github.com/versatile-sh/vxc/lint

go 1.27.3

require (
	github.com/versatile-sh/vxc/kit v0.0.0
	golang.org/x/mod v0.43.0
)

require go.yaml.in/yaml/v3 v3.0.4 // indirect


replace github.com/versatile-sh/vxc/kit => ../kit
