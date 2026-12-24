package job

import (
	"context"
	"errors"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord/command/group_celebration"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord/command/group_update"
	"github.com/ctfloyd/hazelmere-bot/src/internal/foundation/monitor"
)

const progressWindowDays = 1

type GroupUpdateJob struct {
	monitor           *monitor.Monitor
	hazelmere         *client.Hazelmere
	bot               *discord.Bot
	fallbackChannelId string
}

func NewGroupUpdateJob(
	mon *monitor.Monitor,
	hazelmere *client.Hazelmere,
	bot *discord.Bot,
	fallbackChannelId string,
) *GroupUpdateJob {
	return &GroupUpdateJob{
		monitor:           mon,
		hazelmere:         hazelmere,
		bot:               bot,
		fallbackChannelId: fallbackChannelId,
	}
}

func (job *GroupUpdateJob) Run() error {
	ctx, span := job.monitor.StartSpan(context.Background(), "GroupUpdateJob.Run")
	defer span.End()

	response, err := job.hazelmere.Group.GetAllGroups()
	if err != nil {
		job.monitor.Logger().ErrorArgs(ctx, "Error getting all groups: %v", err)
		return err
	}

	for _, group := range response.Groups {
		if !group.IsTrackingEnabled() {
			continue
		}

		channelId := group.DiscordChannelId
		if channelId == "" {
			channelId = job.fallbackChannelId
		}

		job.monitor.Logger().InfoArgs(ctx, "Posting group update for (%s) on channel (%s).", group.Name, channelId)

		progress, err := job.hazelmere.GroupProgress.GetProgress(group.Id, progressWindowDays)
		if err != nil {
			if errors.Is(err, client.ErrSnapshotNotFound) {
				job.monitor.Logger().InfoArgs(ctx, "Group (%s) has not been snapshotted yet; skipping its update.", group.Name)
				continue
			}

			job.monitor.Logger().ErrorArgs(ctx, "Error getting progress for group (%s): %v", group.Name, err)
			continue
		}

		job.bot.SendMessageEmbed(channelId, group_update.CreateMessage(progress.Progress))
		job.announceAchievements(ctx, group, channelId, progress.Progress)
	}

	return nil
}

func (job *GroupUpdateJob) announceAchievements(ctx context.Context, group api.Group, channelId string, progress api.GroupProgress) {
	for _, achievement := range progress.Achievements {
		job.monitor.Logger().InfoArgs(ctx, "Posting goal celebration for group (%s), goal (%s).", group.Name, achievement.Goal.Id)

		if err := job.bot.SendMessageEmbedWithResult(channelId, group_celebration.CreateMessage(group, achievement)); err != nil {
			job.monitor.Logger().ErrorArgs(ctx,
				"Could not post the celebration for goal (%s); leaving it unannounced so the next run retries: %v",
				achievement.Goal.Id, err)
			continue
		}

		if _, err := job.hazelmere.GroupGoal.Announce(achievement.Goal.Id); err != nil {
			job.monitor.Logger().ErrorArgs(ctx,
				"Posted the celebration for goal (%s) but could not mark it announced, so it may be posted again: %v",
				achievement.Goal.Id, err)
		}
	}
}
