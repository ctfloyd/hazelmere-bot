package group_update

import (
	"fmt"
	"github.com/bwmarrin/discordgo"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-bot/src/internal/constant"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord/command"
	"github.com/ctfloyd/hazelmere-bot/src/internal/format"
	"strings"
	"time"
)

const embedColour = 2719929

const staleAfter = 6 * time.Hour

func CreateMessage(progress api.GroupProgress) command.DiscordMessage {
	return command.DiscordMessage{
		Embeds: []*discordgo.MessageEmbed{
			{
				URL:         "https://api.hazelmere.xyz",
				Type:        discordgo.EmbedTypeRich,
				Title:       fmt.Sprintf("%s — group ironman standings", progress.Group.Name),
				Description: buildDescription(progress),
				Color:       embedColour,
			},
		},
	}
}

func buildDescription(progress api.GroupProgress) string {
	var builder strings.Builder

	builder.WriteString(buildStalePrefix(progress))
	builder.WriteString(buildPositionLine(progress))
	builder.WriteString(buildMovementLine(progress))
	builder.WriteString(buildTotalsLine(progress))

	if contributions := buildContributions(progress); contributions != "" {
		builder.WriteString("\n**Who moved us**\n")
		builder.WriteString(contributions)
	}

	if goalLine := buildGoalLine(progress); goalLine != "" {
		builder.WriteString("\n")
		builder.WriteString(goalLine)
	}

	return builder.String()
}

func buildStalePrefix(progress api.GroupProgress) string {
	if progress.AsOf.IsZero() || time.Since(progress.AsOf) < staleAfter {
		return ""
	}

	return fmt.Sprintf("_Standings could not be refreshed. Showing the last snapshot, from %s._\n\n",
		progress.AsOf.Format("Jan 2 15:04 MST"))
}

func buildPositionLine(progress api.GroupProgress) string {
	if progress.Rank <= 0 {
		return "Not currently placed on the group ironman hiscores.\n"
	}

	return fmt.Sprintf("**Rank %s**\n", format.Int(progress.Rank))
}

func buildMovementLine(progress api.GroupProgress) string {
	if !progress.HasBaseline {
		return "First time on the board — no movement to report yet.\n"
	}

	if progress.PreviousRank <= 0 || progress.Rank <= 0 {
		return ""
	}

	switch {
	case progress.PositionsGained > 0:
		return fmt.Sprintf("📈 Up **%s** %s (was %s)\n",
			format.Int(progress.PositionsGained),
			format.Pluralise(progress.PositionsGained, "place", "places"),
			format.Int(progress.PreviousRank))
	case progress.PositionsGained < 0:
		return fmt.Sprintf("📉 Down **%s** %s (was %s)\n",
			format.Int(-progress.PositionsGained),
			format.Pluralise(-progress.PositionsGained, "place", "places"),
			format.Int(progress.PreviousRank))
	default:
		return "➡️ Holding position.\n"
	}
}

func buildTotalsLine(progress api.GroupProgress) string {
	line := fmt.Sprintf("%s %s total level\n", constant.Emojis[api.ActivityTypeOverall], format.Int(progress.TotalLevel))
	line += fmt.Sprintf("%s total xp\n", format.Int64(progress.TotalXp))

	if progress.HasBaseline && (progress.LevelsGained != 0 || progress.ExperienceGained != 0) {
		line += "\n"
		line += fmt.Sprintf("⬆️ Gained **%s** %s\n",
			format.Int(progress.LevelsGained),
			format.Pluralise(progress.LevelsGained, "level", "levels"))
		line += fmt.Sprintf("⬆️ Gained **%s** xp\n", format.Int64(progress.ExperienceGained))
	}

	return line
}

func buildContributions(progress api.GroupProgress) string {
	if !progress.HasBaseline {
		return ""
	}

	var builder strings.Builder
	for _, member := range progress.Members {
		if member.LevelsGained == 0 && member.ExperienceGained == 0 {
			continue
		}

		builder.WriteString(fmt.Sprintf("• **%s** — %s %s, %s xp\n",
			member.RunescapeName,
			format.Int(member.LevelsGained),
			format.Pluralise(member.LevelsGained, "level", "levels"),
			format.Int64(member.ExperienceGained)))
	}

	if idle := idleMembers(progress); len(idle) > 0 {
		builder.WriteString(fmt.Sprintf("• *Nothing from %s.*\n", format.List(idle)))
	}

	return builder.String()
}

func idleMembers(progress api.GroupProgress) []string {
	idle := make([]string, 0, len(progress.Members))
	for _, member := range progress.Members {
		if member.LevelsGained == 0 && member.ExperienceGained == 0 {
			idle = append(idle, member.RunescapeName)
		}
	}

	return idle
}

func buildGoalLine(progress api.GroupProgress) string {
	goal := progress.ActiveGoal
	if goal == nil {
		return "*No goal set. Give the group something to chase.*\n"
	}

	if _, known := goal.EffectiveTargetRank(); !known {
		return fmt.Sprintf("🎯 Goal: **%s** — waiting on their position to show up on the hiscores.\n", goal.Describe())
	}

	if progress.Rank <= 0 {
		return fmt.Sprintf("🎯 Goal: **%s**\n", goal.Describe())
	}

	if progress.PositionsToGoal <= 0 {
		return fmt.Sprintf("🎯 Goal: **%s** — within reach.\n", goal.Describe())
	}

	line := fmt.Sprintf("🎯 Goal: **%s** — **%s** %s to go.\n",
		goal.Describe(),
		format.Int(progress.PositionsToGoal),
		format.Pluralise(progress.PositionsToGoal, "place", "places"))

	return line + buildHolderLine(progress)
}

func buildHolderLine(progress api.GroupProgress) string {
	goal := progress.ActiveGoal
	if goal.TargetHolderName == "" {
		return ""
	}

	if goal.TargetHolderTotalLevel <= 0 {
		return fmt.Sprintf("    Currently held by **%s**.\n", goal.TargetHolderName)
	}

	line := fmt.Sprintf("    Currently held by **%s** on %s total level.\n",
		goal.TargetHolderName, format.Int(goal.TargetHolderTotalLevel))

	if progress.LevelsToGoal > 0 {
		line += fmt.Sprintf("    **%s** total %s to catch them.\n",
			format.Int(progress.LevelsToGoal),
			format.Pluralise(progress.LevelsToGoal, "level", "levels"))
	}

	return line
}
