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

func TestRankMessageStatesUnranked(t *testing.T) {
	progress := api.GroupProgress{
		Group: api.Group{Name: "pid"},
		Rank:  api.UnrankedGroupRank,
	}

	body := CreateRankMessage(progress).Embeds[0].Description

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

	body := CreateRankMessage(progress).Embeds[0].Description

	if !strings.Contains(body, "Rank 392") {
		t.Fatalf("expected the rank, got:\n%s", body)
	}
	if !strings.Contains(body, "Up **35** places") {
		t.Fatalf("expected the movement, got:\n%s", body)
	}
}
