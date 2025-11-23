package utils

import "strings"

func StringToBoolean(str string) bool {
	str = strings.ToLower(strings.TrimSpace(str))

	return str == "1" || str == "true"
}
