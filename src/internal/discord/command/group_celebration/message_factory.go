package group_celebration

import (
	"fmt"
	"github.com/bwmarrin/discordgo"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord/command"
	"github.com/ctfloyd/hazelmere-bot/src/internal/format"
	"github.com/ctfloyd/hazelmere-bot/src/internal/theme"
	"hash/fnv"
	"strings"
)

const celebrationColour = 5763719

func CreateMessage(group api.Group, achievement api.GroupGoalAchievement) command.DiscordMessage {
	return command.DiscordMessage{
		Embeds: []*discordgo.MessageEmbed{
			{
				URL:         "https://api.hazelmere.xyz",
				Type:        discordgo.EmbedTypeRich,
				Title:       fmt.Sprintf("🏆 %s cleared a goal!", group.Name),
				Description: buildDescription(group, achievement),
				Color:       celebrationColour,
			},
		},
	}
}

func buildDescription(group api.Group, achievement api.GroupGoalAchievement) string {
	flavour := theme.For(group.Theme)

	seed := seedFor(achievement.Goal.Id)

	var builder strings.Builder

	builder.WriteString(fmt.Sprintf(theme.Pick(flavour.Cheers, seed), achievement.Goal.Describe()))
	builder.WriteString("\n\n")
	builder.WriteString(buildClimbLine(achievement))
	builder.WriteString(buildChaseLine(achievement))

	if breakdown := buildBreakdown(achievement); breakdown != "" {
		builder.WriteString("\n**Who got us there**\n")
		builder.WriteString(breakdown)
	}

	if commentary := buildCommentary(flavour, seed, achievement); commentary != "" {
		builder.WriteString("\n")
		builder.WriteString(commentary)
	}

	builder.WriteString("\n")
	builder.WriteString(buildNextGoalLine(achievement))

	return builder.String()
}

func buildClimbLine(achievement api.GroupGoalAchievement) string {
	goal := achievement.Goal

	if goal.AchievedRank <= 0 {
		return "Goal met.\n"
	}

	line := fmt.Sprintf("Now sitting **%s** on the group ironman hiscores", format.Ordinal(goal.AchievedRank))

	if achievement.PositionsGained > 0 {
		line += fmt.Sprintf(", up **%s** %s from %s when the goal was set",
			format.Int(achievement.PositionsGained),
			format.Pluralise(achievement.PositionsGained, "place", "places"),
			format.Ordinal(goal.StartRank))
	}

	return line + ".\n"
}

func buildChaseLine(achievement api.GroupGoalAchievement) string {
	started := achievement.ChaseStartedAt
	if started.IsZero() {
		started = achievement.Goal.StartedAt
	}

	if started.IsZero() || achievement.Goal.AchievedAt.IsZero() {
		return ""
	}

	elapsed := achievement.Goal.AchievedAt.Sub(started)
	if elapsed < 0 {
		return ""
	}

	if achievement.FollowsGoalAchievedAt.IsZero() {
		return fmt.Sprintf("Chased since %s — took **%s**.\n",
			started.Format("Jan 2 2006"), format.Duration(elapsed))
	}

	return fmt.Sprintf("**%s** since the last goal fell on %s.\n",
		format.Duration(elapsed), started.Format("Jan 2 2006"))
}

func buildBreakdown(achievement api.GroupGoalAchievement) string {
	var builder strings.Builder

	for i, member := range achievement.Contributions {
		medal := positionMarker(i)

		if member.LevelsGained == 0 && member.ExperienceGained == 0 {
			builder.WriteString(fmt.Sprintf("%s **%s** — nothing. Not one level.\n", medal, member.RunescapeName))
			continue
		}

		builder.WriteString(fmt.Sprintf("%s **%s** — %s %s, %s xp\n",
			medal,
			member.RunescapeName,
			format.Int(member.LevelsGained),
			format.Pluralise(member.LevelsGained, "level", "levels"),
			format.Int64(member.ExperienceGained)))
	}

	return builder.String()
}

func positionMarker(index int) string {
	switch index {
	case 0:
		return "🥇"
	case 1:
		return "🥈"
	case 2:
		return "🥉"
	default:
		return "▪️"
	}
}

func buildCommentary(flavour theme.Theme, seed uint32, achievement api.GroupGoalAchievement) string {
	contributions := achievement.Contributions
	if len(contributions) < 2 {
		return ""
	}

	top := contributions[0]
	bottom := contributions[len(contributions)-1]

	if top.LevelsGained == 0 && top.ExperienceGained == 0 {
		return ""
	}

	var builder strings.Builder
	builder.WriteString(fmt.Sprintf(theme.Pick(flavour.Praise, seed), top.RunescapeName))
	builder.WriteString("\n")

	if bottom.LevelsGained == 0 && bottom.ExperienceGained == 0 {
		builder.WriteString(fmt.Sprintf(theme.Pick(flavour.IdleRoasts, seed), bottom.RunescapeName))
	} else {
		builder.WriteString(fmt.Sprintf(theme.Pick(flavour.Roasts, seed), bottom.RunescapeName))
	}
	builder.WriteString("\n")

	return builder.String()
}

func buildNextGoalLine(achievement api.GroupGoalAchievement) string {
	if achievement.NextGoal == nil {
		return "*No goal queued up. Somebody set the next one.*\n"
	}

	return fmt.Sprintf("➡️ **Next up:** %s\n", achievement.NextGoal.Describe())
}

func seedFor(goalId string) uint32 {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(goalId))
	return hash.Sum32()
}
