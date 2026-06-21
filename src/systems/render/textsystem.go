/* ￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣
| Copyright (C) 2026 WawaDev
|
| unauthorized redistribution, modification,
| or resale of this software without permission
| from the original author is prohibited
|
| crafted with suffering and tea <3
\＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿*/

package rendersystems

import (
	"strconv"

	"feline-engine/src/ecs"

	assets "feline-engine/src/runtime/assets"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TextSystem(ctx *ecs.Context, assets *assets.AssetManager) {
	entities := ctx.World.Query("Text")

	for _, entity := range entities {
		comp := entity.GetComponent("Text")
		if comp == nil {
			continue
		}

		transform := entity.GetComponent("Transform")
		if transform == nil {
			continue
		}

		x, _ := strconv.Atoi(transform.GetValue("x"))
		y, _ := strconv.Atoi(transform.GetValue("y"))
		text := comp.GetValue("value")

		// Apply camera offset
		camX := int32(0)
		camY := int32(0)
		if ctx.World.Camera != nil {
			camX = ctx.World.Camera.OffsetX
			camY = ctx.World.Camera.OffsetY
		}

		fontSize := int32(20)

		width := rl.MeasureText(text, fontSize)
		screenW := int32(rl.GetScreenWidth())
		screenH := int32(rl.GetScreenHeight())

		targetX := (screenW / 2) - (width / 2) + int32(x) + camX
		targetY := (screenH / 2) - (fontSize / 2) - int32(y) + camY

		rl.DrawText(text, targetX, targetY, fontSize, rl.Black)
	}
}
