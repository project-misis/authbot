// Package utils
// TODO: bro i think we need to use something else for codes
package utils

import (
	"crypto/rand"
	"math/big"
)

const Crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

func GenerateCode(n int) (string, error) {
	max := big.NewInt(int64(len(Crockford)))
	out := make([]byte, n)
	for i := range n {
		x, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = Crockford[x.Int64()]
	}
	return string(out), nil
}
