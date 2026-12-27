//go:build js && wasm

package main

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"syscall/js"
)

// The site listens on Go's in-process network, which nothing outside the
// program can reach, so this gives worker/index.js one function that makes an
// ordinary HTTP request to it:
//
//	vertexiaFetch(method, url, [[name, value], ...], body) -> Promise<{status, headers, body}>
func init() {
	client := &http.Client{
		Transport: &http.Transport{
			// A DialContext also keeps Go from using the browser's fetch() here.
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				var dialer net.Dialer
				return dialer.DialContext(ctx, "tcp4", "127.0.0.1"+resolveListenAddr())
			},
			DisableCompression: true,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	js.Global().Set("vertexiaFetch", js.FuncOf(func(_ js.Value, args []js.Value) any {
		start := js.FuncOf(func(_ js.Value, settle []js.Value) any {
			go func() {
				answer, err := roundTrip(client, args)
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
	}))
}

func roundTrip(client *http.Client, args []js.Value) (js.Value, error) {
	uint8Array := js.Global().Get("Uint8Array")
	var body io.Reader
	if args[3].InstanceOf(uint8Array) {
		data := make([]byte, args[3].Length())
		js.CopyBytesToGo(data, args[3])
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(args[0].String(), args[1].String(), body)
	if err != nil {
		return js.Value{}, err
	}
	for i := range args[2].Length() {
		pair := args[2].Index(i)
		if name := pair.Index(0).String(); http.CanonicalHeaderKey(name) == "Host" {
			req.Host = pair.Index(1).String()
		} else {
			req.Header.Add(name, pair.Index(1).String())
		}
	}
	res, err := client.Do(req)
	if err != nil {
		return js.Value{}, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return js.Value{}, err
	}
	headers := js.Global().Get("Array").New()
	for name, values := range res.Header {
		for _, value := range values {
			headers.Call("push", js.ValueOf([]any{name, value}))
		}
	}
	out := uint8Array.New(len(data))
	js.CopyBytesToJS(out, data)
	return js.ValueOf(map[string]any{"status": res.StatusCode, "headers": headers, "body": out}), nil
}
