package containers

import (
	"adblock-autmation-service/src/infrastructures"
	"adblock-autmation-service/src/interfaces"
	"adblock-autmation-service/src/services"
	"strings"

	"github.com/spf13/viper"
)

type ServiceContainer struct{}

func NewServiceContainer() *ServiceContainer {
	return &ServiceContainer{}
}

func (c *ServiceContainer) InjectBlockAdJobService() interfaces.IBlockAdJobService {
	hosts := strings.Split(viper.GetString("BROWSER_SERVER_HOSTS"), ",")
	rawURLs := strings.Split(viper.GetString("TARGET_URLS"), ",")
	if len(rawURLs) == 1 && strings.TrimSpace(rawURLs[0]) == "" {
		rawURLs = []string{
			"https://go.dev/tour/methods/9",
			"https://animevietsub.id/phim/ganso-bandori-chan-a5776/xem-phim.html",
		}
	}

	hostProvider := infrastructures.NewBrowserHostProvider(hosts)
	urlProvider := infrastructures.NewURLProvider(rawURLs)
	crawler := infrastructures.NewPlaywrightCrawler(viper.GetFloat64("PLAYWRIGHT_TIMEOUT"))

	apiKey := strings.TrimSpace(viper.GetString("OPEN_AI_KEY"))
	if apiKey == "" {
		apiKey = strings.TrimSpace(viper.GetString("OPENAI_API_KEY"))
	}

	var tokenCounter interfaces.ITokenCounter
	if apiKey != "" {
		tokenCounter = infrastructures.NewOpenAITokenCounter(
			apiKey,
			viper.GetString("OPENAI_CHAT_MODEL"),
			viper.GetString("OPENAI_INPUT_TOKEN_URL"),
			nil,
		)
	}

	return services.NewBlockAdJobService(hostProvider, urlProvider, crawler, tokenCounter)
}
