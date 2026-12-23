package group_command

import (
	"context"
	"errors"
	"github.com/bwmarrin/discordgo"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord/command"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
)

const rankWindowDays = 1

type GroupRankHandler struct {
	logger  hz_logger.Logger
	service GroupCommandService
}

func NewGroupRankCommand(logger hz_logger.Logger, service GroupCommandService) command.DiscordCommand {
	name := "grouprank"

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

	progress, err := h.service.GetProgress(group.Id, rankWindowDays)
	if err != nil {
		if errors.Is(err, client.ErrSnapshotNotFound) {
			reply(session, interaction, "**"+group.Name+"** has not been snapshotted yet. Give it an hour.")
			return
		}

		h.logger.ErrorArgs(context.Background(), "Could not get progress for group (%s): %v", group.Name, err)
		reply(session, interaction, "Could not read that group's standing right now.")
		return
	}

	message := CreateRankMessage(progress)
	if webhook, err := message.ToWebhookEdit(); err == nil {
		_, _ = session.InteractionResponseEdit(interaction.Interaction, &webhook)
	}
}
