package auth

import (
	"errors"
	"net/http"
	"strings"
)

// Extracts User's API key from the HTTP request
/*
	Example:
	Authorization: ApiKey {<ApiKey>}
*/

func GetAPIKey(headers http.Header) (string, error) {
	val := headers.Get("Authorization")
	if val == "" {
		return "", errors.New("No authentication info found")
	}

	vals := strings.Split(val, " ")
	if len(vals) != 2 {
		return "", errors.New("Malformed Authorization Header")
	}

	if vals[0] != "ApiKey" {
		return "", errors.New("Malformed Authorization Header")
	}

	return vals[1], nil
}
