package ai

import "strings"

func SanitizeSurrogates(text string) string {
	var builder strings.Builder
	builder.Grow(len(text))
	for _, r := range text {
		if r >= 0xD800 && r <= 0xDFFF {
			continue
		}
		builder.WriteRune(r)
	}
	return builder.String()
}
