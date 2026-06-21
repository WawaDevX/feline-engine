/* ￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣
| Copyright (C) 2026 WawaDev
|
| unauthorized redistribution, modification,
| or resale of this software without permission
| from the original author is prohibited
|
| crafted with suffering and tea <3
\＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿*/

package logicsystems

import (
	"feline-engine/src/ecs"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func InputSystem(ctx *ecs.Context) {

	if ctx.World.Input == nil {
		ctx.World.Input = &ecs.InputState{}
	}

	in := ctx.World.Input

	in.W = rl.IsKeyDown(rl.KeyW)
	in.A = rl.IsKeyDown(rl.KeyA)
	in.S = rl.IsKeyDown(rl.KeyS)
	in.D = rl.IsKeyDown(rl.KeyD)
	in.C = rl.IsKeyDown(rl.KeyC)
	in.E = rl.IsKeyDown(rl.KeyE)
	in.Q = rl.IsKeyDown(rl.KeyQ)
	in.F = rl.IsKeyDown(rl.KeyF)
	in.R = rl.IsKeyDown(rl.KeyR)
	in.T = rl.IsKeyDown(rl.KeyT)
	in.Z = rl.IsKeyDown(rl.KeyZ)
	in.X = rl.IsKeyDown(rl.KeyX)
	in.V = rl.IsKeyDown(rl.KeyV)
	in.B = rl.IsKeyDown(rl.KeyB)
	in.N = rl.IsKeyDown(rl.KeyN)
	in.M = rl.IsKeyDown(rl.KeyM)

	in.Space = rl.IsKeyPressed(rl.KeySpace)
	in.Shift = rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)
	in.Control = rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)

	in.Up = rl.IsKeyDown(rl.KeyUp)
	in.Down = rl.IsKeyDown(rl.KeyDown)
	in.Left = rl.IsKeyDown(rl.KeyLeft)
	in.Right = rl.IsKeyDown(rl.KeyRight)

	in.Escape = rl.IsKeyDown(rl.KeyEscape)
	in.Enter = rl.IsKeyDown(rl.KeyEnter)

	in.MouseX = rl.GetMouseX()
	in.MouseY = rl.GetMouseY()

	in.MouseLeft = rl.IsMouseButtonDown(rl.MouseLeftButton)
	in.MouseRight = rl.IsMouseButtonDown(rl.MouseRightButton)
}
