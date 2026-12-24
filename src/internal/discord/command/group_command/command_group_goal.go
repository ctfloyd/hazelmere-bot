package group_command

import (
	"context"
	"errors"
	"fmt"
	"github.com/bwmarrin/discordgo"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord/command"
	"github.com/ctfloyd/hazelmere-bot/src/internal/format"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
	"strconv"
	"strings"
)

const (
	subcommandSet      = "set"
	subcommandList     = "list"
	subcommandCancel   = "cancel"
	subcommandMove     = "move"
	subcommandRetarget = "retarget"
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
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        subcommandCancel,
					Description: "Cancel a goal in a group's queue.",
					Options: []*discordgo.ApplicationCommandOption{
						{
							Type:        discordgo.ApplicationCommandOptionString,
							Name:        "goal",
							Description: "The goal's position in the queue, for example 1 for the current goal.",
							Required:    true,
						},
						{
							Type:        discordgo.ApplicationCommandOptionString,
							Name:        "group",
							Description: "The tracked group the goal belongs to.",
							Required:    false,
						},
					},
				},
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        subcommandMove,
					Description: "Move a goal to a new position in a group's queue.",
					Options: []*discordgo.ApplicationCommandOption{
						{
							Type:        discordgo.ApplicationCommandOptionString,
							Name:        "goal",
							Description: "The goal's current position in the queue.",
							Required:    true,
						},
						{
							Type:        discordgo.ApplicationCommandOptionInteger,
							Name:        "position",
							Description: "The goal's new position in the queue.",
							Required:    true,
							MinValue:    &minimumRank,
						},
						{
							Type:        discordgo.ApplicationCommandOptionString,
							Name:        "group",
							Description: "The tracked group the goal belongs to.",
							Required:    false,
						},
					},
				},
				{
					Type:        discordgo.ApplicationCommandOptionSubCommand,
					Name:        subcommandRetarget,
					Description: "Change what a goal in a group's queue is aiming for.",
					Options: []*discordgo.ApplicationCommandOption{
						{
							Type:        discordgo.ApplicationCommandOptionString,
							Name:        "goal",
							Description: "The goal's position in the queue.",
							Required:    true,
						},
						{
							Type:        discordgo.ApplicationCommandOptionString,
							Name:        "group",
							Description: "The tracked group the goal belongs to.",
							Required:    false,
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
			},
		},
	}
}

func (h *GroupGoalHandler) HandleCommand(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	defer respond(session, interaction)()

	data := interaction.ApplicationCommandData()
	if len(data.Options) == 0 {
		reply(session, interaction, "Pick one of `set`, `list`, `cancel`, `move` or `retarget`.")
		return
	}

	sub := data.Options[0]

	switch sub.Name {
	case subcommandSet:
		h.handleSet(session, interaction, sub)
	case subcommandList:
		h.handleList(session, interaction, sub)
	case subcommandCancel:
		h.handleCancel(session, interaction, sub)
	case subcommandMove:
		h.handleMove(session, interaction, sub)
	case subcommandRetarget:
		h.handleRetarget(session, interaction, sub)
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

func (h *GroupGoalHandler) handleCancel(session *discordgo.Session, interaction *discordgo.InteractionCreate, sub *discordgo.ApplicationCommandInteractionDataOption) {
	options := subOptions(sub)

	group, err := h.service.ResolveGroup(stringOption(options, "group"))
	if err != nil {
		reply(session, interaction, resolveErrorMessage(err))
		return
	}

	goals, err := h.service.GetGoals(group.Id)
	if err != nil {
		h.logger.ErrorArgs(context.Background(), "Could not read goals for group (%s): %v", group.Name, err)
		reply(session, interaction, "Could not read that group's goals right now.")
		return
	}

	goal, err := resolveGoalByPosition(goals, stringOption(options, "goal"))
	if err != nil {
		reply(session, interaction, err.Error())
		return
	}

	if _, err := h.service.CancelGoal(goal.Id); err != nil {
		if errors.Is(err, client.ErrInvalidGroupGoal) {
			reply(session, interaction, "That goal could not be cancelled: "+err.Error())
			return
		}

		h.logger.ErrorArgs(context.Background(), "Could not cancel goal (%s) for group (%s): %v", goal.Id, group.Name, err)
		reply(session, interaction, "Could not cancel that goal right now.")
		return
	}

	h.replyWithQueue(session, interaction, group, goals)
}

func (h *GroupGoalHandler) handleMove(session *discordgo.Session, interaction *discordgo.InteractionCreate, sub *discordgo.ApplicationCommandInteractionDataOption) {
	options := subOptions(sub)

	group, err := h.service.ResolveGroup(stringOption(options, "group"))
	if err != nil {
		reply(session, interaction, resolveErrorMessage(err))
		return
	}

	goals, err := h.service.GetGoals(group.Id)
	if err != nil {
		h.logger.ErrorArgs(context.Background(), "Could not read goals for group (%s): %v", group.Name, err)
		reply(session, interaction, "Could not read that group's goals right now.")
		return
	}

	goal, err := resolveGoalByPosition(goals, stringOption(options, "goal"))
	if err != nil {
		reply(session, interaction, err.Error())
		return
	}

	newPosition, _ := intOption(options, "position")

	if _, err := h.service.MoveGoal(goal.Id, newPosition); err != nil {
		if errors.Is(err, client.ErrInvalidGroupGoal) {
			reply(session, interaction, "That goal could not be moved: "+err.Error())
			return
		}

		h.logger.ErrorArgs(context.Background(), "Could not move goal (%s) for group (%s): %v", goal.Id, group.Name, err)
		reply(session, interaction, "Could not move that goal right now.")
		return
	}

	h.replyWithQueue(session, interaction, group, goals)
}

func (h *GroupGoalHandler) handleRetarget(session *discordgo.Session, interaction *discordgo.InteractionCreate, sub *discordgo.ApplicationCommandInteractionDataOption) {
	options := subOptions(sub)

	group, err := h.service.ResolveGroup(stringOption(options, "group"))
	if err != nil {
		reply(session, interaction, resolveErrorMessage(err))
		return
	}

	goals, err := h.service.GetGoals(group.Id)
	if err != nil {
		h.logger.ErrorArgs(context.Background(), "Could not read goals for group (%s): %v", group.Name, err)
		reply(session, interaction, "Could not read that group's goals right now.")
		return
	}

	goal, err := resolveGoalByPosition(goals, stringOption(options, "goal"))
	if err != nil {
		reply(session, interaction, err.Error())
		return
	}

	position, hasPosition := intOption(options, "position")
	overtake := stringOption(options, "overtake")

	request, err := buildRetargetRequest(position, hasPosition, overtake)
	if err != nil {
		reply(session, interaction, err.Error())
		return
	}

	if _, err := h.service.RetargetGoal(goal.Id, request); err != nil {
		if errors.Is(err, client.ErrInvalidGroupGoal) {
			reply(session, interaction, "That retarget was rejected: "+err.Error())
			return
		}

		h.logger.ErrorArgs(context.Background(), "Could not retarget goal (%s) for group (%s): %v", goal.Id, group.Name, err)
		reply(session, interaction, "Could not retarget that goal right now.")
		return
	}

	h.replyWithQueue(session, interaction, group, goals)
}

func (h *GroupGoalHandler) replyWithQueue(session *discordgo.Session, interaction *discordgo.InteractionCreate, group api.Group, fallback []api.GroupGoal) {
	goals, err := h.service.GetGoals(group.Id)
	if err != nil {
		goals = fallback
	}

	message := CreateGoalListMessage(group, goals)
	if webhook, err := message.ToWebhookEdit(); err == nil {
		_, _ = session.InteractionResponseEdit(interaction.Interaction, &webhook)
	}
}

func resolveGoalByPosition(goals []api.GroupGoal, raw string) (api.GroupGoal, error) {
	position, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return api.GroupGoal{}, errors.New("`goal` must be the number of the goal in the queue, for example 1 for the current goal.")
	}

	if position < 1 || position > len(goals) {
		return api.GroupGoal{}, fmt.Errorf("That group has %s %s queued; `goal` must be between 1 and %d.", format.Int(len(goals)), format.Pluralise(len(goals), "goal", "goals"), len(goals))
	}

	return goals[position-1], nil
}

func buildRetargetRequest(position int, hasPosition bool, overtake string) (api.RetargetGroupGoalRequest, error) {
	created, err := buildGoalRequest(position, hasPosition, overtake)
	if err != nil {
		return api.RetargetGroupGoalRequest{}, err
	}

	return api.RetargetGroupGoalRequest{TargetRank: created.TargetRank, TargetGroupName: created.TargetGroupName}, nil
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
