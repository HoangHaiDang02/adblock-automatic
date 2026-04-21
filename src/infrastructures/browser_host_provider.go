package infrastructures

import "strings"

type BrowserHostProvider struct {
	hosts []string
}

func NewBrowserHostProvider(hosts []string) *BrowserHostProvider {
	normalized := make([]string, 0, len(hosts))
	for _, host := range hosts {
		host = strings.TrimSpace(host)
		if host == "" {
			continue
		}
		normalized = append(normalized, normalizeCDPEndpoint(host))
	}
	return &BrowserHostProvider{hosts: normalized}
}

func (p *BrowserHostProvider) Hosts() []string {
	return p.hosts
}

func normalizeCDPEndpoint(host string) string {
	if strings.HasPrefix(host, "http://") || strings.HasPrefix(host, "https://") {
		return host
	}
	return "http://" + host
}
