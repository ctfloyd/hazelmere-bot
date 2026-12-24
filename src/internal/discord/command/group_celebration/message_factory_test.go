package group_celebration

import (
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-bot/src/internal/theme"
	"strings"
	"testing"
)

func achievement() api.GroupGoalAchievement {
	return api.GroupGoalAchievement{
		Goal: api.GroupGoal{
			Id:           "goal-abc-123",
			Type:         api.GroupGoalTypePosition,
			TargetRank:   400,
			StartRank:    455,
			AchievedRank: 392,
		},
		PositionsGained: 63,
		Contributions: []api.GroupMemberProgress{
			{RunescapeName: "Theodorou", LevelsGained: 41, ExperienceGained: 52000000},
			{RunescapeName: "Jester", LevelsGained: 18, ExperienceGained: 9000000},
			{RunescapeName: "Maximoff", LevelsGained: 1, ExperienceGained: 40000},
		},
	}
}

func render(group api.Group, ach api.GroupGoalAchievement) string {
	message := CreateMessage(group, ach)
	if len(message.Embeds) != 1 {
		panic("expected exactly one embed")
	}

	return message.Embeds[0].Description
}

func TestCelebrationReportsTheClimb(t *testing.T) {
	body := render(api.Group{Name: "pid"}, achievement())

	if !strings.Contains(body, "392nd") {
		t.Fatalf("expected the achieved position, got:\n%s", body)
	}
	if !strings.Contains(body, "up **63** places") {
		t.Fatalf("expected the positions gained over the goal, got:\n%s", body)
	}
	if !strings.Contains(body, "455th") {
		t.Fatalf("expected the position the goal started from, got:\n%s", body)
	}
}

func TestCelebrationRanksContributions(t *testing.T) {
	body := render(api.Group{Name: "pid"}, achievement())

	if !strings.Contains(body, "🥇 **Theodorou**") {
		t.Fatalf("expected the top contributor to take first place, got:\n%s", body)
	}
	if !strings.Contains(body, "🥈 **Jester**") {
		t.Fatalf("expected the second contributor to be marked, got:\n%s", body)
	}
}

func TestCelebrationRoastsTheSmallestContributor(t *testing.T) {
	body := render(api.Group{Name: "pid"}, achievement())

	praiseAt := strings.Index(body, "Theodorou")
	roastAt := strings.LastIndex(body, "Maximoff")

	if praiseAt == -1 || roastAt == -1 {
		t.Fatalf("expected both the top and bottom contributor to be named, got:\n%s", body)
	}

	commentary := body[strings.Index(body, "Who got us there"):]
	if !strings.Contains(commentary, "Maximoff") {
		t.Fatalf("expected the smallest contributor to be teased, got:\n%s", body)
	}
}

func TestCelebrationUsesADistinctLineForZeroContribution(t *testing.T) {
	ach := achievement()
	ach.Contributions = append(ach.Contributions, api.GroupMemberProgress{RunescapeName: "Deli Cashier"})

	body := render(api.Group{Name: "pid"}, ach)

	if !strings.Contains(body, "nothing. Not one level.") {
		t.Fatalf("expected a zero contribution to be called out in the breakdown, got:\n%s", body)
	}
	if !strings.Contains(body, "Deli Cashier") {
		t.Fatalf("expected the idle member to be named, got:\n%s", body)
	}
}

func TestCelebrationSkipsCommentaryForASingleContributor(t *testing.T) {
	ach := achievement()
	ach.Contributions = ach.Contributions[:1]

	body := render(api.Group{Name: "pid"}, ach)

	if strings.Contains(body, "Give them a minute") || strings.Contains(body, "participation trophy") {
		t.Fatalf("expected no praise/roast commentary for a single contributor, got:\n%s", body)
	}
}

func TestCelebrationListsTheNextGoal(t *testing.T) {
	ach := achievement()
	ach.NextGoal = &api.GroupGoal{Type: api.GroupGoalTypeGroup, TargetGroupName: "broh"}

	body := render(api.Group{Name: "pid"}, ach)

	if !strings.Contains(body, "Next up:") || !strings.Contains(body, "overtake broh") {
		t.Fatalf("expected the next goal to be listed, got:\n%s", body)
	}
}

func TestCelebrationPromptsWhenNoNextGoal(t *testing.T) {
	body := render(api.Group{Name: "pid"}, achievement())

	if !strings.Contains(body, "No goal queued up") {
		t.Fatalf("expected a nudge when nothing is queued, got:\n%s", body)
	}
}

func TestCelebrationFlavourFollowsTheGroupTheme(t *testing.T) {
	nautical := render(api.Group{Name: "pid", Theme: "nautical crew"}, achievement())
	space := render(api.Group{Name: "pid", Theme: "space cadets"}, achievement())
	generic := render(api.Group{Name: "pid"}, achievement())

	if nautical == space || nautical == generic {
		t.Fatal("expected different themes to produce different copy")
	}
	if !strings.Contains(nautical, "sail") && !strings.Contains(nautical, "crew") && !strings.Contains(nautical, "⚓") && !strings.Contains(nautical, "🌊") {
		t.Fatalf("expected nautical flavour, got:\n%s", nautical)
	}
}

func TestCelebrationIsDeterministicPerGoal(t *testing.T) {
	group := api.Group{Name: "pid", Theme: "nautical"}

	if render(group, achievement()) != render(group, achievement()) {
		t.Fatal("expected the same goal to render identically")
	}
}

func TestCelebrationVariesBetweenGoals(t *testing.T) {
	group := api.Group{Name: "pid", Theme: "nautical"}

	seen := make(map[string]bool)
	for _, id := range []string{"goal-1", "goal-2", "goal-3", "goal-4", "goal-5", "goal-6"} {
		ach := achievement()
		ach.Goal.Id = id
		seen[render(group, ach)] = true
	}

	if len(seen) < 2 {
		t.Fatal("expected different goals to pick different lines")
	}
}

func TestCelebrationHandlesUnrankedAchievement(t *testing.T) {
	ach := achievement()
	ach.Goal.AchievedRank = api.UnrankedGroupRank

	body := render(api.Group{Name: "pid"}, ach)

	if strings.Contains(body, "-1") {
		t.Fatalf("expected an unranked achievement to not print a position, got:\n%s", body)
	}
}

func TestThemeForFallsBackToGeneric(t *testing.T) {
	if theme.For("").Name != "generic" {
		t.Fatal("expected an empty theme to fall back to generic")
	}
	if theme.For("something entirely unrecognised").Name != "generic" {
		t.Fatal("expected an unmatched theme to fall back to generic")
	}
	if theme.For("WE ARE PIRATES").Name != "nautical" {
		t.Fatal("expected theme matching to ignore casing")
	}
}
