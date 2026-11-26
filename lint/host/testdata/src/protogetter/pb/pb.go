package pb

type Msg struct {
	Name  string
	Inner *Msg
	Items []string
}

func (m *Msg) ProtoReflect() {}

func (m *Msg) GetName() string {
	if m == nil {
		return ""
	}
	return m.Name // want `avoid direct access to proto field m\.Name, use m\.GetName\(\) instead`
}

func (m *Msg) GetInner() *Msg {
	if m == nil {
		return nil
	}
	return m.Inner // want `avoid direct access to proto field m\.Inner, use m\.GetInner\(\) instead`
}

func (m *Msg) GetItems() []string {
	if m == nil {
		return nil
	}
	return m.Items // want `avoid direct access to proto field m\.Items, use m\.GetItems\(\) instead`
}
