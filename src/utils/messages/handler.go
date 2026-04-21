package messages

import "fmt"

func HandleError(code int, msg string) {
	if msg != "" {
		fmt.Printf("[ERROR] %d - %s\n", code, msg)
		return
	}
	if msgCode, ok := codeMsgError[code]; ok {
		fmt.Printf("[ERROR] %d - %s\n", code, msgCode)
	} else {
		fmt.Printf("[ERROR] %d - Unknown error\n", code)
	}
}

func HandleSuccess(code int, msg string) {
	if msg != "" {
		fmt.Printf("[SUCCESS] %d - %s\n", code, msg)
		return
	}
	if msgCode, ok := codeMsgSuccess[code]; ok {
		fmt.Printf("[SUCCESS] %d - %s\n", code, msgCode)
	} else {
		fmt.Printf("[SUCCESS] %d - OK\n", code)
	}
}
