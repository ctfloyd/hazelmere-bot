package initialize

import (
	"github.com/ctfloyd/hazelmere-bot/src/internal/job"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_otel"
	"github.com/go-co-op/gocron/v2"
	"time"
	_ "time/tzdata"
)

func InitializeScheduler(
	jobMonitor *hz_otel.JobMonitor,
	userUpdateJob *job.UserUpdateJob,
	groupUpdateJob *job.GroupUpdateJob,
) gocron.Scheduler {
	location, err := time.LoadLocation("America/Chicago")
	if err != nil {
		panic(err)
	}

	scheduler, err := gocron.NewScheduler(gocron.WithLocation(location))
	if err != nil {
		panic(err)
	}

	everyDayAtSixAm := gocron.DailyJob(1,
		gocron.NewAtTimes(
			gocron.NewAtTime(6, 0, 0),
		),
	)
	_, err = scheduler.NewJob(
		everyDayAtSixAm,
		gocron.NewTask(jobMonitor.Wrap("user_update", userUpdateJob.Run)),
	)

	if err != nil {
		panic(err)
	}

	_, err = scheduler.NewJob(
		everyDayAtSixAm,
		gocron.NewTask(jobMonitor.Wrap("group_update", groupUpdateJob.Run)),
	)

	if err != nil {
		panic(err)
	}

	return scheduler
}
