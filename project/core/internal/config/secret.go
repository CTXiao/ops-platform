package config

import (
	"fmt"
	"os"
	"strings"
)

// ResolveSecret turns a credential reference into a value. Plain text is rejected.
func ResolveSecret(ref string) (string, error) {
	reference := strings.TrimSpace(ref)
	switch {
	case strings.HasPrefix(reference, "env://"):
		return requiredEnv(strings.TrimPrefix(reference, "env://"))
	case strings.HasPrefix(reference, "secret://"):
		return readSecretFile(strings.TrimPrefix(reference, "secret://"))
	case strings.HasPrefix(reference, "ref://"):
		return readSecretFile(strings.TrimPrefix(reference, "ref://"))
	case strings.HasPrefix(reference, "vault://"):
		return "", fmt.Errorf("vault:// is not configured")
	default:
		return "", fmt.Errorf("credential must use env://, vault://, secret:// or ref://")
	}
}

func requiredEnv(name string) (string, error) {
	value := os.Getenv(name)
	if value == "" {
		return "", fmt.Errorf("env://%s is not set", name)
	}
	return value, nil
}

func readSecretFile(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	value := strings.TrimSpace(string(raw))
	if value == "" {
		return "", fmt.Errorf("secret file %s is empty", path)
	}
	return value, nil
}
