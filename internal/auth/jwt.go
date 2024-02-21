package auth

import (
	"errors"
	"strings"
)

var ErrUnauthorized = errors.New("unauthorized")

func BearerToken(header string) (string, error) {
	if header == "" {
		return "", ErrUnauthorized
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", ErrUnauthorized
	}
	return parts[1], nil
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}

func HasPrefix(token, prefix string) bool {
	return strings.HasPrefix(token, prefix)
}
