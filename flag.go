package main

import (
	"os"
	"strconv"
)

// LookupEnvOrString looks up key in the system environment variables.
// If key doesn't exist, defaultVal will be used.
func LookupEnvOrString(key string, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultVal
}

// LookupEnvOrBool looks up if key is set as a system environment variable.
// If yes, true is returned, unless the value means false (e.g., "false" or "0").
// If key doesn't exist, defaultVal will be used.
func LookupEnvOrBool(key string, defaultVal bool) bool {
	val, ok := os.LookupEnv(key)
	if !ok {
		return defaultVal
	}
	b, err := strconv.ParseBool(val)
	return b || err != nil
}
