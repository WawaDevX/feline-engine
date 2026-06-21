/* ￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣
| Copyright (C) 2026 WawaDev
|
| unauthorized redistribution, modification,
| or resale of this software without permission
| from the original author is prohibited
|
| crafted with suffering and tea <3
\＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿*/

package core

import (
	"fmt"
	"os"

	beeep "github.com/gen2brain/beeep"

	rl "github.com/gen2brain/raylib-go/raylib"
)

/* ￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣
| generic level crash handler only
|
| cannot recover from:
|   - segfaults
|   - corrupted stack states
|   - invalid memory execution
|
| the engine may not even know it crashed
|
| intended for runtime/gameplay level faults
\＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿*/

func Crash(errorcode string, stage string, err error) {

	msg := fmt.Sprintf(
		"The engine has terminated due to a fatal error:\nStage: %s\nError Code: %s\nDetails: %v",
		stage,
		errorcode,
		err,
	)

	fmt.Println(msg)
	beeep.Alert("Engine Crash", msg, "")
	os.Exit(1)
}

func Crashrecover(stage string) {
	if r := recover(); r != nil {

		msg := fmt.Sprintf(
			"The engine runtime has crashed\nStage: %s\nReason: %v",
			stage,
			r,
		)

		fmt.Println(msg)
		beeep.Alert("Engine Runtime Crash", msg, "")

		if rl.IsWindowReady() {
			rl.CloseWindow()
		}

		os.Exit(1)
	}
}
