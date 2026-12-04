package shapes

import (
	"bytes"
	"net"
)

type ip net.IP

type alias = net.IP

func shapes(a, b net.IP, c []byte, d ip, e alias, p *net.IP) {
	bytes.Equal(a, b)
	bytes.Equal(a, c)
	bytes.Equal(c, b)
	bytes.Equal(c, c)
	bytes.Equal(d, b)
	bytes.Equal(net.IP(c), net.IP(c))
	bytes.Equal(e, a)
	bytes.Equal(*p, a)
	bytes.Equal(net.IPv4(1, 2, 3, 4), a)
	defer bytes.Equal(a, b)
	go bytes.Equal(a, b)
	func() {
		bytes.Equal(a, b)
	}()
	f := bytes.Equal
	f(a, b)
}

func generic[T ~[]byte](t T, a net.IP) {
	bytes.Equal(t, a)
}
