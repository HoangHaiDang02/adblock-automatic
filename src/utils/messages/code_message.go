package messages

const (
	Success = 0000

	FailToGetEnv       = 1000
	FailToCrawlData    = 1001
	FailToConnectMySql = 1002
)

var codeMsgSuccess = map[int]string{
	Success: "Success",
}

var codeMsgError = map[int]string{
	FailToGetEnv:       "Get env failed, please check your .env",
	FailToCrawlData:    "Failed to crawl data %s",
	FailToConnectMySql: "Failed to connect to db %s",
}
