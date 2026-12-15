package main

import (
	"fmt"
	"os"

	appconfig "github.com/juhao5208/blog/server/config"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

var configFile string
var config appconfig.Config

func init() {
	pflag.StringVarP(&configFile, "config", "c", "config.yaml", "config file")
	pflag.Parse()

	viper.BindPFlags(pflag.CommandLine)
	viper.SetConfigFile(configFile)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		fmt.Printf("viper.ReadInConfig() error %v\n", err)
		os.Exit(1)
	}

	if err := viper.Unmarshal(&config); err != nil {
		fmt.Printf("viper.Unmarshal err:%v\n", err)
		os.Exit(1)
	}
}

func main() {
	fmt.Printf("======================== start blog server...")
	fmt.Printf("log config:%+v\n", config.Log)
	fmt.Printf("db config:%+v\n", config.DB)
	fmt.Printf("server config:%+v\n", config.Server)

}
