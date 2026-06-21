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
	"context"
	"fmt"
	"strings"
	"time"

	ecs "feline-engine/src/ecs"
	core "feline-engine/src/runtime/core"

	lua "github.com/yuin/gopher-lua"
)

func InitGlobalEnv() {
	if Env != nil {
		Env.Close()
	}
	Env = lua.NewState()
	registerBindings(Env)
}

func Stop() {
	if Env != nil {
		Env.Close()
		Env = nil
	}
	instances = nil
}

func SpawnAllFromWorld() {
	ctx := ecs.GetContext()
	if ctx == nil || ctx.World == nil {
		return
	}

	instances = nil

	for _, e := range ctx.World.GetAllEntities() {
		if !e.HasComponent("Script") {
			continue
		}
		comp := e.GetComponent("Script")
		filename := strings.TrimSpace(comp.GetValue("value"))
		if filename == "" {
			continue
		}
		inst := spawnInstance(e, filename)
		if inst != nil {
			instances = append(instances, inst)
		}
	}
}

func spawnInstance(owner *ecs.Entity, filename string) *ScriptInstance {
	scriptData := core.GetProjectFile("scripts/" + filename)
	if scriptData == nil {
		fmt.Printf("[Script] file not found: scripts/%s\n", filename)
		return nil
	}

	fn, err := Env.LoadString(string(scriptData))
	if err != nil {
		fmt.Printf("[Script] parse error in %s: %v\n", filename, err)
		return nil
	}

	co, _ := Env.NewThread()

	inst := &ScriptInstance{
		Env:     Env,
		Co:      co,
		ChunkFn: fn,
		Started: false,
		Owner:   owner,
		Chunk:   filename,
		WakeUp:  time.Time{},
		Done:    false,
	}

	tickInstance(inst)
	return inst
}

func TickScripts() {
	if Env == nil {
		return
	}

	now := time.Now()
	alive := instances[:0]

	for _, inst := range instances {
		if inst.Done {
			continue
		}
		if !inst.WakeUp.IsZero() && now.Before(inst.WakeUp) {
			alive = append(alive, inst)
			continue
		}
		tickInstance(inst)
		if !inst.Done {
			alive = append(alive, inst)
		}
	}

	instances = alive
}

func tickInstance(inst *ScriptInstance) {
	if Env.Status(inst.Co) == "dead" {
		inst.Done = true
		return
	}

	var fn *lua.LFunction
	if !inst.Started {
		fn = inst.ChunkFn
		inst.Started = true
	}

	st, err, vals := resumeCo(inst, fn)
	if err != nil {
		fmt.Printf("[Script] error in %s: %v\n", inst.Chunk, err)
		inst.Done = true
		return
	}

	switch st {
	case lua.ResumeYield:
		delayMs := 0
		if len(vals) > 0 {
			if n, ok := vals[0].(lua.LNumber); ok {
				delayMs = int(n)
			}
		}
		if delayMs < 0 {
			delayMs = 0
		}
		inst.WakeUp = time.Now().Add(time.Duration(delayMs) * time.Millisecond)
	case lua.ResumeOK:
		inst.Done = true
	}
}

func resumeCo(inst *ScriptInstance, fn *lua.LFunction) (lua.ResumeState, error, []lua.LValue) {
	ctx, cancel := context.WithTimeout(context.Background(), tickBudget)
	defer cancel()
	inst.Co.SetContext(ctx)
	defer inst.Co.RemoveContext()

	return Env.Resume(inst.Co, fn)
}
