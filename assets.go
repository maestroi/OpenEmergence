// Package openemergence embeds the web page files so one binary is all a
// person needs (GOAL.md conventions).
package openemergence

import "embed"

//go:embed all:web/*
var Web embed.FS
