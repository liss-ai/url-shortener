package shortcode

import (
	"crypto/rand"
)

const Alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
const Length = 10

type RandomGenerator struct{}

func NewRandomGenerator() *RandomGenerator {
	return &RandomGenerator{}
}

func (g *RandomGenerator) GetAlphabet() string {
	return Alphabet
}

func (g *RandomGenerator) GetLength() int {
	return Length
}

func (g *RandomGenerator) Generate() (string, error) {
	code := make([]byte, Length)
	buf := make([]byte, 1)

	alphabetLen := len(Alphabet)
	maxValidByte := 256 - (256 % alphabetLen)

	for i := 0; i < Length; i++ {
		for {
			if _, err := rand.Read(buf); err != nil {
				return "", err
			}

			byteVal := int(buf[0])
			if byteVal < maxValidByte {
				code[i] = Alphabet[byteVal%alphabetLen]
				break
			}
		}
	}

	return string(code), nil
}
