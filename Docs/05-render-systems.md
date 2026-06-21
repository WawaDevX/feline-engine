# render systems – text and sprite drawing

**package:** `rendersystems`

**files:**
- `src/systems/render/textsystem.go` – text rendering system
- `src/systems/render/spritesystem.go` – sprite rendering system

both files use `package rendersystems` and get passed an `*ecs.Context` plus an `*assets.AssetManager`.

---

## textsystem

### `TextSystem(ctx *ecs.Context, assets *assets.AssetManager)`

finds all entities with a `Text` component and draws them on screen. they also need a `Transform` component so we know where to put them.

#### required components

| component | fields | description |
|---|---|---|
| `Text` | `value` | the actual string to render |
| `Transform` | `x`, `y` | position offset |

---

#### behavior

- font size is hardcoded to `20` <sub>because its unfinished</sub>
- everything is centered on screen first, then offset by transform 
- camera offset is applied
- y is flipped (because screen coords go down, world coords go up)
- rendered using `rl.DrawText` in black

```go
func TextSystem(ctx *ecs.Context, assets *assets.AssetManager) {
    entities := ctx.World.Query("Text")

    for _, entity := range entities {
        comp := entity.GetComponent("Text")
        transform := entity.GetComponent("Transform")

        x, _ := strconv.Atoi(transform.GetValue("x"))
        y, _ := strconv.Atoi(transform.GetValue("y"))

        text := comp.GetValue("value")

        // camera offset + centering + draw
    }
}
```

---

#### example json

```json
{
  "id": 1,
  "components": {
    "Name": { "value": "Title" },
    "Text": { "value": "Hello, Feline!" },
    "Transform": { "x": 0, "y": -100 }
  }
}
```

---

## spritesystem

### `SpriteSystem(ctx *ecs.Context, assets *assets.AssetManager)`

same idea as text system, but for textures instead of text.

requires `Sprite` + `Transform`.

#### required components

| component | fields | description |
|---|---|---|
| `Sprite` | `texture` | path to image file |
| `Transform` | `x`, `y` | world position |

---

#### behavior

- textures are loaded through `assets.LoadTexture` (cached)
- sprite is centered on screen first
- then offset using transform
- camera offset applied
- y axis flipped
- drawn with `rl.White`

```go
func SpriteSystem(ctx *ecs.Context, assets *assets.AssetManager) {
    entities := ctx.World.Query("Sprite")

    for _, entity := range entities {
        comp := entity.GetComponent("Sprite")
        transform := entity.GetComponent("Transform")

        x, _ := strconv.Atoi(transform.GetValue("x"))
        y, _ := strconv.Atoi(transform.GetValue("y"))

        texturePath := comp.GetValue("texture")
        tex := assets.LoadTexture(texturePath)

        // camera offset + centering + draw
    }
}
```

---

#### example json

```json
{
  "id": 2,
  "components": {
    "Name": { "value": "Player" },
    "Sprite": { "texture": "assets/player.png" },
    "Transform": { "x": 300, "y": 200 }
  }
}
```

---

## draw order

in the game loop:

1. text system
2. sprite system

so sprites will always render on top of text. <sub>That is horrible behaviour but once again this engine is unfinished</sub>

---

## camera offset

both systems apply:

- `ctx.World.Camera.OffsetX`
- `ctx.World.Camera.OffsetY`

this makes the camera move everything in the world instead of moving the player.