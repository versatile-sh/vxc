package usestdlibvarsall

import (
	"crypto"
	"crypto/tls"
	"database/sql"
	"go/constant"
	"net/http"
	"net/rpc"
	"time"
)

func G() {
	_, _ = http.NewRequest("GET", "/", nil)
	var w http.ResponseWriter
	w.WriteHeader(200)
	_ = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)                     // want `"1" can be replaced by time.January`
	_ = "Monday" == time.Monday.String()                                // want `"Monday" can be replaced by time.Monday.String\(\)`
	_ = "January" == time.January.String()                              // want `"January" can be replaced by time.January.String\(\)`
	_ = "2006-01-02T15:04:05Z07:00"                                     // want `"2006-01-02T15:04:05Z07:00" can be replaced by time.RFC3339`
	_ = "SHA-256" == crypto.SHA256.String()                             // want `"SHA-256" can be replaced by crypto.SHA256.String\(\)`
	_ = "/_goRPC_" == rpc.DefaultRPCPath                                // want `"/_goRPC_" can be replaced by rpc.DefaultRPCPath`
	_ = "Read Committed" == sql.LevelReadCommitted.String()             // want `"Read Committed" can be replaced by sql.LevelReadCommitted.String\(\)`
	_ = "ECDSAWithP256AndSHA256" == tls.ECDSAWithP256AndSHA256.String() // want `"ECDSAWithP256AndSHA256" can be replaced by tls.ECDSAWithP256AndSHA256.String\(\)`
	_ = "Int" == constant.Int.String()                                  // want `"Int" can be replaced by constant.Int.String\(\)`
}
