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

func SpriteSystem(ctx *ecs.Context, assets *assets.AssetManager) {
	entities := ctx.World.Query("Sprite")

	for _, entity := range entities {
		comp := entity.GetComponent("Sprite")
		if comp == nil {
			continue
		}

		transform := entity.GetComponent("Transform")
		if transform == nil {
			continue
		}

		x, _ := strconv.Atoi(transform.GetValue("x"))
		y, _ := strconv.Atoi(transform.GetValue("y"))

		// Apply camera offset
		camX := int32(0)
		camY := int32(0)
		if ctx.World.Camera != nil {
			camX = ctx.World.Camera.OffsetX
			camY = ctx.World.Camera.OffsetY
		}

		texturePath := comp.GetValue("texture")
		tex := assets.LoadTexture(texturePath)

		screenW := int32(rl.GetScreenWidth())
		screenH := int32(rl.GetScreenHeight())

		targetX := (screenW / 2) - (tex.Width / 2) + int32(x) + camX
		targetY := (screenH / 2) - (tex.Height / 2) - int32(y) + camY

		rl.DrawTexture(tex, targetX, targetY, rl.White)
	}
}
