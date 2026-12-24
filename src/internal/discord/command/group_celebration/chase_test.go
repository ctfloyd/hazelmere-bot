package group_celebration

import (
	"strings"
	"testing"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-bot/src/internal/theme"
)

func TestCelebrationReportsHowLongTheChaseTook(t *testing.T) {
	start := time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC)

	ach := achievement()
	ach.Goal.StartedAt = start
	ach.Goal.AchievedAt = start.AddDate(0, 0, 12)
	ach.ChaseStartedAt = start
	ach.FollowsGoalAchievedAt = time.Time{}

	body := render(api.Group{Name: "pid"}, ach)

	// With no prior goal, buildChaseLine takes the first-goal branch and
	// uses the "Chased since" wording rather than "since the last goal fell".
	if !strings.Contains(body, "Chased since Nov 1 2026") {
		t.Fatalf("expected the first-goal chase wording, got:\n%s", body)
	}
	if !strings.Contains(body, "12 days") {
		t.Fatalf("expected the elapsed time, got:\n%s", body)
	}
}

func TestCelebrationMeasuresFromThePreviousAchievement(t *testing.T) {
	activated := time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC)
	previous := activated.AddDate(0, 0, 20)

	ach := achievement()
	ach.Goal.StartedAt = activated
	ach.Goal.AchievedAt = previous.AddDate(0, 0, 3)
	ach.FollowsGoalAchievedAt = previous
	ach.ChaseStartedAt = previous

	body := render(api.Group{Name: "pid"}, ach)

	// The chase began when the previous goal fell, not when this goal was
	// first queued, so it took 3 days rather than 23.
	if !strings.Contains(body, "**3 days** since the last goal fell") {
		t.Fatalf("expected the duration measured from the previous achievement, got:\n%s", body)
	}
	if strings.Contains(body, "23 days") {
		t.Fatalf("expected activation time to not drive the duration, got:\n%s", body)
	}
}

func TestCelebrationOmitsTheChaseLineWithoutTimestamps(t *testing.T) {
	ach := achievement()
	ach.Goal.StartedAt = time.Time{}
	ach.Goal.AchievedAt = time.Time{}
	ach.ChaseStartedAt = time.Time{}

	if body := render(api.Group{Name: "pid"}, ach); strings.Contains(body, "Chased since") {
		t.Fatalf("expected no chase line without timestamps, got:\n%s", body)
	}
}

func TestCelebrationNeverMentionsPrestige(t *testing.T) {
	body := render(api.Group{Name: "pid"}, achievement())

	if strings.Contains(strings.ToLower(body), "prestige") {
		t.Fatalf("expected prestige to be left out, got:\n%s", body)
	}
}

func TestPimpThemeMatchesTheGroupName(t *testing.T) {
	// PIMPSHRIMP's theme is "pimps"; it must not fall back to generic.
	if theme.For("pimps").Name != "pimp" {
		t.Fatalf("expected the pimp pack, got %q", theme.For("pimps").Name)
	}
	if theme.For("shrimp").Name != "pimp" {
		t.Fatalf("expected shrimp to reach the pimp pack, got %q", theme.For("shrimp").Name)
	}
}

func TestCelebrationSkipsPraiseWhenNobodyGainedAnything(t *testing.T) {
	ach := achievement()
	ach.Contributions = []api.GroupMemberProgress{
		{RunescapeName: "Theodorou"},
		{RunescapeName: "Jester"},
	}

	body := render(api.Group{Name: "pid"}, ach)

	if strings.Contains(body, "carried this one") || strings.Contains(body, "heavy lifting") {
		t.Fatalf("expected no praise when the top contributor gained nothing, got:\n%s", body)
	}
}
