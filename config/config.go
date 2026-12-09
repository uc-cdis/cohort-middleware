package config

import (
	"errors"
	"log"
	"strings"

	"github.com/spf13/viper"
)

var config *viper.Viper

// Init loads <env>.yaml from the usual config paths. Every key can also be set
// (or overridden) by an env var: upper-cased, "." -> "_", e.g. atlas_db.password
// -> ATLAS_DB_PASSWORD. The file is optional when all keys come from env vars.
func Init(env string) {
	config = viper.New()
	config.SetConfigType("yaml")
	log.Printf("Setting config for \"%s\"", env)
	config.SetConfigName(env)
	config.AddConfigPath("../config/")
	config.AddConfigPath("../../config/")
	config.AddConfigPath("config/")
	config.AddConfigPath(".")
	config.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	config.AutomaticEnv()
	if err := config.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if errors.As(err, &notFound) {
			log.Printf("No config file \"%s\" found, using env vars only", env)
			return
		}
		log.Fatalf("error on parsing configuration file: %v", err)
	}
}

func GetConfig() *viper.Viper {
	return config
}
