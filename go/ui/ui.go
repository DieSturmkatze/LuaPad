package ui

import "syscall/js"

func ShowError(err error) {
	errstring := err.Error()
	if errstring == "" {
		errstring = "empty error"
	}
	js.Global().Call("showError", errstring)
}

func EnableCanvas() {
	js.Global().Call("enableCanvas")
}
