/* ￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣
| Copyright (C) 2026 WawaDev
|
| unauthorized redistribution, modification,
| or resale of this software without permission
| from the original author is prohibited
|
| crafted with suffering and tea <3
\＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿*/

package ecs

// Camera2D holds a simple offset camera used by render systems.
type Camera2D struct {
	OffsetX int32
	OffsetY int32
	Follow  string // entity name to follow, or ""
}

func NewCamera() *Camera2D {
	return &Camera2D{}
}
