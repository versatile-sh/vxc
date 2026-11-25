package shapes

import (
	"errors"
	"fmt"
	"io"
)

type T struct{}

func (T) Read([]byte) (int, error) { return 0, nil }

func (T) Close() error { return nil }

type R = io.Reader

type E error

type V error

type Iface interface{ Read([]byte) (int, error) }

func shapes(v any, err error) {
	switch v.(type) {
	case io.Reader:
	case T:
	}
	switch v.(type) {
	case io.Reader:
	case io.ReadCloser:
	case io.Writer, fmt.Stringer:
	}
	switch v.(type) {
	case nil:
	case io.Reader:
	}
	switch v.(type) {
	case R:
	case *T, T:
	default:
	}
	switch err.(type) {
	case E:
	case V:
	}
	switch x := v.(type) {
	case Iface:
		_ = x
	case io.Reader:
	}
	switch v.(type) {
	case T:
	case io.Reader:
	}
	switch v.(type) {
	case any:
	case int, nil:
	}
	switch v.(type) {
	default:
	case io.Reader:
	}
	switch (v).(type) {
	case interface{}:
	case error:
	}
	_ = errors.New
}

func generic[P any, Q io.Reader](v any) {
	switch v.(type) {
	case P:
	case int:
	}
	switch v.(type) {
	case io.Reader:
	case Q:
	}
	switch v.(type) {
	case Q:
	case T:
	}
}
