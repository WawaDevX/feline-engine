/* ￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣
| Copyright (C) 2026 WawaDev
|
| unauthorized redistribution, modification,
| or resale of this software without permission
| from the original author is prohibited
|
| crafted with suffering and tea <3
\＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿*/

package core

import (
	"feline-engine/src/ecs"
	"strconv"
	"strings"

	assets "feline-engine/src/runtime/assets"

	rl "github.com/gen2brain/raylib-go/raylib"

	rendersystems "feline-engine/src/systems/render"

	logicsystems "feline-engine/src/systems/logic"

	scripting "feline-engine/src/scripting"

	core "feline-engine/src/runtime/core"
)

func parseHexColor(hex string, fallback rl.Color) rl.Color {
	h := strings.TrimSpace(hex)
	h = strings.TrimPrefix(h, "#")
	if len(h) != 6 {
		return fallback
	}

	r, errR := strconv.ParseUint(h[0:2], 16, 8)
	g, errG := strconv.ParseUint(h[2:4], 16, 8)
	b, errB := strconv.ParseUint(h[4:6], 16, 8)
	if errR != nil || errG != nil || errB != nil {
		return fallback
	}

	return rl.NewColor(uint8(r), uint8(g), uint8(b), 255)
}

func GameLoop(world *ecs.World) {
	rl.SetConfigFlags(rl.FlagWindowAlwaysRun)
	rl.InitWindow(800, 450, "Feline Engine")
	rl.DisableEventWaiting()
	rl.SetTargetFPS(60)
	assetmngr := assets.NewAssetManager()

	scripting.AssetMgr = assetmngr

	bgColor := rl.RayWhite
	if world != nil && world.Settings != nil {
		if hex, ok := world.Settings["bgcolor"]; ok {
			bgColor = parseHexColor(hex, bgColor)
		}
	}

	world.Camera = ecs.NewCamera()

	ctx := &ecs.Context{
		World: world,
	}

	defer rl.CloseWindow()

	scripting.InitGlobalEnv()
	scripting.SpawnAllFromWorld()
	defer scripting.Stop()

	for !rl.WindowShouldClose() {
		func() {
			defer core.Crashrecover("MainLoop")

			logicsystems.InputSystem(ctx)

			scripting.TickScripts()

			rl.BeginDrawing()
			rl.ClearBackground(bgColor)

			rendersystems.TextSystem(ctx, assetmngr)
			rendersystems.SpriteSystem(ctx, assetmngr)

			rl.EndDrawing()
		}()
	}
}
