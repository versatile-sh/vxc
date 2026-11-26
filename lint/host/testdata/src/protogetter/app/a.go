package app

import "protogetter/pb"

func F(m *pb.Msg) string {
	return m.Name + m.Inner.Name // want `avoid direct access to proto field m\.Inner\.Name, use m\.GetInner\(\)\.GetName\(\) instead` `avoid direct access to proto field m\.Name, use m\.GetName\(\) instead`
}

func G(m *pb.Msg) []string {
	var out []string
	out = append(m.Items, "x")
	return out
}

func H(m *pb.Msg) string {
	return m.GetName()
}
