# runtime – launch, crash handling & project files

**package:** `runtime`

**files:**
- `src/runtime/runtime.go` – launcher (json + zip), asset loading
- `src/runtime/core/rendering/renderloop.go` – main game loop
- `src/runtime/core/crashhandler.go` – crash handling
- `src/runtime/core/project.go` – in-memory project storage

---

## launch pipeline

### `Launch(jsonfile string)`

basic launch from a json world file. only kept for builds that the editor previews wouldve used, not really used anymore (zip launch is the main one).

```go
func Launch(jsonfile string) {
    defer core.Crashrecover("Launch Pipeline")

    data := loadAssets(jsonfile)
    world := ecs.NewWorld(data)

    ecs.ActiveWorld = world
    rendering.GameLoop(world)
}
```

what it does:

1. sets up crash recovery (so it doesn’t fully die on panic)
2. reads json from disk
3. builds the world (`ecs.NewWorld`)
4. stores it in `ecs.ActiveWorld`
5. starts the game loop

---

### `LaunchFromZip(zipPath string)`

this is the main dev entry point. runs a project directly from a `.zip`.

```go
func LaunchFromZip(zipPath string) {
    defer core.Crashrecover("Launch Pipeline")

    // 1. read zip
    // 2. unpack into core.ProjectFiles
    // 3. find leveldata.json
    // 4. build world
    // 5. start game loop
}
```

flow:

1. reads zip file
2. unpacks everything into `core.ProjectFiles` (just a `map[string][]byte`)
3. looks for `leveldata.json`
4. parses the world
5. sets `ecs.ActiveWorld`
6. enters game loop

---

## asset loading

### `loadAssets(jsonfile string) []byte`

just reads a file and returns raw bytes.

if it fails, it kills the engine with error codes `150` or `151`.

```go
func loadAssets(jsonfile string) []byte
```

---

## project files

### `ProjectFiles`

global inside-memory storage for everything in a zip project.

```go
var ProjectFiles map[string][]byte
```

just acts like a fake filesystem.

---

### `GetProjectFile(path string) []byte`

gets a file from memory.

```go
data := core.GetProjectFile("scripts/test.lua")
```

returns `nil` if it doesn’t exist.

---

## crash handling

### `Crash(errorcode, stage string, err error)`

hard stop error handler.

- prints formatted error
- shows desktop notification (beeep)
- kills the program

```go
core.Crash("150", "ReadAssets", err)
```

---

### `Crashrecover(stage string)`

defer-based panic catcher.

if something panics it:

1. prints crash info
2. shows desktop alert
3. closes raylib window if open
4. exits with code 1

important note: this won’t save you from segfaults or memory corruption stuff.

---

## game loop

### `GameLoop(world *ecs.World)`

located in `renderloop.go`

sets up raylib and runs the main frame loop.

```go
func GameLoop(world *ecs.World) {
    rl.InitWindow(800, 450, "Feline Engine")
    rl.SetTargetFPS(60)

    assetmngr := assets.NewAssetManager()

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
```

frame order:

1. input system
2. script ticking
3. begin frame
4. clear screen
5. text rendering
6. sprite rendering
7. end frame

---