package job

import (
	"context"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord/command/user_update"
	"github.com/ctfloyd/hazelmere-bot/src/internal/gain"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
)

type UserUpdateJob struct {
	logger            hz_logger.Logger
	gainedService     gain.GainedService
	hazelmere         *client.Hazelmere
	bot               *discord.Bot
	fallbackChannelId string
}

func NewUserUpdateJob(
	logger hz_logger.Logger,
	gainedService gain.GainedService,
	hazelmere *client.Hazelmere,
	bot *discord.Bot,
	fallbackChannelId string,
) *UserUpdateJob {
	return &UserUpdateJob{
		logger:            logger,
		gainedService:     gainedService,
		hazelmere:         hazelmere,
		bot:               bot,
		fallbackChannelId: fallbackChannelId,
	}
}

func (job *UserUpdateJob) Run() {
	ctx := context.Background()

	userResponse, err := job.hazelmere.User.GetAllUsers()
	if err != nil {
		job.logger.ErrorArgs(ctx, "Error getting all users: %v", err)
		return
	}

	for _, user := range userResponse.Users {
		if !user.AreMessagesEnabled() {
			job.logger.InfoArgs(ctx, "Skipping update for user (%s); their messages are disabled.", user.RunescapeName)
			continue
		}

		if user.IsTrackingEnabled() {
			// Route each user's update to the channel configured on their
			// account, falling back to the job's default channel when unset.
			channelId := user.DiscordChannelId
			if channelId == "" {
				channelId = job.fallbackChannelId
			}

			job.logger.InfoArgs(ctx, "Job is calculating gains and posting update for user (%s) on channel (%s).", user.RunescapeName, channelId)
			gains, err := job.gainedService.CalculateUserGains(user.RunescapeName, 1, gain.TimeUnitDays)
			if err != nil {
				job.logger.ErrorArgs(ctx, "Error calculating gains for user (%s): %v", user.RunescapeName, err)
				continue
			}

			message := user_update.CreateMessage(user.RunescapeName, 1, gain.TimeUnitDays, gains)
			job.bot.SendMessageEmbed(channelId, message)
		}
	}

}
