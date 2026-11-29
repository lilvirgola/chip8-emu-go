//go:build js && wasm

package emulator

import (
	"errors"
	"syscall/js"
)

var romInputOnChange js.Func

func (g *Game) OnLoadROMClick() {
	document := js.Global().Get("document")
	input := document.Call("getElementById", "romFileInput")

	if input.IsUndefined() || input.IsNull() {
		input = document.Call("createElement", "input")
		input.Set("type", "file")
		input.Set("id", "romFileInput")
		input.Set("accept", ".ch8,.c8,.bin")
		input.Set("style", "display:none")
		document.Get("body").Call("appendChild", input)

		romInputOnChange = js.FuncOf(func(this js.Value, args []js.Value) any {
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
				g.queueROM(data, nil)
				return nil
			})
			onerror = js.FuncOf(func(this js.Value, args []js.Value) any {
				defer onload.Release()
				defer onerror.Release()
				g.queueROM(nil, errors.New("failed to read ROM file"))
				return nil
			})
			reader.Set("onload", onload)
			reader.Set("onerror", onerror)
			reader.Call("readAsArrayBuffer", file)
			return nil
		})
		input.Set("onchange", romInputOnChange)
	}

	input.Call("click")
}
