package services

import (
	"adblock-autmation-service/src/interfaces"
	"adblock-autmation-service/src/utils/messages"
	"context"
	"log"
	"sync"
)

type BlockAdJobService struct {
	hostProvider interfaces.IBrowserHostProvider
	urlProvider  interfaces.IURLProvider
	crawler      interfaces.ICrawler
	tokenCounter interfaces.ITokenCounter
}

func NewBlockAdJobService(
	hostProvider interfaces.IBrowserHostProvider,
	urlProvider interfaces.IURLProvider,
	crawler interfaces.ICrawler,
	tokenCounter interfaces.ITokenCounter,
) *BlockAdJobService {
	return &BlockAdJobService{
		hostProvider: hostProvider,
		urlProvider:  urlProvider,
		crawler:      crawler,
		tokenCounter: tokenCounter,
	}
}

func (s *BlockAdJobService) Run(ctx context.Context) {
	if s == nil || s.hostProvider == nil || s.urlProvider == nil || s.crawler == nil {
		log.Println("block ad service dependencies are not initialized")
		return
	}

	hosts := s.hostProvider.Hosts()
	if len(hosts) == 0 {
		log.Println("no browser hosts configured")
		return
	}

	urls := s.urlProvider.URLs()
	if len(urls) == 0 {
		log.Println("no urls configured")
		return
	}

	var wg sync.WaitGroup
	urlChan := make(chan string, len(urls))
	wg.Add(len(urls))

	for _, host := range hosts {
		host := host
		go func() {
			for targetURL := range urlChan {
				html, err := s.crawler.Crawl(ctx, host, targetURL)
				if err != nil {
					messages.HandleError(messages.FailToCrawlData, err.Error())
					wg.Done()
					continue
				}
				if s.tokenCounter != nil {
					tokens, err := s.tokenCounter.CountInputTokens(ctx, html)
					if err != nil {
						log.Printf("count input tokens for %s: %v", targetURL, err)
					} else {
						log.Printf("input_tokens=%d url=%s", tokens, targetURL)
					}
				}
				wg.Done()
			}
		}()
	}

	for _, targetURL := range urls {
		urlChan <- targetURL
	}
	close(urlChan)

	wg.Wait()
}
