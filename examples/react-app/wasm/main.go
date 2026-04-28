//go:build js && wasm

package main

import "github.com/oarkflow/secure-http/pkg/wasm/fetch"

func main() {
	fetch.Run()
}
