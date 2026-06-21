/* ￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣￣
| Copyright (C) 2026 WawaDev
|
| unauthorized redistribution, modification,
| or resale of this software without permission
| from the original author is prohibited
|
| crafted with suffering and tea <3
\＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿＿*/

package runtime

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"

	core "feline-engine/src/runtime/core"

	rendering "feline-engine/src/runtime/core/Rendering"

	"feline-engine/src/ecs"
)

func LaunchFromZip(zipPath string) {
	defer core.Crashrecover("Launch Pipeline")

	data, err := os.ReadFile(zipPath)
	if err != nil {
		core.Crash("152", "ReadZip", err)
	}

	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		core.Crash("153", "OpenZip", err)
	}

	core.ProjectFiles = make(map[string][]byte)

	var leveldata []byte

	for _, f := range reader.File {
		if f.FileInfo().IsDir() {
			continue
		}

		rc, err := f.Open()
		if err != nil {
			core.Crash("154", "ReadZipFile", err)
		}

		buf := new(bytes.Buffer)
		_, err = buf.ReadFrom(rc)
		rc.Close()
		if err != nil {
			core.Crash("155", "ReadZipContent", err)
		}

		content := buf.Bytes()
		core.ProjectFiles[f.Name] = content

		if f.Name == "leveldata.json" {
			leveldata = content
		}
	}

	if leveldata == nil {
		core.Crash("156", "MissingLeveldata", fmt.Errorf("leveldata.json not found in zip"))
	}

	world := ecs.NewWorld(leveldata)
	ecs.ActiveWorld = world

	rendering.GameLoop(world)
}

func Launch(jsonfile string) {

	defer core.Crashrecover("Launch Pipeline")
	//-----------------------------------

	data := loadAssets(jsonfile)
	world := ecs.NewWorld(data)
	ecs.ActiveWorld = world

	//-----------------------------------

	rendering.GameLoop(world)
}

/* /──────────────────────────────────────────────────────────
   |				Asset reading layer
   \────────────────────────────────────────────────────────── */

func loadAssets(jsonfile string) []byte {

	trjsonFile, err := os.Open(jsonfile)
	if err != nil {
		core.Crash("150", "ReadAssets", err)
	}
	defer trjsonFile.Close()

	data, err := os.ReadFile(jsonfile)
	if err != nil {
		core.Crash("151", "ReadAssets", err)
	}

	return data
}
