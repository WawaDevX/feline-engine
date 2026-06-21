/* ￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣
| Copyright (C) 2026 WawaDev
|
| unauthorized redistribution, modification,
| or resale of this software without permission
| from the original author is prohibited
|
| crafted with suffering and tea <3
\＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿*/

package assets

import rl "github.com/gen2brain/raylib-go/raylib"

// AssetManager handles texture caching
type AssetManager struct {
	textures map[string]rl.Texture2D
}

// Create a new asset manager
func NewAssetManager() *AssetManager {
	return &AssetManager{
		textures: make(map[string]rl.Texture2D),
	}
}

// LoadTexture returns cached texture or loads it once
func (a *AssetManager) LoadTexture(path string) rl.Texture2D {
	// check cache first
	if tex, ok := a.textures[path]; ok {
		return tex
	}

	// load from disk only once
	tex := rl.LoadTexture(path)

	// store in cache
	a.textures[path] = tex

	return tex
}

// Optional: check if texture exists in cache
func (a *AssetManager) HasTexture(path string) bool {
	_, ok := a.textures[path]
	return ok
}

// Unload all textures (call on shutdown)
func (a *AssetManager) UnloadAll() {
	for _, tex := range a.textures {
		rl.UnloadTexture(tex)
	}

	// reset map
	a.textures = make(map[string]rl.Texture2D)
}
