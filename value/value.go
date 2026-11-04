package value

import "strconv"

type Type string

type Tag uint8

const (
	NumberType  Type = "number"
	BooleanType Type = "boolean"
	NullType    Type = "null"
)

const (
	null Tag = iota
	number
	boolean
)

var tagToType = map[Tag]Type{
	null:    NullType,
	number:  NumberType,
	boolean: BooleanType,
}

type Value struct {
	tag     Tag
	payload float64
}

var True = Value{
	tag:     2,
	payload: 1,
}

var False = Value{
	tag:     2,
	payload: 0,
}

var Null = Value{
	tag:     0,
	payload: 0,
}

func (v Value) Type() Type {
	return tagToType[v.tag]
}

func (v Value) String() string {
	switch v.tag {
	case number:
		return strconv.FormatFloat(v.payload, 'f', -1, 64)
	case boolean:
		switch v.payload {
		case 0:
			return "false"
		case 1:
			return "true"
		}
	case null:
		return "null"
	}
	return ""
}

func WrapNum(f float64) Value {
	return Value{tag: number, payload: f}
}
func WrapBool(b bool) Value {
	payload := 0
	if b {
		payload = 1
	}
	return Value{tag: boolean, payload: float64(payload)}
}

func UnwrapNum(v Value) (float64, bool) {
	if v.tag == number {
		return v.payload, true
	}
	return 0, false
}
func Truthy(v Value) bool {
	if v.tag == null || v == False {
		return false
	}
	return true
}
func Equal(a, b Value) bool {
	if a.tag != b.tag {
		return false
	}
	switch a.tag {
	case number:
		x1, _ := UnwrapNum(a)
		x2, _ := UnwrapNum(b)

		return x1 == x2
	case boolean:
		return a.payload == b.payload

	case null:
		return true
	}

	return false
}
