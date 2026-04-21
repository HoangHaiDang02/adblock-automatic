package interfaces

import "context"

type IBlockAdJobService interface {
	Run(ctx context.Context)
}

type IBrowserHostProvider interface {
	Hosts() []string
}

type IURLProvider interface {
	URLs() []string
}

type ICrawler interface {
	Crawl(ctx context.Context, host string, targetURL string) (string, error)
}

type ITokenCounter interface {
	CountInputTokens(ctx context.Context, text string) (int, error)
}
