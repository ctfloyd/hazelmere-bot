package group_update

import (
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"strings"
	"testing"
)

func baseProgress() api.GroupProgress {
	return api.GroupProgress{
		Group:            api.Group{Name: "pid", Size: 5},
		Rank:             420,
		TotalLevel:       11880,
		TotalXp:          3354099651,
		HasBaseline:      true,
		PreviousRank:     455,
		PositionsGained:  35,
		LevelsGained:     11,
		ExperienceGained: 1250000,
		Members: []api.GroupMemberProgress{
			{RunescapeName: "Theodorou", LevelsGained: 7, ExperienceGained: 900000},
			{RunescapeName: "Jester", LevelsGained: 4, ExperienceGained: 350000},
		},
	}
}

func render(progress api.GroupProgress) string {
	message := CreateMessage(progress)
	if len(message.Embeds) != 1 {
		panic("expected exactly one embed")
	}

	return message.Embeds[0].Description
}

func TestMessageReportsPositionAndMovement(t *testing.T) {
	body := render(baseProgress())

	if !strings.Contains(body, "Rank 420") {
		t.Fatalf("expected the current rank, got:\n%s", body)
	}
	if !strings.Contains(body, "Up **35** places") {
		t.Fatalf("expected the positions gained, got:\n%s", body)
	}
	if !strings.Contains(body, "was 455") {
		t.Fatalf("expected the previous rank, got:\n%s", body)
	}
}

func TestMessageReportsSlippingDownTheBoard(t *testing.T) {
	progress := baseProgress()
	progress.Rank = 500
	progress.PreviousRank = 455
	progress.PositionsGained = -45

	body := render(progress)

	if !strings.Contains(body, "Down **45** places") {
		t.Fatalf("expected a drop to be reported as a drop, got:\n%s", body)
	}
	if strings.Contains(body, "-45") {
		t.Fatalf("expected no raw negative number, got:\n%s", body)
	}
}

func TestMessageReportsHoldingPosition(t *testing.T) {
	progress := baseProgress()
	progress.PreviousRank = progress.Rank
	progress.PositionsGained = 0

	if body := render(progress); !strings.Contains(body, "Holding position") {
		t.Fatalf("expected no movement to be stated, got:\n%s", body)
	}
}

func TestMessageStatesUnranked(t *testing.T) {
	progress := baseProgress()
	progress.Rank = api.UnrankedGroupRank

	body := render(progress)

	if strings.Contains(body, "Rank -1") || strings.Contains(body, "Rank 0") {
		t.Fatalf("expected unranked to not render as a position, got:\n%s", body)
	}
	if !strings.Contains(body, "Not currently placed") {
		t.Fatalf("expected unranked to be stated plainly, got:\n%s", body)
	}
}

func TestMessageListsContributorsInOrder(t *testing.T) {
	body := render(baseProgress())

	top := strings.Index(body, "Theodorou")
	second := strings.Index(body, "Jester")

	if top == -1 || second == -1 {
		t.Fatalf("expected both contributors, got:\n%s", body)
	}
	if top > second {
		t.Fatalf("expected the biggest contributor first, got:\n%s", body)
	}
}

func TestMessageGroupsIdleMembersIntoOneLine(t *testing.T) {
	progress := baseProgress()
	progress.Members = append(progress.Members,
		api.GroupMemberProgress{RunescapeName: "Khexar"},
		api.GroupMemberProgress{RunescapeName: "Maximoff"},
	)

	body := render(progress)

	if !strings.Contains(body, "Nothing from Khexar and Maximoff") {
		t.Fatalf("expected idle members to be collapsed into one line, got:\n%s", body)
	}
	if strings.Contains(body, "**Khexar** — 0 levels") {
		t.Fatalf("expected no per-member zero rows, got:\n%s", body)
	}
}

func TestMessageHandlesFirstDayWithNoBaseline(t *testing.T) {
	progress := baseProgress()
	progress.HasBaseline = false
	progress.PositionsGained = 0
	progress.LevelsGained = 0
	progress.ExperienceGained = 0

	body := render(progress)

	if !strings.Contains(body, "First time on the board") {
		t.Fatalf("expected the first digest to say there is nothing to compare against, got:\n%s", body)
	}
	if strings.Contains(body, "Who moved us") {
		t.Fatalf("expected no contribution breakdown without a baseline, got:\n%s", body)
	}
}

func TestMessageReportsDistanceToPositionGoal(t *testing.T) {
	progress := baseProgress()
	progress.ActiveGoal = &api.GroupGoal{Type: api.GroupGoalTypePosition, TargetRank: 400}
	progress.PositionsToGoal = 20

	body := render(progress)

	if !strings.Contains(body, "top 400") {
		t.Fatalf("expected the goal target, got:\n%s", body)
	}
	if !strings.Contains(body, "**20** places to go") {
		t.Fatalf("expected the distance to the goal, got:\n%s", body)
	}
}

func TestMessageReportsRivalGoalAwaitingPosition(t *testing.T) {
	progress := baseProgress()

	progress.ActiveGoal = &api.GroupGoal{Type: api.GroupGoalTypeGroup, TargetGroupName: "broh"}
	progress.PositionsToGoal = 0

	body := render(progress)

	if !strings.Contains(body, "overtake broh") {
		t.Fatalf("expected the rival to be named, got:\n%s", body)
	}
	if !strings.Contains(body, "waiting on their position") {
		t.Fatalf("expected an unlocated rival to be stated, not shown as within reach, got:\n%s", body)
	}
	if strings.Contains(body, "within reach") {
		t.Fatalf("expected an unlocated rival to not read as within reach, got:\n%s", body)
	}
}

func TestMessageReportsGoalWithinReach(t *testing.T) {
	progress := baseProgress()
	progress.ActiveGoal = &api.GroupGoal{Type: api.GroupGoalTypePosition, TargetRank: 420}
	progress.PositionsToGoal = 0

	if body := render(progress); !strings.Contains(body, "within reach") {
		t.Fatalf("expected a met-but-unevaluated goal to read as within reach, got:\n%s", body)
	}
}

func TestMessagePromptsWhenNoGoalSet(t *testing.T) {
	progress := baseProgress()
	progress.ActiveGoal = nil

	if body := render(progress); !strings.Contains(body, "No goal set") {
		t.Fatalf("expected a nudge to set a goal, got:\n%s", body)
	}
}

func TestMessageFormatsLargeNumbers(t *testing.T) {
	body := render(baseProgress())

	if !strings.Contains(body, "3,354,099,651") {
		t.Fatalf("expected total xp with thousands separators, got:\n%s", body)
	}
	if !strings.Contains(body, "11,880") {
		t.Fatalf("expected total level with thousands separators, got:\n%s", body)
	}
}

func TestMessageTitleNamesTheGroup(t *testing.T) {
	message := CreateMessage(baseProgress())

	if !strings.Contains(message.Embeds[0].Title, "pid") {
		t.Fatalf("expected the group name in the title, got %q", message.Embeds[0].Title)
	}
}

func TestMessageSeparatesTotalsFromGains(t *testing.T) {
	body := render(baseProgress())

	// A blank line must sit between the running totals and what was gained.
	if !strings.Contains(body, "total xp\n\n⬆️") {
		t.Fatalf("expected a blank line between total xp and the gains, got:\n%s", body)
	}
}

func TestMessagePrefixesGainsWithAnUpArrow(t *testing.T) {
	body := render(baseProgress())

	if !strings.Contains(body, "⬆️ Gained **11** levels") {
		t.Fatalf("expected the level gain to carry an up arrow, got:\n%s", body)
	}
	if !strings.Contains(body, "⬆️ Gained **1,250,000** xp") {
		t.Fatalf("expected the xp gain to carry an up arrow, got:\n%s", body)
	}
}

func TestMessageNamesTheGroupHoldingTheTarget(t *testing.T) {
	progress := baseProgress()
	progress.ActiveGoal = &api.GroupGoal{
		Type: api.GroupGoalTypePosition, TargetRank: 350,
		TargetHolderName: "innit4glory", TargetHolderTotalLevel: 5464,
	}
	progress.PositionsToGoal = 24
	progress.LevelsToGoal = 54

	body := render(progress)

	if !strings.Contains(body, "innit4glory") {
		t.Fatalf("expected the holder to be named, got:\n%s", body)
	}
	if !strings.Contains(body, "5,464 total level") {
		t.Fatalf("expected the holder's total level, got:\n%s", body)
	}
	if !strings.Contains(body, "**54** total levels to catch them") {
		t.Fatalf("expected the level gap, got:\n%s", body)
	}
}

func TestMessageOmitsHolderWhenNotYetObserved(t *testing.T) {
	progress := baseProgress()
	progress.ActiveGoal = &api.GroupGoal{Type: api.GroupGoalTypePosition, TargetRank: 350}
	progress.PositionsToGoal = 24

	body := render(progress)

	if strings.Contains(body, "Currently held by") {
		t.Fatalf("expected no holder line before the worker has observed one, got:\n%s", body)
	}
}

func TestMessageOmitsLevelGapWhenAlreadyAheadOnLevels(t *testing.T) {
	progress := baseProgress()
	progress.ActiveGoal = &api.GroupGoal{
		Type: api.GroupGoalTypePosition, TargetRank: 350,
		TargetHolderName: "innit4glory", TargetHolderTotalLevel: 5400,
	}
	progress.PositionsToGoal = 24
	progress.LevelsToGoal = 0

	body := render(progress)

	if !strings.Contains(body, "innit4glory") {
		t.Fatalf("expected the holder to still be named, got:\n%s", body)
	}
	if strings.Contains(body, "to catch them") {
		t.Fatalf("expected no level gap when ahead on levels, got:\n%s", body)
	}
}
