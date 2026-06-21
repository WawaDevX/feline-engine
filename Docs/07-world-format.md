# world file format – json schema

**file:** `src/runtime/devtests/testproject/leveldata.json` (EXAMPLE JSON FILE)

the engine loads a json world file on startup (usually extracted from a zip as `leveldata.json`). this file defines settings, scenes, and entities.

---

## top level structure

```json
{
  "settings": {
    "bgcolor": "#ffffff"
  },
  "scenes": {
    "scene_name": {
      "entities": [ ... ]
    }
  }
}
```

- `settings` – simple config values for the world. right now only `bgcolor` is used (defaults to white if missing)
- `scenes` – object of scenes (not an array). each key is a scene name and each value contains an `entities` list

---

## entity

each entity is a json object with:

| field | type | required | description |
|---|---|---|---|
| `id` | number | yes | unique entity id |
| `components` | object | yes | component definitions |

---

## components

components live inside the `components` object. each key is the component type name.

each component is just a small object of fields.

---

### name

gives the entity a readable name. used for lookup and scripts.

| field | type | required | description |
|---|---|---|---|
| `value` | string | yes | entity name |

```json
"Name": { "value": "player" }
```

---

### transform

position in world space.

| field | type | required | description |
|---|---|---|---|
| `x` | number | yes | x position |
| `y` | number | yes | y position |

```json
"Transform": { "x": 0, "y": 0 }
```

---

### sprite

draws a texture at the entity position.

| field | type | required | description |
|---|---|---|---|
| `texture` | string | yes | path to png file |

> note: component type is `"Sprite"` not `"Sprite2D"`

```json
"Sprite": { "texture": "assets/player.png" }
```

---

### text

draws text at the entity position.

| field | type | required | description |
|---|---|---|---|
| `value` | string | yes | text to render |

```json
"Text": { "value": "hello world" }
```

---

### script

adds a lua script to the entity.

script file is loaded from `core.projectfiles` under `scripts/`.

| field | type | required | description |
|---|---|---|---|
| `value` | string | yes | script filename (like `test.lua`) |

```json
"Script": { "value": "test.lua" }
```

---

## example

```json
{
  "settings": {
    "bgcolor": "#ffffff"
  },
  "scenes": {
    "scene1": {
      "entities": [
        {
          "id": 1,
          "components": {
            "Text": {
              "value": "cool thing"
            },
            "Transform": {
              "x": 0,
              "y": 0
            },
            "Name": {
              "value": "player"
            },
            "Script": {
              "value": "test.lua"
            }
          }
        },
        {
          "id": 2,
          "components": {
            "Text": {
              "value": "hello\\n"
            },
            "Transform": {
              "x": 0,
              "y": 0
            }
          }
        }
      ]
    }
  }
}
```