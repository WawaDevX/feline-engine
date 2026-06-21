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

import (
	"strings"

	"github.com/tidwall/gjson"
)

type Entity struct {
	raw        gjson.Result
	components map[string]map[string]string
}

func (e *Entity) GetID() string {
	return e.raw.Get("id").String()
}

func (e *Entity) GetName() string {
	comp := e.GetComponent("Name")
	if comp == nil {
		return ""
	}
	return strings.TrimSpace(comp.GetValue("value"))
}

var ActiveWorld *World

type Context struct {
	World *World
}

func GetContext() *Context {
	return &Context{World: ActiveWorld}
}

/* ─────────────────────────────
   COMPONENT API
──────────────────────────── */

type Component struct {
	name string
	data map[string]string
}

func (e *Entity) GetComponents() []Component {
	if e.components == nil {
		e.components = make(map[string]map[string]string)
		e.raw.Get("components").ForEach(func(key, value gjson.Result) bool {
			fields := make(map[string]string)
			value.ForEach(func(fieldKey, fieldValue gjson.Result) bool {
				fields[fieldKey.String()] = fieldValue.String()
				return true
			})
			e.components[key.String()] = fields
			return true
		})
	}

	var comps []Component
	for name, data := range e.components {
		comps = append(comps, Component{name: name, data: data})
	}
	return comps
}

func (c Component) TypeOf(name string) bool {
	return c.name == name
}

func (c Component) GetValue(field string) string {
	return c.data[field]
}

func (c Component) SetValue(field, value string) {
	c.data[field] = value
}

func (e *Entity) HasComponent(name string) bool {
	e.GetComponents()
	_, ok := e.components[name]
	return ok
}

func (e *Entity) GetComponent(name string) *Component {
	e.GetComponents()
	data, ok := e.components[name]
	if !ok {
		return nil
	}
	return &Component{name: name, data: data}
}

func (e *Entity) SetComponent(name, field, value string) {
	e.GetComponents()
	if e.components[name] == nil {
		e.components[name] = make(map[string]string)
	}
	e.components[name][field] = value
}

/* ─────────────────────────────
   SCENE
──────────────────────────── */

type Scene struct {
	Raw      gjson.Result
	Entities []*Entity
}

/* ─────────────────────────────
   WORLD
──────────────────────────── */

type World struct {
	RawWorld    []byte
	Scenes      []*Scene
	ActiveScene int
	Input       *InputState
	Camera      *Camera2D
	Settings    map[string]string
}

func NewWorld(data []byte) *World {
	w := &World{
		RawWorld:    data,
		ActiveScene: 0,
		Settings:    map[string]string{},
	}

	gjson.GetBytes(data, "settings").ForEach(func(key, value gjson.Result) bool {
		w.Settings[key.String()] = value.String()
		return true
	})

	scenes := gjson.GetBytes(data, "scenes")

	scenes.ForEach(func(_, scene gjson.Result) bool {
		s := &Scene{Raw: scene}

		scene.Get("entities").ForEach(func(_, entity gjson.Result) bool {
			s.Entities = append(s.Entities, &Entity{raw: entity})
			return true
		})

		w.Scenes = append(w.Scenes, s)
		return true
	})

	return w
}

func (w *World) GetAllEntities() []*Entity {
	var all []*Entity
	for _, scene := range w.Scenes {
		all = append(all, scene.Entities...)
	}
	return all
}

func (w *World) GetEntityByID(id string) *Entity {
	for _, scene := range w.Scenes {
		for _, e := range scene.Entities {
			if e.GetID() == id {
				return e
			}
		}
	}
	return nil
}

func (w *World) GetEntityByName(name string) *Entity {
	for _, scene := range w.Scenes {
		for _, e := range scene.Entities {
			if e.GetName() == name {
				return e
			}
		}
	}
	return nil
}

func (w *World) GetNumOfEntities() int {
	count := 0
	for _, scene := range w.Scenes {
		count += len(scene.Entities)
	}
	return count
}

func (w *World) Query(componentName string) []*Entity {
	var result []*Entity
	for _, scene := range w.Scenes {
		for _, e := range scene.Entities {
			if e.HasComponent(componentName) {
				result = append(result, e)
			}
		}
	}
	return result
}
