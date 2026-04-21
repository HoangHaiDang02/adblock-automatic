package infrastructures

import (
	"context"

	"github.com/playwright-community/playwright-go"
)

type PlaywrightCrawler struct {
	timeout float64
}

func NewPlaywrightCrawler(timeout float64) *PlaywrightCrawler {
	return &PlaywrightCrawler{timeout: timeout}
}

func (p *PlaywrightCrawler) Crawl(ctx context.Context, host string, targetURL string) (string, error) {
	_ = ctx

	pw, err := playwright.Run()
	if err != nil {
		return "", err
	}
	defer pw.Stop()

	browser, err := pw.Chromium.ConnectOverCDP(host)
	if err != nil {
		return "", err
	}

	browserCtx, err := browser.NewContext()
	if err != nil {
		return "", err
	}
	defer browserCtx.Close()

	page, err := browserCtx.NewPage()
	if err != nil {
		return "", err
	}
	defer page.Close()

	if _, err = page.Goto(targetURL, playwright.PageGotoOptions{
		Timeout: playwright.Float(p.timeout),
	}); err != nil {
		return "", err
	}

	return page.Content()
}
