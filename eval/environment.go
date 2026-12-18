package eval

import "github.com/Amr-Nashaatx/go-interp/value"

// environment is always handled through a pointer. A block's environment
// keeps a pointer to the very environment it was created in, so a change made
// through either one is seen by both.
type environment struct {
	outer  *environment
	envMap map[string]value.Value
}

func newEnvironment(outer *environment) *environment {
	return &environment{outer: outer, envMap: make(map[string]value.Value)}
}

func (env *environment) inner() *environment {
	return newEnvironment(env)
}

func (env *environment) define(name string, v value.Value) bool {
	if _, exists := env.envMap[name]; exists {
		return true
	}
	env.envMap[name] = v
	return false
}

func (env *environment) get(name string) (value.Value, bool) {
	for curEnv := env; curEnv != nil; curEnv = curEnv.outer {
		if val, ok := curEnv.envMap[name]; ok {
			return val, true
		}
	}
	return value.Null, false
}

func (env *environment) assign(name string, v value.Value) bool {
	for curEnv := env; curEnv != nil; curEnv = curEnv.outer {
		if _, ok := curEnv.envMap[name]; ok {
			curEnv.envMap[name] = v
			return true
		}
	}
	return false
}
