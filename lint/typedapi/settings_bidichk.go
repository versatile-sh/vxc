package typedapi

// BidichkSettings are the linters.settings.bidichk keys of golangci-lint that the hosted bidichk reads: the runes set
// to true are the ones checked, and with none set to true every rune is checked, as golangci-lint 2.15.0 does.
type BidichkSettings struct {
	LeftToRightEmbedding     bool `json:"left-to-right-embedding"`
	RightToLeftEmbedding     bool `json:"right-to-left-embedding"`
	PopDirectionalFormatting bool `json:"pop-directional-formatting"`
	LeftToRightOverride      bool `json:"left-to-right-override"`
	RightToLeftOverride      bool `json:"right-to-left-override"`
	LeftToRightIsolate       bool `json:"left-to-right-isolate"`
	RightToLeftIsolate       bool `json:"right-to-left-isolate"`
	FirstStrongIsolate       bool `json:"first-strong-isolate"`
	PopDirectionalIsolate    bool `json:"pop-directional-isolate"`
}
