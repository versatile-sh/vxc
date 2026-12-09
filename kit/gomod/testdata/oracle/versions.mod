module example.com/versions

go 1.21rc1

require (
	example.com/a v1
	example.com/b v1.2
	example.com/c v1.2.3-pre.1
	example.com/d v1.2.3-pre+build.5
	example.com/e v0.0.0-20200101000000-abcdef123456
	example.com/f v2.3.4+incompatible
	example.com/g/v3 v3.0.0-rc.1
	gopkg.in/check.v1 v0.0.0-20161208181325-20d25e280405
	gopkg.in/yaml.v2 v2.4.0
	gopkg.in/x.v2-unstable v2.0.0
	gopkg.in/y.v0 v0.1.0
	example.com/Upper v1.0.0
)

exclude example.com/a v1.1

retract v1.0
retract [v1, v1.1]
