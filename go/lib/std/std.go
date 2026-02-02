package std

import (
	"syscall/js"

	lua "github.com/yuin/gopher-lua"
)

func printLua(L *lua.LState) int {
	n := L.GetTop()
	str := L.ToString(n)
	js.Global().Call("printLua", str)
	return 0
}

// Global variable to track sleep state
var sleeping bool

func sleepLua(L *lua.LState) int {
	ms := L.ToInt(-1)

	sleeping = true
	js.Global().Call("setTimeout", js.FuncOf(func(this js.Value, args []js.Value) any {
		sleeping = false
		return nil
	}), ms)

	// Spin wait but yield frequently
	for sleeping {
		js.Global().Call("queueMicrotask", js.FuncOf(func(this js.Value, args []js.Value) any {
			return nil
		}))
	}

	return 0
}

func Load(L *lua.LState) {
	L.SetGlobal("print", L.NewFunction(printLua))
	L.SetGlobal("sleep", L.NewFunction(sleepLua))
}
