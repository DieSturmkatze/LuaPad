package lib

import (
	"LuaPad/lib/draw"

	lua "github.com/yuin/gopher-lua"
	luar "layeh.com/gopher-luar"
)

type libReq interface {
	OnRequire(*lua.LState)
}

var libs = map[string]libReq{
	"draw": &draw.Draw{},
}

func makeModuleLoader(lib libReq) func(*lua.LState) int {
	return func(L *lua.LState) int {
		lib.OnRequire(L)
		luarelement := luar.New(L, lib)
		L.Push(luarelement)
		L.SetGlobal("draw", luarelement)
		return 1
	}
}

func Preload(L *lua.LState) {
	for libname, lib := range libs {
		L.PreloadModule(libname, makeModuleLoader(lib))
	}
}
