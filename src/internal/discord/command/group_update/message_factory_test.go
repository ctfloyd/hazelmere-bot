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
	if !strings.Contains(body, "**24** places and **54** total levels to go") {
		t.Fatalf("expected the level gap on the goal line, got:\n%s", body)
	}
}

func TestGoalLineOmitsTheLevelGapWhenUnknown(t *testing.T) {
	progress := baseProgress()
	progress.ActiveGoal = &api.GroupGoal{
		Type: api.GroupGoalTypePosition, TargetRank: 350,
		TargetHolderName: "innit4glory", TargetHolderTotalLevel: 5464,
	}
	progress.PositionsToGoal = 24
	progress.LevelsToGoal = 0

	body := render(progress)

	if !strings.Contains(body, "**24** places to go") {
		t.Fatalf("expected the places to go, got:\n%s", body)
	}
	if strings.Contains(body, "total levels to go") {
		t.Fatalf("expected no level gap when it is unknown, got:\n%s", body)
	}
}

func TestGoalLineUsesSingularForOneLevel(t *testing.T) {
	progress := baseProgress()
	progress.ActiveGoal = &api.GroupGoal{
		Type: api.GroupGoalTypePosition, TargetRank: 350,
		TargetHolderName: "innit4glory", TargetHolderTotalLevel: 5411,
	}
	progress.PositionsToGoal = 1
	progress.LevelsToGoal = 1

	body := render(progress)

	if !strings.Contains(body, "**1** place and **1** total level to go") {
		t.Fatalf("expected singular place and level, got:\n%s", body)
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

func TestMessageOmitsPassedGroupsSectionWhenNoneWerePassed(t *testing.T) {
	without := render(baseProgress())

	progress := baseProgress()
	progress.PassedGroups = nil
	progress.RivalAhead = nil
	with := render(progress)

	if without != with {
		t.Fatalf("expected the message to be unchanged without passed groups, got:\n%s\nvs:\n%s", without, with)
	}
	if strings.Contains(without, "🎩") || strings.Contains(without, "Also stepped over") {
		t.Fatalf("expected no passed-groups content by default, got:\n%s", without)
	}
}

func TestMessageHeadlinesASinglePassedGroup(t *testing.T) {
	progress := baseProgress()
	progress.Group = api.Group{Id: "group-1", Name: "PIMPSHRIMP", Size: 5, Theme: "pimps"}
	progress.Rank = 374
	progress.PassedGroups = []api.PassedGroup{
		{Name: "quadraxis", PreviousRank: 375, CurrentRank: 375},
	}

	body := render(progress)

	if !strings.Contains(body, "🎩 **PIMPSHRIMP passed quadraxis!**") {
		t.Fatalf("expected the headline to name the passed group, got:\n%s", body)
	}
	if strings.Contains(body, "Also stepped over") {
		t.Fatalf("expected no also-line for a single passed group, got:\n%s", body)
	}
}

func TestMessageListsUpToTwoMoreAfterTheHeadline(t *testing.T) {
	progress := baseProgress()
	progress.Group = api.Group{Id: "group-1", Name: "PIMPSHRIMP", Size: 5, Theme: "pimps"}
	progress.Rank = 374
	progress.PassedGroups = []api.PassedGroup{
		{Name: "quadraxis", CurrentRank: 375},
		{Name: "tumor timmys", CurrentRank: 376},
		{Name: "third group", CurrentRank: 377},
	}

	body := render(progress)

	if !strings.Contains(body, "🎩 **PIMPSHRIMP passed quadraxis!**") {
		t.Fatalf("expected quadraxis to headline (first in the sorted list), got:\n%s", body)
	}
	if !strings.Contains(body, "Also stepped over **tumor timmys** (376) and **third group** (377).") {
		t.Fatalf("expected both remaining groups named with their ranks, got:\n%s", body)
	}
}

func TestMessageCapsAtThreeNamedGroupsAndNotesTheRemainder(t *testing.T) {
	progress := baseProgress()
	progress.Group = api.Group{Id: "group-1", Name: "PIMPSHRIMP", Size: 5, Theme: "pimps"}
	progress.Rank = 374
	progress.PassedGroups = []api.PassedGroup{
		{Name: "quadraxis", CurrentRank: 375},
		{Name: "tumor timmys", CurrentRank: 376},
		{Name: "third group", CurrentRank: 377},
		{Name: "fourth group", CurrentRank: 378},
		{Name: "fifth group", CurrentRank: 379},
		{Name: "sixth group", CurrentRank: 380},
	}

	body := render(progress)

	if !strings.Contains(body, "Also stepped over **tumor timmys** (376) and **third group** (377), and 3 more.") {
		t.Fatalf("expected only 2 more named plus a remainder count, got:\n%s", body)
	}
}

func TestMessageHeadlinePriorityHonoursHeadlinePassed(t *testing.T) {
	progress := baseProgress()
	progress.Group = api.Group{Id: "group-1", Name: "PIMPSHRIMP", Size: 5, Theme: "pimps"}
	progress.Rank = 374
	progress.PassedGroups = []api.PassedGroup{
		{Name: "quadraxis", CurrentRank: 375},
		{Name: "tumor timmys", CurrentRank: 376},
	}
	progress.HeadlinePassed = "tumor timmys"

	body := render(progress)

	if !strings.Contains(body, "🎩 **PIMPSHRIMP passed tumor timmys!**") {
		t.Fatalf("expected HeadlinePassed to take priority over the first entry, got:\n%s", body)
	}
	if !strings.Contains(body, "Also stepped over **quadraxis** (375).") {
		t.Fatalf("expected the non-headline entry to appear in the also-line, got:\n%s", body)
	}
}

func TestMessageHeadlineFallsBackToFirstEntryWhenHeadlinePassedEmpty(t *testing.T) {
	progress := baseProgress()
	progress.Group = api.Group{Id: "group-1", Name: "PIMPSHRIMP", Size: 5, Theme: "pimps"}
	progress.Rank = 374
	progress.PassedGroups = []api.PassedGroup{
		{Name: "quadraxis", CurrentRank: 375},
		{Name: "tumor timmys", CurrentRank: 376},
	}
	progress.HeadlinePassed = ""

	body := render(progress)

	if !strings.Contains(body, "🎩 **PIMPSHRIMP passed quadraxis!**") {
		t.Fatalf("expected the first entry to headline without HeadlinePassed, got:\n%s", body)
	}
}

func TestMessageHeadlinePlaceholderGroupSkipsRoastButKeepsHeadline(t *testing.T) {
	progress := baseProgress()
	progress.Group = api.Group{Id: "group-1", Name: "PIMPSHRIMP", Size: 5, Theme: "pimps"}
	progress.Rank = 374
	progress.PassedGroups = []api.PassedGroup{
		{Name: "Group name not set", CurrentRank: 375},
	}

	body := render(progress)

	if !strings.Contains(body, "🎩 **PIMPSHRIMP passed *an unnamed group*!**") {
		t.Fatalf("expected the placeholder to render italic and unbolded, got:\n%s", body)
	}
	if strings.Contains(body, "Group name not set") {
		t.Fatalf("expected the raw placeholder text to never be shown, got:\n%s", body)
	}
}

func TestMessageAlsoLinePlaceholderGroupRendersAsUnnamed(t *testing.T) {
	progress := baseProgress()
	progress.Group = api.Group{Id: "group-1", Name: "PIMPSHRIMP", Size: 5, Theme: "pimps"}
	progress.Rank = 374
	progress.PassedGroups = []api.PassedGroup{
		{Name: "headliner", CurrentRank: 374},
		{Name: "quadraxis", CurrentRank: 375},
		{Name: "Group name not set", CurrentRank: 376},
	}
	progress.HeadlinePassed = "headliner"

	body := render(progress)

	if !strings.Contains(body, "Also stepped over **quadraxis** (375) and *an unnamed group* (376).") {
		t.Fatalf("expected the placeholder in the also-line to render as an unnamed group, got:\n%s", body)
	}
}

func TestMessageRivalAheadRendersNextUpLine(t *testing.T) {
	progress := baseProgress()
	progress.Rank = 374
	progress.TotalLevel = 5410
	progress.RivalAhead = &api.GroupNeighbour{Rank: 373, Name: "ijzeremannen", TotalLevel: 5411}

	body := render(progress)

	if !strings.Contains(body, "👀 Next up: **ijzeremannen** at rank 373 — 1 total level ahead.") {
		t.Fatalf("expected the next-up line with the level gap, got:\n%s", body)
	}
}

func TestMessageRivalAheadOmitsLevelGapWhenNotAhead(t *testing.T) {
	progress := baseProgress()
	progress.Rank = 374
	progress.TotalLevel = 5410
	progress.RivalAhead = &api.GroupNeighbour{Rank: 373, Name: "ijzeremannen", TotalLevel: 5410}

	body := render(progress)

	if !strings.Contains(body, "👀 Next up: **ijzeremannen** at rank 373.") {
		t.Fatalf("expected no level gap when the rival isn't actually ahead on levels, got:\n%s", body)
	}
	if strings.Contains(body, "ahead.") {
		t.Fatalf("expected no 'ahead' phrasing without a level gap, got:\n%s", body)
	}
}

func TestMessageRivalAheadAbsentOmitsNextUpLine(t *testing.T) {
	progress := baseProgress()
	progress.RivalAhead = nil

	body := render(progress)

	if strings.Contains(body, "Next up:") {
		t.Fatalf("expected no next-up line without a rival, got:\n%s", body)
	}
}

func TestMessageRivalAheadWorksWithoutABaseline(t *testing.T) {
	progress := baseProgress()
	progress.HasBaseline = false
	progress.PositionsGained = 0
	progress.LevelsGained = 0
	progress.ExperienceGained = 0
	progress.RivalAhead = &api.GroupNeighbour{Rank: 373, Name: "ijzeremannen", TotalLevel: 5411}
	progress.TotalLevel = 5410

	body := render(progress)

	if !strings.Contains(body, "👀 Next up: **ijzeremannen** at rank 373 — 1 total level ahead.") {
		t.Fatalf("expected the next-up line to render even without a baseline, got:\n%s", body)
	}
}

func TestMessageUnrankedStillRendersPassedGroupsAndRivalIfPresent(t *testing.T) {
	progress := baseProgress()
	progress.Rank = api.UnrankedGroupRank
	progress.PassedGroups = []api.PassedGroup{{Name: "quadraxis", CurrentRank: 375}}
	progress.RivalAhead = &api.GroupNeighbour{Rank: 373, Name: "ijzeremannen", TotalLevel: 5411}

	body := render(progress)

	if !strings.Contains(body, "Not currently placed") {
		t.Fatalf("expected the unranked line to still be shown, got:\n%s", body)
	}
	if !strings.Contains(body, "🎩") {
		t.Fatalf("expected the passed-groups section to still render, got:\n%s", body)
	}
	if !strings.Contains(body, "Next up:") {
		t.Fatalf("expected the rival-ahead line to still render, got:\n%s", body)
	}
}

func TestMessageStatesTheFullPassedCountAfterALargeClimb(t *testing.T) {
	progress := baseProgress()
	progress.PassedGroups = []api.PassedGroup{
		{Name: "a", CurrentRank: 315},
		{Name: "b", CurrentRank: 316},
		{Name: "c", CurrentRank: 317},
	}
	progress.PassedCount = 19

	body := render(progress)

	if !strings.Contains(body, "Also stepped over **b** (316) and **c** (317), and 16 more. That's **19** groups passed.") {
		t.Fatalf("expected the full count, got:\n%s", body)
	}
}

func TestMessageGivesTheCountWhenNobodyCanBeNamed(t *testing.T) {
	progress := baseProgress()
	progress.PassedGroups = nil
	progress.PassedCount = 4

	if body := render(progress); !strings.Contains(body, "passed 4 groups!**") {
		t.Fatalf("expected a bare count, got:\n%s", body)
	}
}
