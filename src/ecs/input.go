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
