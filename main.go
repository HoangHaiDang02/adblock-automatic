package main

import (
	"adblock-autmation-service/src/containers"
	"context"

	"github.com/spf13/viper"
)

func main() {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")

	err := viper.ReadInConfig()
	if err != nil {
		panic(err)
	}

	viper.AutomaticEnv()

	container := containers.NewServiceContainer()
	jobService := container.InjectBlockAdJobService()
	jobService.Run(context.Background())
}
