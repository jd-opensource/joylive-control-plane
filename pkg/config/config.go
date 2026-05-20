package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/viper"
)

func NewConfig(p string) *viper.Viper {
	envConf := os.Getenv("APP_CONF")
	if envConf == "" {
		envConf = p
	}
	fmt.Println("load conf file:", envConf)
	return getConfig(envConf)
}

func getConfig(path string) *viper.Viper {
	conf := viper.New()
	conf.SetConfigFile(path)
	err := conf.ReadInConfig()
	if err != nil {
		panic(err)
	}
	return conf
}

func GetIntOrDefault(value string, defaultValue int) int {
	if len(value) == 0 {
		return defaultValue
	}
	num, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return num
}

func GetInt64OrDefault(value string, defaultValue int64) int64 {
	if len(value) == 0 {
		return defaultValue
	}
	num, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return defaultValue
	}
	return num
}
