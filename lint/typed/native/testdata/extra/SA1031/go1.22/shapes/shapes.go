package shapes

import (
	"encoding/ascii85"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
)

func shapes(b []byte, n int, c []byte) {
	hex.Encode(b, b)
	hex.Encode(b[:], b[:])
	hex.Encode(b[1:], b[1:])
	hex.Encode(b[1:], b[2:])
	hex.Encode(b[:n], b[:n])
	hex.Encode(b[n:], b[n:])
	hex.Encode(b[n:], b[:n])
	hex.Encode(b, c)
	hex.Encode(nil, b)
	hex.Encode(b, nil)
	hex.Encode(nil, nil)
	hex.Encode(b[:1], b[:2])
	ascii85.Encode(b, b)
	ascii85.Encode(b[2:], b[2:])
	base32.StdEncoding.Encode(b, b)
	base64.StdEncoding.Encode(b[1:], b[1:])
	base64.RawURLEncoding.Encode(b[n:], b[n:])
	enc := base64.NewEncoding("abc")
	enc.Encode(b, b)
	defer hex.Encode(b, b)
	go hex.Encode(b, b)
	func() {
		hex.Encode(b, b)
	}()
	d := b
	if n > 1 {
		d = c
	}
	hex.Encode(d, d)
	hex.Encode(d, b)
	var arr [8]byte
	hex.Encode(arr[:], arr[:])
	hex.Encode(arr[1:], arr[1:])
	hex.Encode(arr[:2], arr[:3])
}
