package monitor

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type Metrics struct {
	messagesSent        metric.Int64Counter
	messageSendDuration metric.Float64Histogram
	commandDuration     metric.Float64Histogram
}

func NewMetrics() *Metrics {
	meter := otel.Meter("hazelmere-bot")

	messagesSent, _ := meter.Int64Counter(
		"hazelmere.discord.message.sent",
		metric.WithDescription("Count of Discord messages the bot attempted to send, labelled by outcome."),
	)

	messageSendDuration, _ := meter.Float64Histogram(
		"hazelmere.discord.message.send_duration",
		metric.WithUnit("ms"),
		metric.WithDescription("Duration of sending a Discord message embed."),
	)

	commandDuration, _ := meter.Float64Histogram(
		"hazelmere.discord.command.duration",
		metric.WithUnit("ms"),
		metric.WithDescription("Duration of a Discord slash command invocation, labelled by command and outcome."),
	)

	return &Metrics{messagesSent: messagesSent, messageSendDuration: messageSendDuration, commandDuration: commandDuration}
}

func (m *Metrics) RecordMessageSent(ctx context.Context, outcome string, duration time.Duration) {
	attrs := metric.WithAttributes(attribute.String("outcome", outcome))
	m.messagesSent.Add(ctx, 1, attrs)
	m.messageSendDuration.Record(ctx, float64(duration.Milliseconds()), attrs)
}

func (m *Metrics) RecordCommand(ctx context.Context, command string, outcome string, duration time.Duration) {
	m.commandDuration.Record(ctx, float64(duration.Milliseconds()), metric.WithAttributes(
		attribute.String("command", command),
		attribute.String("outcome", outcome),
	))
}
