package cli

import (
	"fmt"
	"os"
)

func Fail(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}

func Failf(msg string, args ...any) {
	Fail(fmt.Sprintf(msg, args...))
}

func FailErrMsg(err error, msg string) {
	if err != nil {
		Fail(fmt.Sprintf("%s: %v", msg, err))
	}
}
