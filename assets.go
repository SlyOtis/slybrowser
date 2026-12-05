package slybrowser

import (
	"embed"
	_ "embed"
	"io/fs"
)

//go:embed skills/slyb/SKILL.md
var Skill string

//go:embed skills
var skills embed.FS

var SkillTree, _ = fs.Sub(skills, "skills")

//go:embed browser
var Browser embed.FS

//go:embed app raycast
var Assets embed.FS
