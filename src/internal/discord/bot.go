package discord

import (
	"context"
	"errors"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/ctfloyd/hazelmere-bot/src/internal/discord/command"
	"github.com/ctfloyd/hazelmere-bot/src/internal/foundation/monitor"
)

type Bot struct {
	monitor *monitor.Monitor
	session *discordgo.Session
}

func NewBot(mon *monitor.Monitor, session *discordgo.Session) *Bot {
	return &Bot{monitor: mon, session: session}
}

func (bot *Bot) Run(commands []command.DiscordCommand) {
	err := bot.session.Open()
	if err != nil {
		panic(err)
	}

	for _, discordCommand := range commands {
		_, err = bot.session.ApplicationCommandCreate(bot.session.State.User.ID, discordCommand.GuildId, &discordCommand.Command)
		if err != nil {
			panic(err)
		}
	}

	bot.session.AddHandler(func(discord *discordgo.Session, i *discordgo.InteractionCreate) {
		for _, discordCommand := range commands {
			if i.ApplicationCommandData().Name == discordCommand.Name {
				bot.handleCommand(discordCommand, discord, i)
			}
		}
	})
}

func (bot *Bot) handleCommand(discordCommand command.DiscordCommand, session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	start := time.Now()
	outcome := "success"

	defer func() {
		if r := recover(); r != nil {
			outcome = "panic"
			bot.monitor.Logger().ErrorArgs(context.Background(), "Command (%s) panicked: %v", discordCommand.Name, r)
		}
		bot.monitor.Metrics().RecordCommand(context.Background(), discordCommand.Name, outcome, time.Since(start))
	}()

	discordCommand.Handler.HandleCommand(session, interaction)
}

func (bot *Bot) SendMessageEmbed(channelId string, message command.DiscordMessage) {
	_ = bot.SendMessageEmbedWithResult(channelId, message)
}

func (bot *Bot) SendMessageEmbedWithResult(channelId string, message command.DiscordMessage) error {
	start := time.Now()

	if bot.session == nil {
		bot.monitor.Logger().WarnArgs(context.Background(), "Tried to send a message but session is nil")
		bot.monitor.Metrics().RecordMessageSent(context.Background(), "error", time.Since(start))
		return errors.New("discord session is not open")
	}

	outcome := "success"
	var sendErr error
	for _, embed := range message.Embeds {
		_, err := bot.session.ChannelMessageSendEmbed(channelId, embed)
		if err != nil {
			bot.monitor.Logger().ErrorArgs(context.Background(), "Tried to send a message but could not send embed: %v", err)
			outcome = "error"
			if sendErr == nil {
				sendErr = err
			}
		}
	}

	bot.monitor.Metrics().RecordMessageSent(context.Background(), outcome, time.Since(start))
	return sendErr
}

func (bot *Bot) Cleanup() {
	if bot.session != nil {
		_ = bot.session.Close()
	}
}
