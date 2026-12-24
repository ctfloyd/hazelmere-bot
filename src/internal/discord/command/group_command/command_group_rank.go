package group_command

import (
	"context"
	"errors"
	"github.com/bwmarrin/discordgo"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord/command"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
)

const defaultRankWindowHours = 24
const hoursPerDay = 24

type GroupRankHandler struct {
	logger  hz_logger.Logger
	service GroupCommandService
}

func NewGroupRankCommand(logger hz_logger.Logger, service GroupCommandService) command.DiscordCommand {
	name := "grouprank"
	minimumWindow := 1.0

	return command.DiscordCommand{
		Name:    name,
		GuildId: command.GlobalCommandGuildId,
		Handler: &GroupRankHandler{logger: logger, service: service},
		Command: discordgo.ApplicationCommand{
			Name:        name,
			Description: "Show a group's current position on the group ironman hiscores.",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "group",
					Description: "The tracked group to look up. Optional when only one group is tracked.",
					Required:    false,
				},
				{
					Type:        discordgo.ApplicationCommandOptionInteger,
					Name:        "days",
					Description: "Compare against this many days ago instead of yesterday.",
					Required:    false,
					MinValue:    &minimumWindow,
				},
				{
					Type:        discordgo.ApplicationCommandOptionInteger,
					Name:        "hours",
					Description: "Compare against this many hours ago instead of yesterday.",
					Required:    false,
					MinValue:    &minimumWindow,
				},
			},
		},
	}
}

func (h *GroupRankHandler) HandleCommand(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	defer respond(session, interaction)()

	group, err := h.service.ResolveGroup(optionString(interaction, "group"))
	if err != nil {
		reply(session, interaction, resolveErrorMessage(err))
		return
	}

	hours, err := parseRankWindow(interaction)
	if err != nil {
		reply(session, interaction, err.Error())
		return
	}

	progress, err := h.service.GetProgress(group.Id, hours)
	if err != nil {
		if errors.Is(err, client.ErrSnapshotNotFound) {
			reply(session, interaction, "**"+group.Name+"** has not been snapshotted yet. Give it an hour.")
			return
		}

		h.logger.ErrorArgs(context.Background(), "Could not get progress for group (%s): %v", group.Name, err)
		reply(session, interaction, "Could not read that group's standing right now.")
		return
	}

	message := CreateRankMessage(progress, hours)
	if webhook, err := message.ToWebhookEdit(); err == nil {
		_, _ = session.InteractionResponseEdit(interaction.Interaction, &webhook)
	}
}

func parseRankWindow(interaction *discordgo.InteractionCreate) (int, error) {
	days, hasDays := optionInt(interaction, "days")
	hours, hasHours := optionInt(interaction, "hours")

	return resolveRankWindow(days, hasDays, hours, hasHours)
}

func resolveRankWindow(days int, hasDays bool, hours int, hasHours bool) (int, error) {
	switch {
	case hasDays && hasHours:
		return 0, errors.New("Pick one: `days` or `hours`, not both.")
	case hasHours:
		return hours, nil
	case hasDays:
		return days * hoursPerDay, nil
	default:
		return defaultRankWindowHours, nil
	}
}
