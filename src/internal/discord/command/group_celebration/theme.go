package group_celebration

import (
	"regexp"
	"strings"
)

type theme struct {
	name       string
	keywords   []string
	cheers     []string
	praise     []string
	roasts     []string
	idleRoasts []string
}

var genericTheme = theme{
	name: "generic",
	cheers: []string{
		"Goal cleared: **%s**. Absolute movement.",
		"**%s** — done. The leaderboard felt that one.",
		"That's **%s** in the bag. Shamelessly good work.",
	},
	praise: []string{
		"**%s** did the heavy lifting and it is not particularly close.",
		"**%s** carried this one. Give them a minute to stop flexing.",
		"Most of this is just **%s** refusing to log out.",
	},
	roasts: []string{
		"**%s** contributed. Technically. In the way a participation trophy is technically a trophy.",
		"**%s** turned up with the enthusiasm of someone reading the terms of service.",
		"**%s** helped about as much as a cosmetic override.",
	},
	idleRoasts: []string{
		"**%s** did not gain a single level this whole goal. Genuinely impressive commitment to standing still.",
		"**%s** contributed nothing, which at least kept the maths simple.",
		"**%s** has not touched the game since this goal was set. We assume everything is fine.",
	},
}

var themes = []theme{
	{
		name:     "nautical",
		keywords: []string{"nautical", "sea", "sail", "pirate", "boat", "ship", "navy", "ocean", "fish"},
		cheers: []string{
			"⚓ **%s** — cleared, and not a single one of you fell overboard.",
			"🌊 **%s**. Full sail, following wind, the lot.",
			"🏴‍☠️ **%s** plundered successfully. Divide the spoils unevenly.",
		},
		praise: []string{
			"**%s** was the entire wind in these sails.",
			"**%s** rowed while the rest of you admired the view.",
			"Captain **%s**, doing the work of a full crew.",
		},
		roasts: []string{
			"**%s** was less crew, more ballast.",
			"**%s** contributed at roughly the pace of continental drift.",
			"**%s** spent the voyage below deck. We heard the snoring.",
		},
		idleRoasts: []string{
			"**%s** never left the harbour. Not once.",
			"**%s** is still technically listed as crew, which is generous.",
			"**%s** gained nothing, which is somehow worse than sinking.",
		},
	},
	{
		name:     "food",
		keywords: []string{"food", "cheese", "snack", "chef", "cook", "pizza", "bread", "meat", "sandwich", "dinner"},
		cheers: []string{
			"🧀 **%s** — served, plated, and frankly delicious.",
			"🍳 **%s**. Chef's kiss.",
			"🍕 **%s** cleared. Someone get the good plates out.",
		},
		praise: []string{
			"**%s** cooked. Everyone else watched.",
			"**%s** brought the whole meal. The rest of you brought napkins.",
			"**%s** is the only one who read the recipe.",
		},
		roasts: []string{
			"**%s** brought a bag of ice to the potluck.",
			"**%s** contributed a garnish. A small one.",
			"**%s** stirred it once and called it cooking.",
		},
		idleRoasts: []string{
			"**%s** gained nothing. Not even a single crumb.",
			"**%s** showed up with an empty dish and a story.",
			"**%s** has not been in the kitchen since this goal was set.",
		},
	},
	{
		name:     "space",
		keywords: []string{"space", "star", "cosmic", "astro", "moon", "rocket", "galaxy", "orbit", "nasa", "alien"},
		cheers: []string{
			"🚀 **%s** — liftoff achieved.",
			"🌌 **%s** cleared. Small step, enormous leap, etc.",
			"🛰️ **%s**. Mission control is losing it.",
		},
		praise: []string{
			"**%s** was basically the entire propulsion system.",
			"**%s** burned the fuel while everyone else enjoyed the view.",
			"**%s** did the orbital mechanics single-handedly.",
		},
		roasts: []string{
			"**%s** contributed roughly one gram of thrust.",
			"**%s** was payload, not crew.",
			"**%s** moved at a pace best measured in light-years.",
		},
		idleRoasts: []string{
			"**%s** gained nothing. Deep space is more active.",
			"**%s** never made it off the launchpad.",
			"**%s** remains in cryosleep. We checked.",
		},
	},
	{
		name:     "medieval",
		keywords: []string{"medieval", "knight", "castle", "dragon", "king", "queen", "sword", "round table", "crusade", "lord"},
		cheers: []string{
			"⚔️ **%s** — the realm rejoices.",
			"🏰 **%s** cleared. The bards are already writing it badly.",
			"👑 **%s**. A glorious and mildly unbalanced campaign.",
		},
		praise: []string{
			"**%s** carried the banner and most of the army.",
			"Ser **%s** fought while the others held the horses.",
			"**%s** did enough for a statue, minimum.",
		},
		roasts: []string{
			"**%s** fought bravely from behind a tree.",
			"**%s** contributed at the level of a particularly keen squire.",
			"**%s** mostly guarded the camp. Nobody attacked the camp.",
		},
		idleRoasts: []string{
			"**%s** gained nothing and shall be remembered for nothing.",
			"**%s** never drew their sword. It may be rusted shut.",
			"**%s** has been in the tavern this entire campaign.",
		},
	},
	{
		name:     "pimp",
		keywords: []string{"pimp", "hustle", "hustler", "shrimp"},
		cheers: []string{
			"🎩 **%s** — handled, and the hat never once moved.",
			"🪶 **%s**. Cane tapped twice, business concluded.",
			"💜 **%s** cleared. The whole outfit eats tonight.",
		},
		praise: []string{
			"**%s** ran the entire hustle while the rest of you admired your own reflections.",
			"**%s** earned. Everyone else accessorised.",
			"**%s** is the only one in this outfit who actually put in a shift.",
		},
		roasts: []string{
			"**%s** contributed the energy of a man who owns one hat and no plan.",
			"**%s** mostly posed. The cane is purely decorative, apparently.",
			"**%s** brought the coat but forgot the hustle.",
		},
		idleRoasts: []string{
			"**%s** gained nothing. All coat, no cane, no clue.",
			"**%s** has not worked a single day since this goal was set. Pure ornament.",
			"**%s** contributed absolutely bugger all and is still dressed like the boss.",
		},
	},
	{
		name:     "animal",
		keywords: []string{"animal", "cat", "dog", "goblin", "frog", "bird", "wolf", "bear", "monkey", "duck", "zoo"},
		cheers: []string{
			"🐾 **%s** — cleared, somehow, by this lot.",
			"🦆 **%s**. Chaotic, loud, effective.",
			"🐸 **%s** done. Nature is healing.",
		},
		praise: []string{
			"**%s** is the apex predator of this group.",
			"**%s** did the hunting. Everyone else did the napping.",
			"**%s** carried the pack on their back.",
		},
		roasts: []string{
			"**%s** contributed with all the urgency of a sunbathing lizard.",
			"**%s** is the group's emotional support member. Emphasis on support, not output.",
			"**%s** moved once, in their sleep.",
		},
		idleRoasts: []string{
			"**%s** gained nothing. Even hibernation has more progress.",
			"**%s** has not stirred since this goal was set.",
			"**%s** is playing dead. Convincingly.",
		},
	},
}

var themeWordSplitter = regexp.MustCompile("[^a-z]+")

func themeFor(themeText string) theme {
	text := strings.ToLower(themeText)
	if strings.TrimSpace(text) == "" {
		return genericTheme
	}

	words := make(map[string]bool)
	for _, word := range themeWordSplitter.Split(text, -1) {
		if word == "" {
			continue
		}

		words[word] = true
		if singular, ok := strings.CutSuffix(word, "s"); ok && singular != "" {
			words[singular] = true
		}
	}

	for _, candidate := range themes {
		for _, keyword := range candidate.keywords {
			if strings.Contains(keyword, " ") {
				if strings.Contains(text, keyword) {
					return candidate
				}
				continue
			}

			if words[keyword] {
				return candidate
			}
		}
	}

	return genericTheme
}

func pick(lines []string, seed uint32) string {
	if len(lines) == 0 {
		return ""
	}

	return lines[int(seed%uint32(len(lines)))]
}
