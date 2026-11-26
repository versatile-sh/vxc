package tagalign

type T struct {
	A        string `json:"a" xml:"a"` // want "tag is not aligned"
	Bbbbbbbb int    `json:"bbbbbbbb"`
}
