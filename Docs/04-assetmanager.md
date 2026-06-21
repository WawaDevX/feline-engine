# asset manager – texture caching

**package:** `assets`  
**file:** `src/runtime/assets/assetmanager.go`

this is a small wrapper around raylib textures. it just makes sure each texture is only loaded once and then reused instead of reloading from disk every time.

---

## assetmanager

```go
type AssetManager struct {
    textures map[string]rl.Texture2D
}
```

basically just a cache:
- key = file path
- value = loaded texture

---

## creating one

### `NewAssetManager() *AssetManager`

makes a new empty cache.

```go
assetmngr := assets.NewAssetManager()
```

---

## methods

### `LoadTexture(path string) rl.Texture2D`

loads a texture if it hasn’t been loaded yet, otherwise returns the cached version.

```go
tex := assetmngr.LoadTexture("player.png")
rl.DrawTexture(tex, x, y, rl.White)
```

how it works:
- if texture exists in cache → return it
- if not → load from disk, store it, return it

---

### `HasTexture(path string) bool`

checks if a texture is already in the cache.

```go
if assetmngr.HasTexture("enemy.png") {
    // already loaded somewhere
}
```

---

### `UnloadAll()`

clears everything from memory + gpu.

should be called when the engine shuts down.

```go
defer assetmngr.UnloadAll()
```

---