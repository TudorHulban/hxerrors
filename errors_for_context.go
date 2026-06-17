package hxerrors

import (
	"github.com/tudorhulban/hxhelpers"
)

type ErrContextValueNotFound struct {
	ValueCtx string

	stack []uintptr
}

func (e ErrContextValueNotFound) Error() string {
	return hxhelpers.Sprintf(
		"value %s not found in context",
		e.ValueCtx,
	)
}

func (ErrContextValueNotFound) Unwrap() error {
	return nil
}

func (e *ErrContextValueNotFound) StackTrace() []uintptr {
	if e == nil {
		return nil
	}

	return e.stack
}
