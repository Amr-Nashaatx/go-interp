package parser

import (
	"fmt"
	"strings"
)

type Error struct {
	Line int
	Col  int
	Msg  string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%v:%v: %v", e.Line, e.Col, e.Msg)
}

type ErrorList []*Error

func (el ErrorList) Error() string {
	errMsgs := make([]string, len(el))
	for i, e := range el {
		errMsgs[i] = e.Error()
	}

	return strings.Join(errMsgs, "\n")
}

func (el ErrorList) Err() error {
	if len(el) == 0 {
		return nil
	}
	return el
}
