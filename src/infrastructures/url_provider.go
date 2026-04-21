package infrastructures

import "strings"

type URLProvider struct {
	urls []string
}

func NewURLProvider(urls []string) *URLProvider {
	normalized := make([]string, 0, len(urls))
	for _, target := range urls {
		target = strings.TrimSpace(target)
		if target == "" {
			continue
		}
		normalized = append(normalized, target)
	}
	return &URLProvider{urls: normalized}
}

func (p *URLProvider) URLs() []string {
	return p.urls
}
