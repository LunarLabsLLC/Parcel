package publicpage

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"
)

const (
	AssetPattern = "GET /report/{version}/{file}"

	brandDir = "brand"
)

var assets, version = brandAssets()

func brandAssets() (map[string]string, string) {
	entries, err := files.ReadDir(brandDir)
	if err != nil {
		panic(err)
	}
	contents, digest := map[string]string{}, sha256.New()
	for _, entry := range entries {
		content := read(brandDir + "/" + entry.Name())
		contents[entry.Name()] = content
		digest.Write([]byte(content))
	}
	return contents, hex.EncodeToString(digest.Sum(nil))[:16]
}

func assetPath(name string) string {
	return "/report/" + version + "/" + name
}

func ServeAsset(w http.ResponseWriter, r *http.Request) bool {
	name := r.PathValue("file")
	content, known := assets[name]
	if !known || r.PathValue("version") != version {
		return false
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeContent(w, r, name, time.Time{}, strings.NewReader(content))
	return true
}
