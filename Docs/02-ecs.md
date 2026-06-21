# ecs - entity component system

**package:** `ecs`

**files:**
- `src/ecs/ecs.go` - entities, components, scenes, world
- `src/ecs/input.go` - inputstate
- `src/ecs/camera.go` - camera2d

the ecs package contains most of the game's core data structures. worlds are loaded from json and parsed with gjson. a world contains scenes, scenes contain entities, and entities contain components.

like this: 

```
world 
  └── scene
       └── entities
             └── components
```

---

## entity

an entity is basically litteraly anything that exists in the game world.

internally it stores:
- `raw` - the original json data
- `components` - parsed component data (loaded only when required)

```go
type Entity struct {
    raw        gjson.Result
    components map[string]map[string]string
}
```

### methods

| method | returns | description |
|---|---|---|
| `GetID()` | `string` | gets the id of an entity |
| `GetName()` | `string` | gets the value from the `Name` component of an entity |
| `GetComponents()` | `[]Component` | returns all components on the entity |
| `GetComponent(name string)` | `*Component` | gets a component by name or returns `nil` |
| `HasComponent(name string)` | `bool` | checks if the entity has a component |
| `SetComponent(name, field, value string)` | – | sets a component field. creates the component if needed |

---

## component

a component is just a named collection of string fields.

```go
type Component struct {
    name string
    data map[string]string
}
```

### methods

| method | returns | description |
|---|---|---|
| `TypeOf(name string)` | `bool` | checks if the component is the given type |
| `GetValue(field string)` | `string` | gets the value of a field |
| `SetValue(field, value string)` | – | changes a value on the component copy |

> `SetValue()` only changes the copy you currently have. if you want the change to actually stick, use `Entity.SetComponent()`.
<sup>also im pretty sure ```setvalue()``` shouldve been deprecated.</sup>

---

## scene

a scene is just a bunch of entities.

```go
type Scene struct {
    Raw      gjson.Result
    Entities []*Entity
}
```

---

## world

the world contains everything that's currently loaded.

```go
type World struct {
    RawWorld    []byte
    Scenes      []*Scene
    ActiveScene int // i dont know if this does anything
    Input       *InputState
    Camera      *Camera2D
    Settings    map[string]string
}
```

there's also a global variable called `ecs.ActiveWorld` which points to the currently loaded world.

### constructor

#### `NewWorld(data []byte) *World`

loads a world from json data and builds all scenes and entities.

```go
world := ecs.NewWorld(jsonData)
ecs.ActiveWorld = world
```

### methods

| method | returns | description |
|---|---|---|
| `GetAllEntities()` | `[]*Entity` | returns every entity in every scene |
| `GetEntityByID(id string)` | `*Entity` | finds an entity by id |
| `GetEntityByName(name string)` | `*Entity` | finds an entity by name |
| `GetNumOfEntities()` | `int` | total number of entities |
| `Query(componentName string)` | `[]*Entity` | returns all entities with a specific component |

---

## context

systems get passed a context so context can be swapped out later.

```go
type Context struct {
    World *World
}
```

`ecs.GetContext()` returns a context that points to `ecs.ActiveWorld`.

---

## inputstate

stores keyboard and mouse input. updated every frame by the input system.

<sup>also unfinished</sup>

```go
type InputState struct {
    W, A, S, D, C, E             bool
    Q, F, R, T, Z, X, V, B, N, M bool
    Space                        bool
    Shift, Control               bool
    Up, Down, Left, Right        bool
    Escape, Enter                bool

    MouseX int32
    MouseY int32

    MouseLeft  bool
    MouseRight bool
}
```

---

## camera2d

a very simple camera that litteraly just offsets render positions.

```go
type Camera2D struct {
    OffsetX int32
    OffsetY int32
    Follow  string
}
```

`Follow` should contain an entity name or an empty string.

`ecs.NewCamera()` creates a camera with all values set to zero.

---

## json example

```json
{
  "settings": {
    "bgcolor": "#ffffff"
  },
  "scenes": {
    "scene_name": {
      "entities": [
        {
          "id": 1,
          "components": {
            "Name": { "value": "Player" }, 
            "Transform": { "x": 0, "y": 0 }
          }
        }
      ]
    }
  }
}
```