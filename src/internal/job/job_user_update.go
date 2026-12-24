package job

import (
	"context"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord/command/user_update"
	"github.com/ctfloyd/hazelmere-bot/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-bot/src/internal/gain"
)

type UserUpdateJob struct {
	monitor           *monitor.Monitor
	gainedService     gain.GainedService
	hazelmere         *client.Hazelmere
	bot               *discord.Bot
	fallbackChannelId string
}

func NewUserUpdateJob(
	mon *monitor.Monitor,
	gainedService gain.GainedService,
	hazelmere *client.Hazelmere,
	bot *discord.Bot,
	fallbackChannelId string,
) *UserUpdateJob {
	return &UserUpdateJob{
		monitor:           mon,
		gainedService:     gainedService,
		hazelmere:         hazelmere,
		bot:               bot,
		fallbackChannelId: fallbackChannelId,
	}
}

func (job *UserUpdateJob) Run() error {
	ctx, span := job.monitor.StartSpan(context.Background(), "UserUpdateJob.Run")
	defer span.End()

	userResponse, err := job.hazelmere.User.GetAllUsers()
	if err != nil {
		job.monitor.Logger().ErrorArgs(ctx, "Error getting all users: %v", err)
		return err
	}

	for _, user := range userResponse.Users {
		if !user.AreMessagesEnabled() {
			job.monitor.Logger().InfoArgs(ctx, "Skipping update for user (%s); their messages are disabled.", user.RunescapeName)
			continue
		}

		if user.IsTrackingEnabled() {
			channelId := user.DiscordChannelId
			if channelId == "" {
				channelId = job.fallbackChannelId
			}

			job.monitor.Logger().InfoArgs(ctx, "Job is calculating gains and posting update for user (%s) on channel (%s).", user.RunescapeName, channelId)
			gains, err := job.gainedService.CalculateUserGains(user.RunescapeName, 1, gain.TimeUnitDays)
			if err != nil {
				job.monitor.Logger().ErrorArgs(ctx, "Error calculating gains for user (%s): %v", user.RunescapeName, err)
				continue
			}

			message := user_update.CreateMessage(user.RunescapeName, 1, gain.TimeUnitDays, gains)
			job.bot.SendMessageEmbed(channelId, message)
		}
	}

	return nil
}
