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
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"

	ecs "feline-engine/src/ecs"

	assets "feline-engine/src/runtime/assets"

	core "feline-engine/src/runtime/core"

	lua "github.com/yuin/gopher-lua"
)

// AssetMgr is set by GameLoop before scripts start, so Sprite bindings can reload textures.
var AssetMgr *assets.AssetManager

/* ─────────────────────────────
   TRANSFORM
──────────────────────────── */

func L_Transform(L *lua.LState) int {
	defer core.Crashrecover("LuaBindings/scriptcalls")

	EntityName := L.ToString(1)
	arg2 := L.ToString(2)
	arg3 := L.ToString(3)

	dimension := arg2
	value := arg3

	isTransformDimension := func(v string) bool {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "x", "y":
			return true
		default:
			return false
		}
	}

	if !isTransformDimension(arg2) && isTransformDimension(arg3) {
		dimension = arg3
		value = arg2
	}

	ctx := ecs.GetContext()

	e := ctx.World.GetEntityByName(EntityName)
	if e == nil {
		fmt.Println(EntityName)
		core.Crash("404", "LuaBindings/scriptcalls", fmt.Errorf("Entity '%s' not found", EntityName))
		return 0
	}
	e.SetComponent("Transform", dimension, value)

	return 0
}

func L_GetTransform(L *lua.LState) int {
	defer core.Crashrecover("LuaBindings/scriptcalls")

	EntityName := L.ToString(1)
	dimension := L.ToString(2)

	ctx := ecs.GetContext()

	e := ctx.World.GetEntityByName(EntityName)
	if e == nil {
		fmt.Println(EntityName)
		core.Crash("404", "LuaBindings/scriptcalls", fmt.Errorf("Entity '%s' not found", EntityName))
		return 0
	}

	value := e.GetComponent("Transform").GetValue(dimension)
	if n, err := strconv.ParseFloat(value, 64); err == nil {
		L.Push(lua.LNumber(n))
	} else {
		L.Push(lua.LString(value))
	}

	return 1
}

/* ─────────────────────────────
   INPUT
──────────────────────────── */

func L_InputKeyDown(L *lua.LState) int {
	defer core.Crashrecover("LuaBindings/scriptcalls")

	key := L.ToString(1)
	ctx := ecs.GetContext()
	if ctx == nil || ctx.World == nil || ctx.World.Input == nil {
		L.Push(lua.LFalse)
		return 1
	}

	down := false
	switch strings.ToUpper(strings.TrimSpace(key)) {
	case "W":
		down = ctx.World.Input.W
	case "A":
		down = ctx.World.Input.A
	case "S":
		down = ctx.World.Input.S
	case "D":
		down = ctx.World.Input.D
	case "C":
		down = ctx.World.Input.C
	case "E":
		down = ctx.World.Input.E
	case "Q":
		down = ctx.World.Input.Q
	case "F":
		down = ctx.World.Input.F
	case "R":
		down = ctx.World.Input.R
	case "T":
		down = ctx.World.Input.T
	case "Z":
		down = ctx.World.Input.Z
	case "X":
		down = ctx.World.Input.X
	case "V":
		down = ctx.World.Input.V
	case "B":
		down = ctx.World.Input.B
	case "N":
		down = ctx.World.Input.N
	case "M":
		down = ctx.World.Input.M
	case "SPACE":
		down = ctx.World.Input.Space
	case "SHIFT":
		down = ctx.World.Input.Shift
	case "CONTROL":
		down = ctx.World.Input.Control
	case "UP":
		down = ctx.World.Input.Up
	case "DOWN":
		down = ctx.World.Input.Down
	case "LEFT":
		down = ctx.World.Input.Left
	case "RIGHT":
		down = ctx.World.Input.Right
	case "ESCAPE":
		down = ctx.World.Input.Escape
	case "ENTER":
		down = ctx.World.Input.Enter
	}

	if down {
		L.Push(lua.LTrue)
	} else {
		L.Push(lua.LFalse)
	}
	return 1
}

func L_InputGetMouseX(L *lua.LState) int {
	ctx := ecs.GetContext()
	if ctx == nil || ctx.World == nil || ctx.World.Input == nil {
		L.Push(lua.LNumber(0))
		return 1
	}
	L.Push(lua.LNumber(ctx.World.Input.MouseX))
	return 1
}

func L_InputGetMouseY(L *lua.LState) int {
	ctx := ecs.GetContext()
	if ctx == nil || ctx.World == nil || ctx.World.Input == nil {
		L.Push(lua.LNumber(0))
		return 1
	}
	L.Push(lua.LNumber(ctx.World.Input.MouseY))
	return 1
}

func L_InputMouseDown(L *lua.LState) int {
	ctx := ecs.GetContext()
	if ctx == nil || ctx.World == nil || ctx.World.Input == nil {
		L.Push(lua.LFalse)
		return 1
	}

	btn := strings.ToUpper(strings.TrimSpace(L.ToString(1)))
	down := false
	switch btn {
	case "LEFT":
		down = ctx.World.Input.MouseLeft
	case "RIGHT":
		down = ctx.World.Input.MouseRight
	}

	if down {
		L.Push(lua.LTrue)
	} else {
		L.Push(lua.LFalse)
	}
	return 1
}

/* ─────────────────────────────
   SPRITE
──────────────────────────── */

func L_SpriteSetTexture(L *lua.LState) int {
	defer core.Crashrecover("LuaBindings/scriptcalls")

	EntityName := L.ToString(1)
	texturePath := L.ToString(2)

	ctx := ecs.GetContext()
	e := ctx.World.GetEntityByName(EntityName)
	if e == nil {
		fmt.Println(EntityName)
		core.Crash("404", "LuaBindings/scriptcalls", fmt.Errorf("Entity '%s' not found", EntityName))
		return 0
	}

	e.SetComponent("Sprite", "texture", texturePath)

	// Preload the texture so it's ready next frame
	if AssetMgr != nil {
		AssetMgr.LoadTexture(texturePath)
	}

	return 0
}

func L_SpriteSetVisible(L *lua.LState) int {
	defer core.Crashrecover("LuaBindings/scriptcalls")

	EntityName := L.ToString(1)
	visible := L.ToBool(2)

	ctx := ecs.GetContext()
	e := ctx.World.GetEntityByName(EntityName)
	if e == nil {
		fmt.Println(EntityName)
		core.Crash("404", "LuaBindings/scriptcalls", fmt.Errorf("Entity '%s' not found", EntityName))
		return 0
	}

	if visible {
		e.SetComponent("Sprite", "visible", "true")
	} else {
		e.SetComponent("Sprite", "visible", "false")
	}

	return 0
}

/* ─────────────────────────────
   MATH
──────────────────────────── */

func L_MathClamp(L *lua.LState) int {
	value := float64(L.ToNumber(1))
	min := float64(L.ToNumber(2))
	max := float64(L.ToNumber(3))

	if value < min {
		value = min
	}
	if value > max {
		value = max
	}

	L.Push(lua.LNumber(value))
	return 1
}

func L_MathRandom(L *lua.LState) int {
	min := L.ToInt(1)
	max := L.ToInt(2)

	if min > max {
		min, max = max, min
	}

	n := rand.Intn(max-min+1) + min
	L.Push(lua.LNumber(n))
	return 1
}

func L_MathDistance(L *lua.LState) int {
	x1 := float64(L.ToNumber(1))
	y1 := float64(L.ToNumber(2))
	x2 := float64(L.ToNumber(3))
	y2 := float64(L.ToNumber(4))

	dx := x2 - x1
	dy := y2 - y1
	d := math.Sqrt(dx*dx + dy*dy)

	L.Push(lua.LNumber(d))
	return 1
}

/* ─────────────────────────────
   DEBUG
──────────────────────────── */

func L_DebugLog(L *lua.LState) int {
	msg := L.ToString(1)
	fmt.Println("[LOG]", msg)
	return 0
}

func L_DebugWarn(L *lua.LState) int {
	msg := L.ToString(1)
	fmt.Println("[WARN]", msg)
	return 0
}

func L_DebugError(L *lua.LState) int {
	msg := L.ToString(1)
	fmt.Println("[ERROR]", msg)
	return 0
}

/* ─────────────────────────────
   FILE
──────────────────────────── */

func L_FileRead(L *lua.LState) int {
	defer core.Crashrecover("LuaBindings/scriptcalls")

	filepath := L.ToString(1)
	data, err := os.ReadFile(filepath)
	if err != nil {
		fmt.Println("[File.Read] error:", err)
		L.Push(lua.LString(""))
		return 1
	}

	L.Push(lua.LString(string(data)))
	return 1
}

func L_FileWrite(L *lua.LState) int {
	defer core.Crashrecover("LuaBindings/scriptcalls")

	filepath := L.ToString(1)
	content := L.ToString(2)

	err := os.WriteFile(filepath, []byte(content), 0644)
	if err != nil {
		fmt.Println("[File.Write] error:", err)
	}

	return 0
}

/* ─────────────────────────────
   CAMERA
──────────────────────────── */

func L_CameraSetPosition(L *lua.LState) int {
	defer core.Crashrecover("LuaBindings/scriptcalls")

	x := L.ToInt(1)
	y := L.ToInt(2)

	ctx := ecs.GetContext()
	if ctx != nil && ctx.World != nil && ctx.World.Camera != nil {
		ctx.World.Camera.OffsetX = int32(x)
		ctx.World.Camera.OffsetY = int32(y)
	}

	return 0
}

func L_CameraFollow(L *lua.LState) int {
	defer core.Crashrecover("LuaBindings/scriptcalls")

	entityName := L.ToString(1)

	ctx := ecs.GetContext()
	if ctx != nil && ctx.World != nil && ctx.World.Camera != nil {
		ctx.World.Camera.Follow = entityName

		// Immediately center on the entity
		e := ctx.World.GetEntityByName(entityName)
		if e != nil {
			if transform := e.GetComponent("Transform"); transform != nil {
				x, _ := strconv.Atoi(transform.GetValue("x"))
				y, _ := strconv.Atoi(transform.GetValue("y"))
				ctx.World.Camera.OffsetX = int32(-x)
				ctx.World.Camera.OffsetY = int32(y)
			}
		}
	}

	return 0
}

/* ─────────────────────────────
   WAIT
──────────────────────────── */

func L_Wait(L *lua.LState) int {
	ms := L.ToInt(1)
	if ms < 0 {
		ms = 0
	}
	return L.Yield(lua.LNumber(ms))
}
