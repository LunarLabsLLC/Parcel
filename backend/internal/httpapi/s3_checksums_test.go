package httpapi_test

import (
	"encoding/base64"
	"hash/crc32"
	"hash/crc64"
)

func crc32cOf(content []byte) string {
	h := crc32.New(crc32.MakeTable(crc32.Castagnoli))
	h.Write(content)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func crc64nvmeOf(content []byte) string {
	h := crc64.New(crc64.MakeTable(0x9a6c9329ac4bc9b5))
	h.Write(content)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}
