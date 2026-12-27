package publicpage

import (
	"regexp"
	"slices"
	"strings"

	"github.com/LunarLabsLLC/Parcel/packages/tokens"
)

const endOfBlock = "\n}\n"

var declaration = regexp.MustCompile(`(?m)^ *(--pc-[a-z0-9-]+):[^;]*;\n`)

func styleElement(sheets ...string) string {
	var css strings.Builder
	for _, sheet := range sheets {
		css.WriteString(read("templates/" + sheet))
	}
	return "<style>" + tokensUsedBy(css.String()) + css.String() + "</style>"
}

func tokensUsedBy(css string) string {
	followsVisitor := slices.DeleteFunc(strings.Split(tokens.CSS, endOfBlock), func(block string) bool {
		return strings.HasPrefix(strings.TrimSpace(block), "[data-")
	})
	all := strings.Join(followsVisitor, endOfBlock)
	for used := ""; ; {
		next := declaration.ReplaceAllStringFunc(all, func(line string) string {
			if strings.Contains(css+used, "var("+declaration.FindStringSubmatch(line)[1]+")") {
				return line
			}
			return ""
		})
		if next == used {
			return used
		}
		used = next
	}
}
