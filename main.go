package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MidyMidy-MC/mech-notice-bot/config"
	"github.com/MidyMidy-MC/mech-notice-bot/mech"
	"github.com/MidyMidy-MC/mech-notice-bot/tgbot"
	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:  "mech-notice-bot",
		Usage: "Mech kill SSE notifier for Telegram",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config",
				Aliases: []string{"c"},
				Value:   "config.yaml",
				Usage:   "config yaml file",
			},
			&cli.BoolFlag{
				Name:  "once-test",
				Usage: "send a test message and exit",
			},
			&cli.BoolFlag{
				Name:  "dry-run",
				Usage: "log messages without sending to Telegram",
			},
		},
		Action: run,
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}

func run(c *cli.Context) error {
	configPath := c.String("config")
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}

	sarcasmPath := config.ResolvePath(configPath, cfg.SarcasmFile)
	sarcasms, err := config.LoadSarcasms(sarcasmPath)
	if err != nil {
		return err
	}

	dryRun := c.Bool("dry-run")
	token := ""
	if dryRun {
		token = os.Getenv(cfg.Telegram.TokenEnv)
	} else {
		token, err = config.LoadToken(cfg.Telegram.TokenEnv)
		if err != nil {
			return err
		}
	}

	renderer := mech.NewRenderer(cfg.Units, cfg.Weapons, sarcasms)
	bot, err := tgbot.New(tgbot.Options{
		Token:    token,
		ChatID:   cfg.Telegram.ChatID,
		APIBase:  cfg.Telegram.APIBase,
		Proxy:    cfg.Telegram.Proxy,
		Retry:    cfg.Telegram.Retry,
		Interval: cfg.Telegram.SendInterval(),
		DryRun:   dryRun,
	})
	if err != nil {
		return err
	}

	if c.Bool("once-test") {
		text := "🛠 击杀播报器自检：链路 OK，等待战场开火。\n" + renderer.Sarcasm()
		if bot.Send(context.Background(), text) {
			fmt.Println("test send ok")
		} else {
			fmt.Println("test send FAILED")
		}
		return nil
	}

	streams := make([]mech.Stream, 0, len(cfg.Streams))
	for _, s := range cfg.Streams {
		streams = append(streams, mech.Stream{
			Name:      s.Name,
			URL:       s.URL,
			VerifyTLS: s.TLSVerify(),
		})
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if !dryRun {
		if !waitForTelegram(ctx, bot) {
			return nil
		}
	}

	log.Printf("start: chat=%d sarcasms=%d streams=%d", cfg.Telegram.ChatID, len(sarcasms), len(streams))
	for _, st := range streams {
		log.Printf("stream %s: %s verify_tls=%t", st.Name, st.URL, st.VerifyTLS)
	}

	notifier := tgbot.NewNotifier(streams, renderer, bot)
	notifier.Run(ctx)
	return nil
}

// waitForTelegram calls getMe until it succeeds or ctx is cancelled, so SSE
// streams are not subscribed before the Telegram API is reachable.
func waitForTelegram(ctx context.Context, bot *tgbot.Bot) bool {
	backoff := 3 * time.Second
	const maxBackoff = 60 * time.Second

	for {
		me, err := bot.GetMe(ctx)
		if err == nil {
			name := me.FirstName
			if me.LastName != "" {
				name += " " + me.LastName
			}
			username := me.Username
			if username == "" {
				username = "-"
			}
			log.Printf("telegram getMe ok: name=%q username=%s id=%d is_bot=%t",
				name, username, me.ID, me.IsBot)
			return true
		}
		if ctx.Err() != nil {
			return false
		}

		log.Printf("telegram getMe failed: %v; retry in %ds", err, int(backoff/time.Second))
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return false
		case <-timer.C:
		}

		backoff *= 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
	}
}
