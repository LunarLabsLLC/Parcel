package checksum

import (
	"bytes"
	"encoding/hex"
	"math/rand/v2"
	"testing"
)

func TestKnownValues(t *testing.T) {
	for algorithm, want := range map[Algorithm]string{
		CRC32:     "cbf43926",
		CRC32C:    "e3069283",
		CRC64NVME: "ae8b14860a799888",
		SHA1:      "f7c3bc1d808e04732adf679965ccc34ca7ae3441",
		SHA256:    "15e2b0d3c33891ebb0f1ef609ec419420c20e320ce94c65fbc8c3312448eb225",
		SHA512: "d9e6762dd1c8eaf6d61b3c6192fc408d4d6d5f1176d0c29169bc24e71c3f274a" +
			"d27fcd5811b313d681f7e55ec02d73d499c95455b6b5bb503acf574fba8ffe85",
		MD5:       "25f9e794323b453885f5181f1b624d0b",
		XXHASH64:  "8cb841db40e6ae83",
		XXHASH3:   "72dcb18b67a17dff",
		XXHASH128: "33119477ede5dcd5e9716427681d5860",
	} {
		h := algorithm.New()
		h.Write([]byte("123456789"))
		if got := hex.EncodeToString(h.Sum(nil)); got != want {
			t.Errorf("%s = %s, want %s", algorithm, got, want)
		}
	}
}

func TestFullObjectChecksumOfPartsEqualsTheChecksumOfTheWhole(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	for _, algorithm := range []Algorithm{CRC32, CRC32C, CRC64NVME} {
		for range 50 {
			var parts []Part
			whole := algorithm.New()
			for range 1 + random.IntN(6) {
				content := make([]byte, random.IntN(5000))
				for i := range content {
					content[i] = byte(random.Uint32())
				}
				h := algorithm.New()
				h.Write(content)
				whole.Write(content)
				parts = append(parts, Part{Sum: h.Sum(nil), Size: int64(len(content))})
			}
			got, ok := algorithm.FullObject(parts)
			if !ok || !bytes.Equal(got, whole.Sum(nil)) {
				t.Fatalf("%s of %d parts = %x, want %x", algorithm, len(parts), got, whole.Sum(nil))
			}
		}
	}
	for _, algorithm := range []Algorithm{SHA1, SHA256, SHA512, MD5, XXHASH64, XXHASH3, XXHASH128} {
		if _, ok := algorithm.FullObject(nil); ok {
			t.Errorf("%s parts cannot be combined", algorithm)
		}
	}
}

func TestDecode(t *testing.T) {
	for value, want := range map[string]bool{"NhCmhg==": true, "NhCmhg": false, "": false, "NhCmhgAA": false, "NhCmhh==": false} {
		if _, ok := CRC32.Decode(value); ok != want {
			t.Errorf("Decode(%q) = %v", value, ok)
		}
	}
	if _, known := Parse("crc64nvme"); !known {
		t.Error("algorithm names are case-insensitive")
	}
	if _, known := Parse("CRC16"); known {
		t.Error("unknown algorithm accepted")
	}
}
