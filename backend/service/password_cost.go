//go:build !js

package service

import "runtime"

const (
	argon2Memory uint32 = 64 * 1024
	argon2Time   uint32 = 4
)

func argon2AtOnce() int { return max(2, runtime.NumCPU()) }
