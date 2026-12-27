//go:build js

package service

// A Durable Object has 128 MB in total, so this uses OWASP's argon2id setting
// for 19 MiB, one password at a time.
const (
	argon2Memory uint32 = 19 * 1024
	argon2Time   uint32 = 2
)

func argon2AtOnce() int { return 1 }
