module github.com/versatile-sh/vxc/lint

go 1.27.3

require (
	github.com/BurntSushi/toml v1.5.0
	github.com/versatile-sh/vxc/kit v0.0.0
	go.yaml.in/yaml/v3 v3.0.4
	golang.org/x/mod v0.43.0
)

require golang.org/x/tools v0.52.0 // indirect

replace github.com/versatile-sh/vxc/kit => ../kit
