package publicpage

import (
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestBrandFilesAreTheBrandFiles(t *testing.T) {
	t.Parallel()
	sources := map[string][]string{
		"logo/horizontal": {"primary.svg", "reverse.svg", "currentColor.svg"},
		"web":             {"favicon.svg", "favicon.ico"},
		"design/fonts":    {"Archivo-Latin.woff2", "Archivo-OFL.txt", "Inter-Latin.woff2", "Inter-OFL.txt"},
	}
	for dir, names := range sources {
		for _, name := range names {
			brand, err := os.ReadFile("../../../packages/brand/" + dir + "/" + name)
			if err != nil {
				t.Fatal(err)
			}
			if assets[name] != string(brand) {
				t.Errorf("%s differs from packages/brand; copy it again", name)
			}
		}
	}
}

func TestPagesServeTheirFilesUnchanged(t *testing.T) {
	t.Parallel()
	report, notice := httptest.NewRecorder(), httptest.NewRecorder()
	if err := WriteReport(report, 200, Report{Host: "parcel.test"}); err != nil {
		t.Fatal(err)
	}
	if err := WriteNotice(notice, 404, Notice{Title: "Gone"}); err != nil {
		t.Fatal(err)
	}
	shared := []string{"templates/page.css", "brand/primary.svg", "brand/reverse.svg", "brand/currentColor.svg"}
	for _, page := range []struct {
		body  string
		files []string
	}{
		{report.Body.String(), append(shared, "templates/report.css", "templates/report.js")},
		{notice.Body.String(), shared},
	} {
		for _, name := range page.files {
			if !strings.Contains(page.body, read(name)) {
				t.Errorf("%s was changed on the way into the page", name)
			}
		}
		for _, used := range regexp.MustCompile(`var\((--pc-[a-z0-9-]+)\)`).FindAllStringSubmatch(page.body, -1) {
			if !strings.Contains(page.body, " "+used[1]+": ") {
				t.Errorf("%s has no value", used[1])
			}
		}
		for _, scheme := range []string{"(prefers-color-scheme: dark)", "(prefers-contrast: more)", "(pointer: coarse)", "color-scheme: dark;"} {
			if !strings.Contains(page.body, scheme) {
				t.Errorf("no values for %s", scheme)
			}
		}
		if strings.Contains(page.body, `[data-theme="oled"]`) || strings.Contains(page.body, "--pc-series-1") {
			t.Error("the page carries values it does not use")
		}
	}
}
