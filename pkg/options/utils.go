package options

import "os"

func GetOrDefault(env, defaultValue string, getValueFuncs ...func() string) func() string {
	return func() string {
		if value := os.Getenv(env); value != "" {
			return value
		}
		for _, getValueFunc := range getValueFuncs {
			if getValueFunc == nil {
				continue
			}
			if value := getValueFunc(); value != "" {
				return value
			}
		}
		return defaultValue
	}
}
