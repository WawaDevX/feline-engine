/* ￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣
| Copyright (C) 2026 WawaDev
|
| unauthorized redistribution, modification,
| or resale of this software without permission
| from the original author is prohibited
|
| crafted with suffering and tea <3
\＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿*/

package scripting

import lua "github.com/yuin/gopher-lua"

func registerBindings(L *lua.LState) {
	// Transform
	tr := L.NewTable()
	L.SetField(tr, "Set", L.NewFunction(L_Transform))
	L.SetField(tr, "Get", L.NewFunction(L_GetTransform))
	L.SetGlobal("Transform", tr)

	// Input
	it := L.NewTable()
	L.SetField(it, "KeyDown", L.NewFunction(L_InputKeyDown))
	L.SetField(it, "GetMouseX", L.NewFunction(L_InputGetMouseX))
	L.SetField(it, "GetMouseY", L.NewFunction(L_InputGetMouseY))
	L.SetField(it, "MouseDown", L.NewFunction(L_InputMouseDown))
	L.SetGlobal("Input", it)

	// Sprite
	st := L.NewTable()
	L.SetField(st, "SetTexture", L.NewFunction(L_SpriteSetTexture))
	L.SetField(st, "SetVisible", L.NewFunction(L_SpriteSetVisible))
	L.SetGlobal("Sprite", st)

	// Math
	mt := L.NewTable()
	L.SetField(mt, "Clamp", L.NewFunction(L_MathClamp))
	L.SetField(mt, "Random", L.NewFunction(L_MathRandom))
	L.SetField(mt, "Distance", L.NewFunction(L_MathDistance))
	L.SetGlobal("Math", mt)

	// Debug
	dt := L.NewTable()
	L.SetField(dt, "Log", L.NewFunction(L_DebugLog))
	L.SetField(dt, "Warn", L.NewFunction(L_DebugWarn))
	L.SetField(dt, "Error", L.NewFunction(L_DebugError))
	L.SetGlobal("Debug", dt)

	// File
	ft := L.NewTable()
	L.SetField(ft, "Read", L.NewFunction(L_FileRead))
	L.SetField(ft, "Write", L.NewFunction(L_FileWrite))
	L.SetGlobal("File", ft)

	// Camera
	ct := L.NewTable()
	L.SetField(ct, "SetPosition", L.NewFunction(L_CameraSetPosition))
	L.SetField(ct, "Follow", L.NewFunction(L_CameraFollow))
	L.SetGlobal("Camera", ct)

	// Wait
	L.SetGlobal("Wait", L.NewFunction(L_Wait))
}
