package main

import (
	"flag"
	"fmt"
	"github.com/bwmarrin/discordgo"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord/command"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord/command/group_celebration"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord/command/group_update"
	"os"
	"strings"
	"time"
)

func main() {
	channelId := flag.String("channel", "", "Discord channel to post the previews to. Prints to stdout when empty.")
	themeFlag := flag.String("theme", "nautical crew", "Group theme, which flavours the celebration copy.")
	flag.Parse()

	group := api.Group{
		Id:             "11111111-1111-1111-1111-111111111111",
		Name:           "pid",
		Size:           5,
		GameMode:       api.GroupGameModeGroupIronman,
		Theme:          *themeFlag,
		TrackingStatus: api.TrackingStatusEnabled,
	}

	messages := []struct {
		label   string
		message command.DiscordMessage
	}{
		{"daily digest", group_update.CreateMessage(sampleProgress(group))},
		{"goal celebration", group_celebration.CreateMessage(group, sampleAchievement())},
		{"digest, first day (no baseline)", group_update.CreateMessage(sampleFirstDay(group))},
		{"digest, unranked group", group_update.CreateMessage(sampleUnranked(group))},
	}

	if *channelId == "" {
		for _, entry := range messages {
			printMessage(entry.label, entry.message)
		}
		return
	}

	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		fmt.Fprintln(os.Stderr, "DISCORD_TOKEN must be set to post previews to a channel")
		os.Exit(1)
	}

	session, err := discordgo.New(token)
	if err != nil {
		fmt.Fprintf(os.Stderr, "could not create a Discord session: %v\n", err)
		os.Exit(1)
	}

	for _, entry := range messages {
		for _, embed := range entry.message.Embeds {
			if _, err := session.ChannelMessageSendEmbed(*channelId, embed); err != nil {
				fmt.Fprintf(os.Stderr, "could not post %q: %v\n", entry.label, err)
				os.Exit(1)
			}
		}
		fmt.Printf("posted %s\n", entry.label)
	}
}

func printMessage(label string, message command.DiscordMessage) {
	fmt.Printf("=== %s ===\n", label)
	for _, embed := range message.Embeds {
		fmt.Println(embed.Title)
		fmt.Println(strings.Repeat("-", len(embed.Title)))
		fmt.Println(embed.Description)
	}
	fmt.Println()
}

func sampleProgress(group api.Group) api.GroupProgress {
	return api.GroupProgress{
		Group:            group,
		Rank:             392,
		TotalLevel:       11880,
		TotalXp:          3354099651,
		Prestiged:        true,
		AsOf:             time.Now(),
		HasBaseline:      true,
		PreviousRank:     427,
		BaselineAsOf:     time.Now().Add(-24 * time.Hour),
		PositionsGained:  35,
		LevelsGained:     11,
		ExperienceGained: 1250000,
		Members: []api.GroupMemberProgress{
			{RunescapeName: "Theodorou", LevelsGained: 7, ExperienceGained: 900000, Level: 2376, Experience: 1117614922},
			{RunescapeName: "Jester", LevelsGained: 4, ExperienceGained: 350000, Level: 2376, Experience: 646170065},
			{RunescapeName: "Khexar", Level: 2376, Experience: 559597035},
			{RunescapeName: "Maximoff", Level: 2376, Experience: 497218572},
		},
		ActiveGoal:      &api.GroupGoal{Id: "goal-1", Type: api.GroupGoalTypePosition, TargetRank: 350, Status: api.GroupGoalStatusActive},
		PositionsToGoal: 42,
	}
}

func sampleFirstDay(group api.Group) api.GroupProgress {
	return api.GroupProgress{
		Group:      group,
		Rank:       904,
		TotalLevel: 9120,
		TotalXp:    2100000000,
		AsOf:       time.Now(),
		Members: []api.GroupMemberProgress{
			{RunescapeName: "Theodorou", Level: 1900, Experience: 500000000},
			{RunescapeName: "Jester", Level: 1850, Experience: 420000000},
		},
	}
}

func sampleUnranked(group api.Group) api.GroupProgress {
	return api.GroupProgress{
		Group:      group,
		Rank:       api.UnrankedGroupRank,
		TotalLevel: 33,
		AsOf:       time.Now(),
		Members: []api.GroupMemberProgress{
			{RunescapeName: "Theodorou", Level: 33},
		},
	}
}

func sampleAchievement() api.GroupGoalAchievement {
	return api.GroupGoalAchievement{
		Goal: api.GroupGoal{
			Id:           "goal-abc-123",
			Type:         api.GroupGoalTypePosition,
			TargetRank:   400,
			StartRank:    455,
			AchievedRank: 392,
			Status:       api.GroupGoalStatusAchieved,
			AchievedAt:   time.Now(),
		},
		PositionsGained: 63,
		Contributions: []api.GroupMemberProgress{
			{RunescapeName: "Theodorou", LevelsGained: 41, ExperienceGained: 52000000},
			{RunescapeName: "Jester", LevelsGained: 18, ExperienceGained: 9000000},
			{RunescapeName: "Khexar", LevelsGained: 6, ExperienceGained: 1200000},
			{RunescapeName: "Maximoff", LevelsGained: 1, ExperienceGained: 40000},
			{RunescapeName: "Deli Cashier"},
		},
		NextGoal: &api.GroupGoal{Id: "goal-2", Type: api.GroupGoalTypeGroup, TargetGroupName: "broh"},
	}
}
