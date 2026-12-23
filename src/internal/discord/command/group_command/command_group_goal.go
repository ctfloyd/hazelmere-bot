package group_command

import (
	"context"
	"errors"
	"fmt"
	"github.com/bwmarrin/discordgo"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord/command"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
)

const (
	subcommandSet  = "set"
	subcommandList = "list"
)

type GroupGoalHandler struct {
	logger  hz_logger.Logger
	service GroupCommandService
}

func NewGroupGoalCommand(logger hz_logger.Logger, service GroupCommandService) command.DiscordCommand {
	name := "groupgoal"
	minimumRank := 1.0

	return command.DiscordCommand{
		Name:    name,
		GuildId: command.GlobalCommandGuildId,
		Handler: &GroupGoalHandler{logger: logger, service: service},
		Command: discordgo.ApplicationCommand{
			Name:        name,
			Description: "Set and review a group's hiscore goals.",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        subcommandSet,
					Description: "Queue a new goal for a group.",
					Options: []*discordgo.ApplicationCommandOption{
						{
							Type:        discordgo.ApplicationCommandOptionString,
							Name:        "group",
							Description: "The tracked group the goal is for.",
							Required:    true,
						},
						{
							Type:        discordgo.ApplicationCommandOptionInteger,
							Name:        "position",
							Description: "Target a position on the hiscores, for example 500.",
							Required:    false,
							MinValue:    &minimumRank,
						},
						{
							Type:        discordgo.ApplicationCommandOptionString,
							Name:        "overtake",
							Description: "Target another group by name instead of a position.",
							Required:    false,
						},
					},
				},
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        subcommandList,
					Description: "List a group's goals.",
					Options: []*discordgo.ApplicationCommandOption{
						{
							Type:        discordgo.ApplicationCommandOptionString,
							Name:        "group",
							Description: "The tracked group to list goals for.",
							Required:    false,
						},
					},
				},
			},
		},
	}
}

func (h *GroupGoalHandler) HandleCommand(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	defer respond(session, interaction)()

	data := interaction.ApplicationCommandData()
	if len(data.Options) == 0 {
		reply(session, interaction, "Pick either `set` or `list`.")
		return
	}

	sub := data.Options[0]

	switch sub.Name {
	case subcommandSet:
		h.handleSet(session, interaction, sub)
	case subcommandList:
		h.handleList(session, interaction, sub)
	default:
		reply(session, interaction, "Unknown subcommand.")
	}
}

func (h *GroupGoalHandler) handleSet(session *discordgo.Session, interaction *discordgo.InteractionCreate, sub *discordgo.ApplicationCommandInteractionDataOption) {
	options := subOptions(sub)

	group, err := h.service.ResolveGroup(stringOption(options, "group"))
	if err != nil {
		reply(session, interaction, resolveErrorMessage(err))
		return
	}

	position, hasPosition := intOption(options, "position")
	overtake := stringOption(options, "overtake")

	request, err := buildGoalRequest(position, hasPosition, overtake)
	if err != nil {
		reply(session, interaction, err.Error())
		return
	}

	goal, err := h.service.CreateGoal(group.Id, request)
	if err != nil {
		if errors.Is(err, client.ErrInvalidGroupGoal) {
			reply(session, interaction, "That goal was rejected: "+err.Error())
			return
		}

		h.logger.ErrorArgs(context.Background(), "Could not create a goal for group (%s): %v", group.Name, err)
		reply(session, interaction, "Could not save that goal right now.")
		return
	}

	goals, err := h.service.GetGoals(group.Id)
	if err != nil {
		goals = []api.GroupGoal{goal}
	}

	message := CreateGoalSetMessage(group, goal, goals)
	if webhook, err := message.ToWebhookEdit(); err == nil {
		_, _ = session.InteractionResponseEdit(interaction.Interaction, &webhook)
	}
}

func (h *GroupGoalHandler) handleList(session *discordgo.Session, interaction *discordgo.InteractionCreate, sub *discordgo.ApplicationCommandInteractionDataOption) {
	options := subOptions(sub)

	group, err := h.service.ResolveGroup(stringOption(options, "group"))
	if err != nil {
		reply(session, interaction, resolveErrorMessage(err))
		return
	}

	goals, err := h.service.GetGoals(group.Id)
	if err != nil {
		h.logger.ErrorArgs(context.Background(), "Could not list goals for group (%s): %v", group.Name, err)
		reply(session, interaction, "Could not read that group's goals right now.")
		return
	}

	message := CreateGoalListMessage(group, goals)
	if webhook, err := message.ToWebhookEdit(); err == nil {
		_, _ = session.InteractionResponseEdit(interaction.Interaction, &webhook)
	}
}

func buildGoalRequest(position int, hasPosition bool, overtake string) (api.CreateGroupGoalRequest, error) {
	switch {
	case hasPosition && overtake != "":
		return api.CreateGroupGoalRequest{}, errors.New("Pick one: a `position` to reach or a group to `overtake`, not both.")
	case hasPosition:
		return api.CreateGroupGoalRequest{Type: api.GroupGoalTypePosition, TargetRank: position}, nil
	case overtake != "":
		if len(overtake) > api.MaxGroupNameLength {
			return api.CreateGroupGoalRequest{}, fmt.Errorf("A group name can be at most %d characters.", api.MaxGroupNameLength)
		}
		return api.CreateGroupGoalRequest{Type: api.GroupGoalTypeGroup, TargetGroupName: overtake}, nil
	default:
		return api.CreateGroupGoalRequest{}, errors.New("Give the goal a `position` to reach or a group to `overtake`.")
	}
}

func subOptions(sub *discordgo.ApplicationCommandInteractionDataOption) map[string]*discordgo.ApplicationCommandInteractionDataOption {
	options := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(sub.Options))
	for _, option := range sub.Options {
		options[option.Name] = option
	}

	return options
}

func stringOption(options map[string]*discordgo.ApplicationCommandInteractionDataOption, name string) string {
	if option, ok := options[name]; ok {
		return option.StringValue()
	}

	return ""
}

func intOption(options map[string]*discordgo.ApplicationCommandInteractionDataOption, name string) (int, bool) {
	if option, ok := options[name]; ok {
		return int(option.IntValue()), true
	}

	return 0, false
}
