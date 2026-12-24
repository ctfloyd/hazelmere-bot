package group_command

import (
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"strings"
	"testing"
)

func TestBuildGoalRequestFromPosition(t *testing.T) {
	request, err := buildGoalRequest(500, true, "")
	if err != nil {
		t.Fatalf("expected a position goal to build, got %v", err)
	}
	if request.Type != api.GroupGoalTypePosition || request.TargetRank != 500 {
		t.Fatalf("unexpected request: %+v", request)
	}
	if request.TargetGroupName != "" {
		t.Fatal("expected a position goal to carry no rival name")
	}
}

func TestBuildGoalRequestFromRival(t *testing.T) {
	request, err := buildGoalRequest(0, false, "broh")
	if err != nil {
		t.Fatalf("expected a rival goal to build, got %v", err)
	}
	if request.Type != api.GroupGoalTypeGroup || request.TargetGroupName != "broh" {
		t.Fatalf("unexpected request: %+v", request)
	}
	if request.TargetRank != 0 {
		t.Fatal("expected a rival goal to carry no fixed rank")
	}
}

func TestBuildGoalRequestRejectsBoth(t *testing.T) {
	if _, err := buildGoalRequest(500, true, "broh"); err == nil {
		t.Fatal("expected naming both a position and a rival to be rejected")
	}
}

func TestBuildGoalRequestRejectsNeither(t *testing.T) {
	if _, err := buildGoalRequest(0, false, ""); err == nil {
		t.Fatal("expected a goal with no target to be rejected")
	}
}

func TestBuildGoalRequestRejectsOverlongRivalName(t *testing.T) {
	if _, err := buildGoalRequest(0, false, strings.Repeat("a", api.MaxGroupNameLength+1)); err == nil {
		t.Fatal("expected a name longer than the in-game limit to be rejected before hitting the API")
	}
}

func TestBuildQueueMarksTheCurrentGoalOnce(t *testing.T) {
	goals := []api.GroupGoal{
		{Type: api.GroupGoalTypePosition, TargetRank: 900, Status: api.GroupGoalStatusAchieved, AchievedRank: 880},
		{Type: api.GroupGoalTypePosition, TargetRank: 500, Status: api.GroupGoalStatusActive},
		{Type: api.GroupGoalTypeGroup, TargetGroupName: "broh", Status: api.GroupGoalStatusPending},
	}

	rendered := buildQueue(goals)

	if strings.Count(rendered, "current") != 1 {
		t.Fatalf("expected exactly one goal marked current, got:\n%s", rendered)
	}
	if !strings.Contains(rendered, "880th") {
		t.Fatalf("expected the achieved goal to show where it landed, got:\n%s", rendered)
	}
	if !strings.Contains(rendered, "overtake broh") {
		t.Fatalf("expected the queued rival goal to be listed, got:\n%s", rendered)
	}
}

func TestBuildQueueHandlesNoGoals(t *testing.T) {
	if got := buildQueue(nil); got != "No goals set." {
		t.Fatalf("unexpected empty-queue text: %q", got)
	}
}

func TestResolveGoalByPositionFindsTheGoalAtThatPosition(t *testing.T) {
	goals := []api.GroupGoal{
		{Id: "first", Type: api.GroupGoalTypePosition, TargetRank: 900},
		{Id: "second", Type: api.GroupGoalTypePosition, TargetRank: 500},
		{Id: "third", Type: api.GroupGoalTypeGroup, TargetGroupName: "broh"},
	}

	goal, err := resolveGoalByPosition(goals, "2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if goal.Id != "second" {
		t.Fatalf("expected position 2 to resolve to the second goal, got %q", goal.Id)
	}
}

func TestResolveGoalByPositionRejectsOutOfRange(t *testing.T) {
	goals := []api.GroupGoal{{Id: "only"}}

	tests := []string{"0", "-1", "2"}
	for _, raw := range tests {
		if _, err := resolveGoalByPosition(goals, raw); err == nil {
			t.Fatalf("expected position %q to be rejected as out of range", raw)
		}
	}
}

func TestResolveGoalByPositionRejectsNonNumeric(t *testing.T) {
	goals := []api.GroupGoal{{Id: "only"}}

	if _, err := resolveGoalByPosition(goals, "current"); err == nil {
		t.Fatal("expected a non-numeric position to be rejected")
	}
}

func TestBuildRetargetRequestFromPosition(t *testing.T) {
	request, err := buildRetargetRequest(500, true, "")
	if err != nil {
		t.Fatalf("expected a position retarget to build, got %v", err)
	}
	if request.TargetRank != 500 || request.TargetGroupName != "" {
		t.Fatalf("unexpected request: %+v", request)
	}
}

func TestBuildRetargetRequestFromOvertake(t *testing.T) {
	request, err := buildRetargetRequest(0, false, "broh")
	if err != nil {
		t.Fatalf("expected an overtake retarget to build, got %v", err)
	}
	if request.TargetGroupName != "broh" || request.TargetRank != 0 {
		t.Fatalf("unexpected request: %+v", request)
	}
}

func TestBuildRetargetRequestRejectsBoth(t *testing.T) {
	if _, err := buildRetargetRequest(500, true, "broh"); err == nil {
		t.Fatal("expected naming both a position and an overtake target to be rejected")
	}
}

func TestBuildRetargetRequestRejectsNeither(t *testing.T) {
	if _, err := buildRetargetRequest(0, false, ""); err == nil {
		t.Fatal("expected a retarget with no new target to be rejected")
	}
}

func TestResolveRankWindowRejectsBothDaysAndHours(t *testing.T) {
	if _, err := resolveRankWindow(1, true, 6, true); err == nil {
		t.Fatal("expected supplying both days and hours to be rejected")
	}
}

func TestResolveRankWindowDefaultsToOneDay(t *testing.T) {
	hours, err := resolveRankWindow(0, false, 0, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hours != defaultRankWindowHours {
		t.Fatalf("expected the default window of %d hours, got %d", defaultRankWindowHours, hours)
	}
}

func TestResolveRankWindowUsesDays(t *testing.T) {
	hours, err := resolveRankWindow(3, true, 0, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hours != 72 {
		t.Fatalf("expected 3 days to resolve to 72 hours, got %d", hours)
	}
}

func TestResolveRankWindowUsesHours(t *testing.T) {
	hours, err := resolveRankWindow(0, false, 6, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hours != 6 {
		t.Fatalf("expected 6 hours to resolve to 6, got %d", hours)
	}
}

func TestRankMessageStatesUnranked(t *testing.T) {
	progress := api.GroupProgress{
		Group: api.Group{Name: "pid"},
		Rank:  api.UnrankedGroupRank,
	}

	body := CreateRankMessage(progress, defaultRankWindowHours).Embeds[0].Description

	if strings.Contains(body, "-1") {
		t.Fatalf("expected unranked to not render as a position, got:\n%s", body)
	}
	if !strings.Contains(body, "Not currently placed") {
		t.Fatalf("expected unranked to be stated, got:\n%s", body)
	}
}

func TestRankMessageReportsMovement(t *testing.T) {
	progress := api.GroupProgress{
		Group:           api.Group{Name: "pid"},
		Rank:            392,
		PreviousRank:    427,
		HasBaseline:     true,
		PositionsGained: 35,
		TotalLevel:      11880,
	}

	body := CreateRankMessage(progress, defaultRankWindowHours).Embeds[0].Description

	if !strings.Contains(body, "Rank 392") {
		t.Fatalf("expected the rank, got:\n%s", body)
	}
	if !strings.Contains(body, "Up **35** places in the last day") {
		t.Fatalf("expected the movement, got:\n%s", body)
	}
}

func TestRankMessageStatesACustomWindowHonestly(t *testing.T) {
	progress := api.GroupProgress{
		Group:           api.Group{Name: "pid"},
		Rank:            392,
		PreviousRank:    427,
		HasBaseline:     true,
		PositionsGained: 35,
		TotalLevel:      11880,
	}

	body := CreateRankMessage(progress, 6).Embeds[0].Description

	if !strings.Contains(body, "Up **35** places in the last 6 hours") {
		t.Fatalf("expected the window to be named honestly, got:\n%s", body)
	}
	if strings.Contains(body, "in the last day") {
		t.Fatalf("expected a 6 hour window to not claim it was a day, got:\n%s", body)
	}
}

func TestRankMessageStatesAMultiDayWindowHonestly(t *testing.T) {
	progress := api.GroupProgress{
		Group:           api.Group{Name: "pid"},
		Rank:            392,
		PreviousRank:    427,
		HasBaseline:     true,
		PositionsGained: 35,
		TotalLevel:      11880,
	}

	body := CreateRankMessage(progress, 72).Embeds[0].Description

	if !strings.Contains(body, "Up **35** places in the last 3 days") {
		t.Fatalf("expected the window to be named honestly, got:\n%s", body)
	}
}
