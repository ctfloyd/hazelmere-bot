package group_command

import (
	"fmt"
	"github.com/bwmarrin/discordgo"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord/command"
	"github.com/ctfloyd/hazelmere-bot/src/internal/format"
	"strings"
)

const embedColour = 2719929

func CreateRankMessage(progress api.GroupProgress) command.DiscordMessage {
	return embed(
		fmt.Sprintf("%s — current standing", progress.Group.Name),
		buildRankDescription(progress),
	)
}

func buildRankDescription(progress api.GroupProgress) string {
	var builder strings.Builder

	if progress.Rank > 0 {
		builder.WriteString(fmt.Sprintf("**Rank %s**", format.Int(progress.Rank)))
		if progress.Prestiged {
			builder.WriteString(" ✨ *prestiged*")
		}
		builder.WriteString("\n")
	} else {
		builder.WriteString("Not currently placed on the group ironman hiscores.\n")
	}

	builder.WriteString(fmt.Sprintf("%s total level · %s total xp\n",
		format.Int(progress.TotalLevel), format.Int64(progress.TotalXp)))

	if progress.HasBaseline && progress.Rank > 0 && progress.PreviousRank > 0 {
		switch {
		case progress.PositionsGained > 0:
			builder.WriteString(fmt.Sprintf("📈 Up **%s** %s in the last day.\n",
				format.Int(progress.PositionsGained),
				format.Pluralise(progress.PositionsGained, "place", "places")))
		case progress.PositionsGained < 0:
			builder.WriteString(fmt.Sprintf("📉 Down **%s** %s in the last day.\n",
				format.Int(-progress.PositionsGained),
				format.Pluralise(-progress.PositionsGained, "place", "places")))
		default:
			builder.WriteString("➡️ No movement in the last day.\n")
		}
	}

	if !progress.AsOf.IsZero() {
		builder.WriteString(fmt.Sprintf("\n_As of %s._", progress.AsOf.Format("Jan 2 15:04 MST")))
	}

	return builder.String()
}

func CreateGoalSetMessage(group api.Group, created api.GroupGoal, all []api.GroupGoal) command.DiscordMessage {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("Queued **%s** for **%s**.\n", created.Describe(), group.Name))
	builder.WriteString(buildQueue(all))

	return embed("Goal added", builder.String())
}

func CreateGoalListMessage(group api.Group, goals []api.GroupGoal) command.DiscordMessage {
	return embed(fmt.Sprintf("%s — goals", group.Name), buildQueue(goals))
}

func buildQueue(goals []api.GroupGoal) string {
	if len(goals) == 0 {
		return "No goals set."
	}

	var builder strings.Builder
	current := true

	for _, goal := range goals {
		switch goal.Status {
		case api.GroupGoalStatusAchieved:
			builder.WriteString(fmt.Sprintf("✅ ~~%s~~", goal.Describe()))
			if goal.AchievedRank > 0 {
				builder.WriteString(fmt.Sprintf(" — reached %s", format.Ordinal(goal.AchievedRank)))
			}
			builder.WriteString("\n")
		case api.GroupGoalStatusCancelled:
			builder.WriteString(fmt.Sprintf("🚫 ~~%s~~\n", goal.Describe()))
		default:
			if current {
				builder.WriteString(fmt.Sprintf("🎯 **%s** — current\n", goal.Describe()))
				current = false
			} else {
				builder.WriteString(fmt.Sprintf("▪️ %s\n", goal.Describe()))
			}
		}
	}

	return builder.String()
}

func embed(title string, description string) command.DiscordMessage {
	return command.DiscordMessage{
		Embeds: []*discordgo.MessageEmbed{
			{
				URL:         "https://api.hazelmere.xyz",
				Type:        discordgo.EmbedTypeRich,
				Title:       title,
				Description: description,
				Color:       embedColour,
			},
		},
	}
}
