package checksum

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"hash"
	"hash/crc32"
	"hash/crc64"
	"net/http"
	"strings"
)

type Algorithm string

const (
	CRC32     Algorithm = "CRC32"
	CRC32C    Algorithm = "CRC32C"
	CRC64NVME Algorithm = "CRC64NVME"
	SHA1      Algorithm = "SHA1"
	SHA256    Algorithm = "SHA256"
)

var All = []Algorithm{CRC32, CRC32C, CRC64NVME, SHA1, SHA256}

const nvmePolynomial = 0x9a6c9329ac4bc9b5

var nvmeTable = crc64.MakeTable(nvmePolynomial)

func Parse(name string) (Algorithm, bool) {
	for _, a := range All {
		if strings.EqualFold(name, string(a)) {
			return a, true
		}
	}
	return "", false
}

func (a Algorithm) Header() string {
	return http.CanonicalHeaderKey("X-Amz-Checksum-" + string(a))
}

func (a Algorithm) New() hash.Hash {
	switch a {
	case CRC32:
		return crc32.NewIEEE()
	case CRC32C:
		return crc32.New(crc32.MakeTable(crc32.Castagnoli))
	case CRC64NVME:
		return crc64.New(nvmeTable)
	case SHA1:
		return sha1.New()
	default:
		return sha256.New()
	}
}

func (a Algorithm) Decode(value string) ([]byte, bool) {
	sum, err := base64.StdEncoding.Strict().DecodeString(value)
	return sum, err == nil && len(sum) == a.New().Size()
}

type Part struct {
	Sum  []byte
	Size int64
}

func (a Algorithm) Composite(parts []Part) []byte {
	h := a.New()
	for _, part := range parts {
		h.Write(part.Sum)
	}
	return h.Sum(nil)
}

func (a Algorithm) FullObject(parts []Part) ([]byte, bool) {
	var polynomial uint64
	width := a.New().Size() * 8
	switch a {
	case CRC32:
		polynomial = crc32.IEEE
	case CRC32C:
		polynomial = crc32.Castagnoli
	case CRC64NVME:
		polynomial = nvmePolynomial
	default:
		return nil, false
	}
	field := field{polynomial: polynomial, width: width}
	var total uint64
	for _, part := range parts {
		padded := make([]byte, 8)
		copy(padded[8-len(part.Sum):], part.Sum)
		total = field.multiply(field.shift(part.Size), total) ^ binary.BigEndian.Uint64(padded)
	}
	return binary.BigEndian.AppendUint64(nil, total)[8-width/8:], true
}

type field struct {
	polynomial uint64
	width      int
}

func (f field) multiply(a, b uint64) uint64 {
	var product uint64
	for bit := uint64(1) << (f.width - 1); bit != 0; bit >>= 1 {
		if a&bit != 0 {
			product ^= b
		}
		if carry := b & 1; carry != 0 {
			b = b>>1 ^ f.polynomial
		} else {
			b >>= 1
		}
	}
	return product
}

func (f field) shift(bytes int64) uint64 {
	result := uint64(1) << (f.width - 1)
	power := uint64(1) << (f.width - 9)
	for ; bytes > 0; bytes >>= 1 {
		if bytes&1 != 0 {
			result = f.multiply(result, power)
		}
		power = f.multiply(power, power)
	}
	return result
}
