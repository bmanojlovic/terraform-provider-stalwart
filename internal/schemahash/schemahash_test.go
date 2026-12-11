package schemahash

import (
	"bytes"
	"compress/gzip"
	"testing"
)

func TestSumIgnoresFormattingAndKeyOrder(t *testing.T) {
	a, err := Sum([]byte(`{"b":[1,2],"a":{"y":1.50,"x":"s"}}`))
	if err != nil {
		t.Fatal(err)
	}
	b, err := Sum([]byte("{\n  \"a\": {\"x\": \"s\", \"y\": 1.50},\n  \"b\": [1, 2]\n}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatalf("same schema, different sums: %s %s", a, b)
	}

	c, err := Sum([]byte(`{"b":[2,1],"a":{"y":1.50,"x":"s"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if a == c {
		t.Fatal("array order must change the sum")
	}
}

func TestSumAcceptsGzip(t *testing.T) {
	plain := []byte(`{"objects":{}}`)
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, _ = zw.Write(plain)
	_ = zw.Close()

	a, err := Sum(plain)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Sum(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatalf("gzip changed the sum: %s %s", a, b)
	}
}
