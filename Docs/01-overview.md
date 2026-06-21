# feline engine overview

feline engine is a game engine written in go. it uses raylib for rendering and follows an ecs (entity-component-system) structure.

game worlds are defined in json, and everything in the engine is built around loading that data and running systems over it.

---

## project structure

| file / folder | what it does |
|---|---|
| `src/main.go` | the entry point |
| `src/ecs/ecs.go` | entities, components, scenes, world |
| `src/ecs/input.go` | keyboard + mouse state |
| `src/ecs/camera.go` | 2D camera |
| `src/runtime/runtime.go` | launches game (json or zip), loads assets |
| `src/runtime/core/rendering/renderloop.go` | the main game loop |
| `src/runtime/core/crashhandler.go` | handles crashes |
| `src/runtime/core/project.go` | in-memory project files |
| `src/runtime/assets/` | texture caching |
| `src/scripting/lua.go` | lua bindings (transform, input, sprite, etc) |
| `src/scripting/luaVM.go` | script instances + shared lua state |
| `src/scripting/runtime.go` | script lifecycle |
| `src/scripting/bindings.go` | registers lua globals |
| `src/systems/render/` | text + sprite rendering |
| `src/systems/logic/` | input system |

---

## dependencies

- raylib-go – graphics, window, input
- gopher-lua – lua scripting
- gjson – json parsing for worlds
- beeep – desktop crash notifications

---

## how data flows

```
main.go
  ├─ launchfromzip (dev mode)
  │    ├─ unzip project > core.projectfiles
  │    ├─ find leveldata.json
  │    ├─ ecs.newworld(leveldata)
  │    └─ start gameloop(world)
  │
  └─ launch (normal mode)
       ├─ load json file
       ├─ ecs.newworld(data)
       └─ start gameloop(world)

gameloop:
  ├─ input system
  ├─ lua scripts
  ├─ text system
  └─ sprite system
```

---

## running the engine

```bash
go run src/main.go --dev-test=path/to/project.zip
```

this was the only supported way to run the engine.

without `--dev-test`, it just exits after printing usage.