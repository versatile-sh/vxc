package io

type Writer interface{ Write([]byte) (int, error) }

func WriteString(w Writer, s string) (int, error) { return 0, nil }
