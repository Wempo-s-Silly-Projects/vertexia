//go:build js && wasm

// Package jsbridge holds what the Go program needs to be called from the
// Worker around it (worker/index.js).
package jsbridge

import "syscall/js"

// Promise runs work in the background and hands JavaScript its result.
func Promise(work func() (any, error)) any {
	start := js.FuncOf(func(_ js.Value, settle []js.Value) any {
		go func() {
			answer, err := work()
			if err != nil {
				settle[1].Invoke(js.Global().Get("Error").New(err.Error()))
				return
			}
			settle[0].Invoke(answer)
		}()
		return nil
	})
	defer start.Release()
	return js.Global().Get("Promise").New(start)
}
