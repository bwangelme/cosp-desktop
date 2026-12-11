//go:build !windows

package cosstore

// Local development uses the operating system permissions on the configuration file.
func protectSecret(secret string) ([]byte, error) {
	return []byte(secret), nil
}

func unprotectSecret(secret []byte) (string, error) {
	return string(secret), nil
}
