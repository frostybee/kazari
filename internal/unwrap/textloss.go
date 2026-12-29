package unwrap

import (
	"strings"

	"golang.org/x/net/html"
)

// chromeElements hold controls and resources. Their text is not page content,
// so losing it with the block is fine.
var chromeElements = map[string]bool{
	"button": true, "script": true, "style": true, "svg": true,
	"noscript": true, "template": true,
}

// limitToCode checks a match for page text that is not part of the recovered
// code, such as a caption or a second block, because replacing the region
// would delete it. When such text exists, the replaced range shrinks to the
// element that holds only the code. It returns false when no such element
// exists or when the region holds another block.
func limitToCode(tokens []BufferedToken, region *Region) bool {
	last := tokens[len(tokens)-1]
	region.ByteStart, region.ByteEnd = tokens[0].Offset, last.Offset+len(last.Raw)

	code := squeeze(region.Code)
	if len(squeeze(visibleText(tokens[1:], nil))) <= len(code) {
		return true
	}
	if code == "" {
		return false
	}
	for i := 1; i < len(tokens); i++ {
		if tokens[i].Type != html.StartTagToken || !isBlockContainer(tokens[i].Data) {
			continue
		}
		inner, next := subtree(tokens, i)
		if squeeze(visibleText(inner, nil)) != code {
			continue
		}
		if findElement(tokens[:i], 1, "pre", nil) >= 0 || findElement(tokens, next, "pre", nil) >= 0 {
			return false
		}
		end := tokens[next-1]
		region.ByteStart, region.ByteEnd = tokens[i].Offset, end.Offset+len(end.Raw)
		return true
	}
	return false
}

func isBlockContainer(tag string) bool {
	return tag == "div" || tag == "figure" || tag == "table" || tag == "pre"
}

// squeeze removes all white space, which markup between blocks adds freely.
func squeeze(s string) string {
	return strings.Join(strings.Fields(s), "")
}

// visibleText recovers text like recoverText, without the text of controls
// and of the elements in skip.
func visibleText(tokens []BufferedToken, skip map[string]bool) string {
	return recoverTextExcept(tokens, func(tok BufferedToken) bool {
		// Chroma puts lntd on the code cell of its line number table too.
		// The numbers themselves are in lnt elements.
		return chromeElements[tok.Data] || skip[tok.Data] ||
			(isGutterElement(tok.Attrs) && !hasClass(tok.Attrs, "lntd"))
	})
}
