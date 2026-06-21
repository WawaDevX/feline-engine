# scripting – lua integration

**package:** `scripting`

**files:**
- `src/scripting/lua.go` – lua bindings transforms, input handling, sprites, math, debugging, files, camera, wait
- `src/scripting/luaVM.go` – scriptinstance + shared state + ticking
- `src/scripting/runtime.go` – script lifecycle (init, spawn, tick, stop)
- `src/scripting/bindings.go` – global lua api registering

this layer uses a lua 5.1 system using the gopher-lua library. scripts run as coroutines so they can wait with `Wait(ms)` without (hopefully) freezing the whole engine.

---

## architecture

### scriptinstance

every entity with a `Script` component gets a coroutine wrapped in a scriptinstance.

```go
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
```

all scripts share one global lua state (`Env`), but each one runs independently through its coroutine (`Co`).

---

## lifecycle

1. **initglobalenv()**
   - runs one time at startup
   - creates the lua state
   - registers the global functions

2. **spawnallfromworld()**
   - scans entities
   - finds `Script` components
   - loads script file from `core.ProjectFiles`
   - creates scriptinstances

3. **tickscripts()**
   - runs every frame
   - resumes active coroutines

4. **stop()**
   - shuts down lua state
   - clears script instances

---

## tick budget

each script gets ~2ms per frame.

if it goes over:
- execution is stopped
- error is logged

---

## script component

attach scripts like this:

```json
{
  "id": 1,
  "components": {
    "Name": { "value": "Player" },
    "Script": { "value": "test.lua" },
    "Transform": { "x": 0, "y": 0 }
  }
}
```

the `value` is the filename inside `scripts/` from `core.ProjectFiles`.

---

## lua api

everything is exposed as globals.

---

### transform

| function | description |
|---|---|
| `Transform.Set(entity, axis, value)` | sets x or y |
| `Transform.Get(entity, axis)` | gets x or y |

```lua
Transform.Set("Player", "x", Transform.Get("Player", "x") + 1)
```

---

### input

| function | description |
|---|---|
| `Input.KeyDown(key)` | checks if key is held |
| `Input.GetMouseX()` | mouse x |
| `Input.GetMouseY()` | mouse y |
| `Input.MouseDown(button)` | mouse button state |

```lua
if Input.KeyDown("D") then
    Transform.Set("Player", "x", Transform.Get("Player", "x") + 1)
end
```

---

### sprite

| function | description |
|---|---|
| `Sprite.SetTexture(entity, path)` | sets texture + loads it |
| `Sprite.SetVisible(entity, bool)` | toggles visibility |

---

### math

| function | description |
|---|---|
| `Math.Clamp(v, min, max)` | clamps value |
| `Math.Random(min, max)` | random int |
| `Math.Distance(x1,y1,x2,y2)` | distance |

---

### debug

| function | description |
|---|---|
| `Debug.Log(msg)` | log |
| `Debug.Warn(msg)` | warning |
| `Debug.Error(msg)` | error |

---

### file

| function | description |
|---|---|
| `File.Read(path)` | reads real filesystem |
| `File.Write(path, content)` | writes to filesystem |

> note: this bypasses `core.ProjectFiles` and uses the actual disk

---

### camera

| function | description |
|---|---|
| `Camera.SetPosition(x, y)` | sets camera offset |
| `Camera.Follow(entity)` | follows entity position |

---

### wait

| function | description |
|---|---|
| `Wait(ms)` | pauses script coroutine |

```lua
while true do
    Wait(1)
end
```

---

## example script

```lua
while true do
    if Input.KeyDown("D") then
        Transform.Set("Player", "x", Transform.Get("Player", "x") + 1)
    end

    if Input.KeyDown("A") then
        Transform.Set("Player", "x", Transform.Get("Player", "x") - 1)
    end

    if Input.KeyDown("W") then
        Transform.Set("Player", "y", Transform.Get("Player", "y") + 1)
    end

    if Input.KeyDown("S") then
        Transform.Set("Player", "y", Transform.Get("Player", "y") - 1)
    end

    Camera.Follow("Player")

    Wait(1)
end
```

---

## error handling

- parse error > logged, script never starts
- runtime error  > script stops permanently
- tick timeout > logged, retried next frame
- missing entity > hard crash (`core.Crash("404")`)