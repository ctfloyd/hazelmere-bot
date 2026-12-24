package group_command

import (
	"errors"
	"fmt"
	"github.com/bwmarrin/discordgo"
)

func respond(session *discordgo.Session, interaction *discordgo.InteractionCreate) func() {
	_ = session.InteractionRespond(interaction.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	})

	return func() {}
}

func reply(session *discordgo.Session, interaction *discordgo.InteractionCreate, content string) {
	_, _ = session.InteractionResponseEdit(interaction.Interaction, &discordgo.WebhookEdit{
		Content: &content,
	})
}

func optionString(interaction *discordgo.InteractionCreate, name string) string {
	for _, option := range interaction.ApplicationCommandData().Options {
		if option.Name == name {
			return option.StringValue()
		}
	}

	return ""
}

func optionInt(interaction *discordgo.InteractionCreate, name string) (int, bool) {
	for _, option := range interaction.ApplicationCommandData().Options {
		if option.Name == name {
			return int(option.IntValue()), true
		}
	}

	return 0, false
}

func resolveErrorMessage(err error) string {
	switch {
	case errors.Is(err, ErrNoGroupsTracked):
		return "No groups are being tracked yet."
	case errors.Is(err, ErrAmbiguousGroup):
		return fmt.Sprintf("%s — name the group explicitly.", err.Error())
	case errors.Is(err, ErrGroupNotTracked):
		return fmt.Sprintf("%s — check the spelling, or add it first.", err.Error())
	default:
		return "Could not look that group up right now."
	}
}
