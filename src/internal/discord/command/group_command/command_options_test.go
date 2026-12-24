package group_command

import (
	"testing"

	"github.com/bwmarrin/discordgo"
)

func assertRequiredOptionsComeFirst(t *testing.T, path string, options []*discordgo.ApplicationCommandOption) {
	t.Helper()

	seenOptional := ""
	for _, option := range options {
		name := path + " " + option.Name

		if option.Required && seenOptional != "" {
			t.Fatalf("%s is required but follows the optional %s; Discord rejects the whole command", name, seenOptional)
		}
		if !option.Required {
			seenOptional = name
		}

		assertRequiredOptionsComeFirst(t, name, option.Options)
	}
}

func TestGroupCommandOptionsSatisfyDiscordOrdering(t *testing.T) {
	commands := []struct {
		name    string
		command discordgo.ApplicationCommand
	}{
		{"groupgoal", NewGroupGoalCommand(nil, nil).Command},
		{"grouprank", NewGroupRankCommand(nil, nil).Command},
	}

	for _, entry := range commands {
		t.Run(entry.name, func(t *testing.T) {
			assertRequiredOptionsComeFirst(t, entry.name, entry.command.Options)
		})
	}
}
