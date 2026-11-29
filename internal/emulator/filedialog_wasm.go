//go:build js && wasm

package emulator

import (
	"chip8/internal/octoconfig"
	"errors"
	"syscall/js"
)

var (
	romInputOnChange    js.Func
	configInputOnChange js.Func
)

func openWasmFilePicker(inputID, accept string, handlerRef *js.Func, onData func([]byte), onErr func(error)) {
	document := js.Global().Get("document")
	input := document.Call("getElementById", inputID)

	if input.IsUndefined() || input.IsNull() {
		input = document.Call("createElement", "input")
		input.Set("type", "file")
		input.Set("id", inputID)
		input.Set("accept", accept)
		input.Set("style", "display:none")
		document.Get("body").Call("appendChild", input)

		*handlerRef = js.FuncOf(func(this js.Value, args []js.Value) any {
			files := input.Get("files")
			if files.Get("length").Int() == 0 {
				return nil
			}
			file := files.Index(0)
			input.Set("value", "")

			reader := js.Global().Get("FileReader").New()
			var onload, onerror js.Func
			onload = js.FuncOf(func(this js.Value, args []js.Value) any {
				defer onload.Release()
				defer onerror.Release()
				result := reader.Get("result") // ArrayBuffer
				data := make([]byte, result.Get("byteLength").Int())
				js.CopyBytesToGo(data, js.Global().Get("Uint8Array").New(result))
				onData(data)
				return nil
			})
			onerror = js.FuncOf(func(this js.Value, args []js.Value) any {
				defer onload.Release()
				defer onerror.Release()
				onErr(errors.New("failed to read selected file"))
				return nil
			})
			reader.Set("onload", onload)
			reader.Set("onerror", onerror)
			reader.Call("readAsArrayBuffer", file)
			return nil
		})
		input.Set("onchange", *handlerRef)
	}

	input.Call("click")
}

func (g *Game) OnLoadROMClick() {
	openWasmFilePicker(
		"romFileInput",
		".ch8,.c8,.bin",
		&romInputOnChange,
		func(data []byte) {
			g.queueROM(data, nil)
		},
		func(err error) {
			g.queueROM(nil, err)
		},
	)
}

func (g *Game) OnLoadConfigClick() {
	openWasmFilePicker(
		"octoConfigInput",
		".ini,.rc,.cfg,.txt,.octo",
		&configInputOnChange,
		func(data []byte) {
			cfg, err := octoconfig.ParseBytes(data)
			if err != nil {
				g.queueConfig(nil, err)
				return
			}
			g.queueConfig(&cfg, nil)
		},
		func(err error) {
			g.queueConfig(nil, err)
		},
	)
}
