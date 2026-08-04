package rxcfg

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/shardit-io/go-rx/v0/native-utils/rxflag"
)

func MustLoadPath[T any](configPath string) *T {
	return mustLoad[T](configPath)
}

func MustLoad[T any](configPath ...string) *T {
	return mustLoad[T](fetchConfigPath())
}

func mustLoad[T any](cfgPath string) *T {
	absolutePath, err := filepath.Abs(filepath.Join(strings.Split(cfgPath, "/")...))
	if err != nil {
		panic("failed to get absolute cfg path: " + err.Error())
	}

	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		panic(fmt.Sprintf("config file does not exist: %s", cfgPath))
	}

	fmt.Println("Cfg path", absolutePath)

	var cfg T

	if err := cleanenv.ReadConfig(cfgPath, &cfg); err != nil {
		panic(fmt.Sprintf("failed to read config: %v", err))
	}

	return &cfg
}

func fetchConfigPath() string {
	configPath, _ := rxflag.Parse("config-path", "")
	if configPath != "" {
		return configPath
	}

	envPath := os.Getenv("CONFIG_PATH")
	if envPath != "" {
		return envPath
	}

	panic("configuration path not provided. Use --config-path flag or set CONFIG_PATH environment variable")
}
