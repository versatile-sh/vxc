// Package agentskill holds the vx-setup agent skill that vxc agent installs, at the version of the binary.
package agentskill

import (
	"embed"
	"io/fs"
)

//go:embed all:vx-setup
var files embed.FS

// Name is the folder name of the skill, equal to the name field of its SKILL.md.
const Name = "vx-setup"

// FS returns the files of the skill, rooted at its folder.
func FS() fs.FS {
	sub, err := fs.Sub(files, Name)
	if err != nil {
		panic(err)
	}
	return sub
}
