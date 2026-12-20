package a

type JSONV2 struct{}

type (
	jsonEncoder struct{}
	jsonDecoder struct{}
)

func (j JSONV2) MarshalJSONTo(e *jsonEncoder) error {
	panic("not implemented")
}

func (j *JSONV2) UnmarshalJSONFrom(d *jsonDecoder) error {
	panic("not implemented")
}
