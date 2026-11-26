package app

import "protogetter/pb"

func T(m *pb.Msg) string { return m.Name } // want `avoid direct access to proto field m\.Name, use m\.GetName\(\) instead`
