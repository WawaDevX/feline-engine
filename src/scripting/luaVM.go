/* ￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣
| Copyright (C) 2026 WawaDev
|
| unauthorized redistribution, modification,
| or resale of this software without permission
| from the original author is prohibited
|
| crafted with suffering and tea <3
\＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿*/

package scripting

import (
	"time"

	ecs "feline-engine/src/ecs"

	lua "github.com/yuin/gopher-lua"
)

// ScriptInstance is one live runtime script attached to one entity.
type ScriptInstance struct {
	Env     *lua.LState
	Co      *lua.LState
	ChunkFn *lua.LFunction
	Started bool
	Owner   *ecs.Entity
	WakeUp  time.Time
	Chunk   string
	Done    bool
}

var (
	instances []*ScriptInstance
	Env       *lua.LState
)

const tickBudget = 2 * time.Millisecond
