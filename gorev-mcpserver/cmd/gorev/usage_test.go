package main

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTheUsageNamesWhatACommandTakes pins that the usage of a command says what the
// command takes: `gorev template show` takes the alias of a template too, and its
// usage said `<template-id>`. The placeholders are written in English in every
// language: `gorev template list` said `[kategori]`
func TestTheUsageNamesWhatACommandTakes(t *testing.T) {
	usage := func(path ...string) string {
		t.Helper()
		command := newRootCommand()
		for _, name := range path {
			found, _, err := command.Find([]string{name})
			require.NoError(t, err)
			command = found
		}
		return command.Use
	}

	assert.Equal(t, "list [category]", usage("template", "list"))
	assert.Equal(t, "show <template-id-or-alias>", usage("template", "show"))

	var turkish []string
	var walk func(command *cobra.Command)
	walk = func(command *cobra.Command) {
		if strings.ContainsAny(command.Use, "çğıöşü") {
			turkish = append(turkish, command.CommandPath()+" "+command.Use)
		}
		for _, child := range command.Commands() {
			walk(child)
		}
	}
	walk(newRootCommand())
	assert.Empty(t, turkish, "a usage which is written in Turkish")
}
