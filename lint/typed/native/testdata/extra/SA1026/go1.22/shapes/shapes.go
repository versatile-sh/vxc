package shapes

import (
	"encoding/json"
	"encoding/xml"
	"io"
)

type withChan struct{ C chan int }

type cyc struct {
	Next *cyc
	F    func()
}

type xmlCyc struct {
	X []xmlCyc
	P *xmlCyc
}

type pair[K comparable, V any] struct {
	Key K
	Val V
}

type generic[T any] struct{ V T }

type inner struct{ Fn func() }

type embeds struct {
	inner
	N int
}

type tagged struct {
	A int      `json:"a,string" xml:"a>b"`
	C chan int `json:"-"`
}

func shapes(w io.Writer, c chan int, f func(), x any) {
	json.Marshal(c)
	json.Marshal(f)
	json.Marshal(withChan{})
	json.Marshal(&cyc{})
	json.MarshalIndent(map[string]func(){}, "", "")
	json.Marshal(pair[string, chan int]{})
	json.Marshal(generic[func()]{})
	json.Marshal(embeds{})
	json.Marshal(tagged{})
	json.Marshal(x)
	json.Marshal(complex(1, 2))
	json.Marshal(map[complex64]int{})
	json.NewEncoder(w).Encode(c)
	xml.Marshal(c)
	xml.Marshal(xmlCyc{})
	xml.MarshalIndent(withChan{}, "", "")
	xml.Marshal(map[string]int{})
	xml.Marshal(pair[string, func()]{})
	xml.NewEncoder(w).Encode(f)
	defer json.Marshal(c)
	go xml.Marshal(c)
	func() {
		json.Marshal(c)
	}()
}
