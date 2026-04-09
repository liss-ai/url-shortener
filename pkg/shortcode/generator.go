package shortcode

import (
	"crypto/sha256"
	"strconv"
)

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
const length = 10

func GenerateFromURL(url string, probe int) string {
	input := url
	if probe > 0 {
		input = url + ":" + strconv.Itoa(probe)
	}

	sum := sha256.Sum256([]byte(input))

	code := make([]byte, length)
	for i := 0; i < length; i++ {
		index := int(sum[i]) % len(alphabet)
		code[i] = alphabet[index]
	}

	return string(code)
}
