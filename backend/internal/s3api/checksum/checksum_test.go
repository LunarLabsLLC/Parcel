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
	if _, ok := SHA256.FullObject(nil); ok {
		t.Error("SHA256 parts cannot be combined")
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
	if _, known := Parse("XXHASH64"); known {
		t.Error("unknown algorithm accepted")
	}
}
