package group_update

import (
	"fmt"
	"github.com/bwmarrin/discordgo"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-bot/src/internal/constant"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord/command"
	"github.com/ctfloyd/hazelmere-bot/src/internal/format"
	"github.com/ctfloyd/hazelmere-bot/src/internal/theme"
	"hash/fnv"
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
	builder.WriteString(buildPassedGroupsSection(progress))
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

const placeholderGroupNameMarker = "group name not set"

func isPlaceholderGroupName(name string) bool {
	return strings.EqualFold(strings.TrimSpace(name), placeholderGroupNameMarker)
}

func boldOrUnnamed(name string) string {
	if isPlaceholderGroupName(name) {
		return "*an unnamed group*"
	}

	return fmt.Sprintf("**%s**", name)
}

func buildPassedGroupsSection(progress api.GroupProgress) string {
	var parts []string

	if passedLine := buildPassedGroupsLine(progress); passedLine != "" {
		parts = append(parts, passedLine)
	}
	if rivalLine := buildRivalAheadLine(progress); rivalLine != "" {
		parts = append(parts, rivalLine)
	}

	if len(parts) == 0 {
		return ""
	}

	return "\n" + strings.Join(parts, "\n\n") + "\n\n"
}

func buildPassedGroupsLine(progress api.GroupProgress) string {
	if len(progress.PassedGroups) == 0 {
		if progress.PassedCount <= 0 {
			return ""
		}
		return fmt.Sprintf("🎩 **%s passed %s %s!**", progress.Group.Name,
			format.Int(progress.PassedCount),
			format.Pluralise(progress.PassedCount, "group", "groups"))
	}

	headline, rest := splitHeadline(progress)

	headlineTarget := headline.Name
	if isPlaceholderGroupName(headline.Name) {
		headlineTarget = "*an unnamed group*"
	}

	lines := []string{fmt.Sprintf("🎩 **%s passed %s!**", progress.Group.Name, headlineTarget)}

	if !isPlaceholderGroupName(headline.Name) {
		flavour := theme.For(progress.Group.Theme)
		seed := seedFor(progress.Group.Id, progress.Rank)
		lines = append(lines, fmt.Sprintf(theme.Pick(flavour.Passed, seed), headline.Name))
	}

	if alsoLine := buildAlsoStoleLine(rest, max(progress.PassedCount, len(progress.PassedGroups))); alsoLine != "" {
		lines = append(lines, alsoLine)
	}

	return strings.Join(lines, "\n")
}

func splitHeadline(progress api.GroupProgress) (api.PassedGroup, []api.PassedGroup) {
	passed := progress.PassedGroups

	if progress.HeadlinePassed != "" {
		for i, group := range passed {
			if group.Name == progress.HeadlinePassed {
				rest := make([]api.PassedGroup, 0, len(passed)-1)
				rest = append(rest, passed[:i]...)
				rest = append(rest, passed[i+1:]...)
				return group, rest
			}
		}
	}

	return passed[0], passed[1:]
}

func buildAlsoStoleLine(rest []api.PassedGroup, total int) string {
	if total <= 1 {
		return ""
	}

	summary := fmt.Sprintf("That's **%s** groups passed.", format.Int(total))
	if len(rest) == 0 {
		return summary
	}

	shown := rest
	if len(rest) > 2 {
		shown = rest[:2]
	}
	remainder := total - 1 - len(shown)

	names := make([]string, len(shown))
	for i, group := range shown {
		names[i] = fmt.Sprintf("%s (%s)", boldOrUnnamed(group.Name), format.Int(group.CurrentRank))
	}

	line := "Also stepped over " + format.List(names)
	if remainder > 0 {
		line += fmt.Sprintf(", and %s more", format.Int(remainder))
	}

	return line + ". " + summary
}

func buildRivalAheadLine(progress api.GroupProgress) string {
	rival := progress.RivalAhead
	if rival == nil {
		return ""
	}

	line := fmt.Sprintf("👀 Next up: %s at rank %s", boldOrUnnamed(rival.Name), format.Int(rival.Rank))

	if rival.TotalLevel > progress.TotalLevel {
		gap := rival.TotalLevel - progress.TotalLevel
		line += fmt.Sprintf(" — %s total %s ahead", format.Int(gap), format.Pluralise(gap, "level", "levels"))
	}

	return line + "."
}

func seedFor(groupId string, rank int) uint32 {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(fmt.Sprintf("%s-%d", groupId, rank)))
	return hash.Sum32()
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

	line := fmt.Sprintf("🎯 Goal: **%s** — %s to go.\n",
		goal.Describe(),
		buildGoalDistance(progress))

	return line + buildHolderLine(progress)
}

func buildGoalDistance(progress api.GroupProgress) string {
	places := fmt.Sprintf("**%s** %s",
		format.Int(progress.PositionsToGoal),
		format.Pluralise(progress.PositionsToGoal, "place", "places"))

	if progress.LevelsToGoal <= 0 {
		return places
	}

	return fmt.Sprintf("%s and **%s** total %s",
		places,
		format.Int(progress.LevelsToGoal),
		format.Pluralise(progress.LevelsToGoal, "level", "levels"))
}

func buildHolderLine(progress api.GroupProgress) string {
	goal := progress.ActiveGoal
	if goal.TargetHolderName == "" {
		return ""
	}

	if goal.TargetHolderTotalLevel <= 0 {
		return fmt.Sprintf("    Currently held by **%s**.\n", goal.TargetHolderName)
	}

	return fmt.Sprintf("    Currently held by **%s** on %s total level.\n",
		goal.TargetHolderName, format.Int(goal.TargetHolderTotalLevel))
}
