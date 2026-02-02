//go:build js && wasm

package main

import (
	"LuaPad/lib"
	"LuaPad/lib/std"
	"LuaPad/ui"
	"fmt"
	"strings"
	"syscall/js"

	lua "github.com/yuin/gopher-lua"
)

var L *lua.LState
var done = make(chan struct{})

func main() {

	js.Global().Set("runLua", js.FuncOf(runLua))
	js.Global().Set("stopLua", js.FuncOf(stopLua))
	fmt.Println("Loaded WASM")
	select {}
}

func runLua(this js.Value, inputs []js.Value) any {
	L = lua.NewState()
	std.Load(L)
	lib.Preload(L)

	luacode := inputs[0].String()
	err := L.DoString(luacode)
	if err != nil {
		ui.ShowError(fmt.Errorf("Error while DoString: \n %v", err))
		L.Close()
		return ""
	}

	err = L.CallByParam(lua.P{
		Fn:      L.GetGlobal("main"),
		NRet:    1,
		Protect: true,
	})
	if err != nil && !strings.Contains(err.Error(), "attempt to call a non-function object") {
		ui.ShowError(fmt.Errorf("Error in CallMain: \n %v", err))
		L.Close()
		return ""
	}

	return ""
}

func stopLua(this js.Value, inputs []js.Value) any {
	L.RaiseError("Programm stopped by user")
	fmt.Println("Stop Clicked")
	return ""
}
