//go:build js && wasm

package startGame

import (
	"bytes"
	_ "image/png"
	"path/filepath"
	"strings"
	"syscall/js"
)

func requestImageUpload(ch chan<- uploadedImageResult) {
	document := js.Global().Get("document")
	input := document.Call("createElement", "input")
	input.Set("type", "file")
	input.Set("accept", "image/jpeg,.jpg,.jpeg")

	var changeListener js.Func
	var cancelListener js.Func
	cleanup := func() {
		input.Set("onchange", js.Null())
		input.Set("oncancel", js.Null())
		changeListener.Release()
		cancelListener.Release()
	}

	cancelListener = js.FuncOf(func(this js.Value, args []js.Value) any {
		cleanup()
		return nil
	})

	changeListener = js.FuncOf(func(this js.Value, args []js.Value) any {
		defer cleanup()

		files := input.Get("files")
		if files.Length() == 0 {
			return nil
		}

		file := files.Index(0)
		rawName := file.Get("name").String()
		name := strings.TrimSuffix(rawName, filepath.Ext(rawName))

		reader := js.Global().Get("FileReader").New()
		var loadListener js.Func
		loadListener = js.FuncOf(func(this js.Value, args []js.Value) any {
			defer func() {
				reader.Set("onloadend", js.Null())
				loadListener.Release()
			}()

			arrayBuffer := reader.Get("result")
			if arrayBuffer.IsNull() || arrayBuffer.IsUndefined() {
				return nil
			}
			uint8Array := js.Global().Get("Uint8Array").New(arrayBuffer)
			data := make([]byte, uint8Array.Length())
			js.CopyBytesToGo(data, uint8Array)

			img, err := decodeImage(bytes.NewReader(data))
			select {
			case ch <- uploadedImageResult{name: name, img: img, err: err}:
			default:
			}
			return nil
		})

		reader.Set("onloadend", loadListener)
		reader.Call("readAsArrayBuffer", file)
		return nil
	})

	input.Set("onchange", changeListener)
	input.Set("oncancel", cancelListener)
	input.Call("click")
}
