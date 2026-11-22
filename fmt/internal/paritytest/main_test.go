//go:build parity

package paritytest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/versatile-sh/vxc/kit/peers"
)

func TestMain(m *testing.M) {
	if dir := os.Getenv("VX_FMT_TOOLS"); dir != "" {
		os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	pins, err := peers.Load()
	if err == nil {
		err = errors.Join(pins.VerifyInstalled(context.Background())...)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "peer versions:", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}
