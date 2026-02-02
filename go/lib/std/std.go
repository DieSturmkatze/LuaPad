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

func setIntervalLua(L *lua.LState) int {
	// Get the function and interval from Lua
	fn := L.ToFunction(1)
	ms := L.ToInt(2)

	// Create a JS interval that calls back into Lua
	intervalId := js.Global().Call("setInterval", js.FuncOf(func(this js.Value, args []js.Value) any {
		L.CallByParam(lua.P{
			Fn:      fn,
			NRet:    0,
			Protect: true,
		})
		return nil
	}), ms)

	// Store the interval ID so we can clear it later
	js.Global().Set("_lastInterval", intervalId)

	return 0
}

func Load(L *lua.LState) {
	L.SetGlobal("print", L.NewFunction(printLua))
	L.SetGlobal("setInterval", L.NewFunction(setIntervalLua))
}
