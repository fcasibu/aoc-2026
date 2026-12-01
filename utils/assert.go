package utils

import (
	"fmt"
	"runtime"
)

func Assert(cond bool, msg string) {
	_, fullPath, line, _ := runtime.Caller(1)

	if !cond {
		panic(fmt.Sprintf("%s:%d: Assertion Error: %s\n", fullPath, line, msg))
	}
}
