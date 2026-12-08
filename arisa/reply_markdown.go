package arisa

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const (
	defaultAdbSerial = "127.0.0.1:5555"
	defaultAdbPath   = "adb"
)

type adbTarget struct {
	path   string
	serial string
}

func WithAdbSerial(serial string) BotOption {
	return func(b *Bot) error {
		if value := strings.TrimSpace(serial); value != "" {
			b.adbSerial = value
		}
		return nil
	}
}

func WithAdbPath(path string) BotOption {
	return func(b *Bot) error {
		if value := strings.TrimSpace(path); value != "" {
			b.adbPath = value
		}
		return nil
	}
}

func (b *Bot) ReplyMarkdown(target any, markdown string) error {
	if b == nil {
		return errNoClient
	}
	ch := resolveChannel(b.client, b, target)
	if err := ch.Err(); err != nil {
		return err
	}
	return sendMarkdown(b, ch.ID, markdown)
}

func (ch *Channel) ReplyMarkdown(markdown string) error {
	if ch == nil {
		return errNilChannel
	}
	if err := ch.Err(); err != nil {
		return err
	}
	return sendMarkdown(ch.bot, ch.ID, markdown)
}

func (c *ChatContext) ReplyMarkdown(markdown string) error {
	if c == nil || c.Channel == nil {
		return errNilChannel
	}
	return sendMarkdown(c.bot, c.Channel.ID, markdown)
}

func sendMarkdown(b *Bot, channelID int64, markdown string) error {
	if channelID <= 0 {
		return errInvalidChannelID
	}
	parsed := ParseMarkdown(markdown)
	if strings.TrimSpace(parsed.Text) == "" {
		return fmt.Errorf("arisa: markdown message is empty")
	}
	attachment := ""
	if len(parsed.Attachment) > 0 {
		raw, err := json.Marshal(parsed.Attachment)
		if err != nil {
			return fmt.Errorf("arisa: encode attachment: %w", err)
		}
		attachment = string(raw)
	}
	return runAdbIntent(b.adbTarget(), channelID, parsed.Text, attachment)
}

func (b *Bot) adbTarget() adbTarget {
	target := adbTarget{path: defaultAdbPath, serial: defaultAdbSerial}
	if value := strings.TrimSpace(os.Getenv("ADB_PATH")); value != "" {
		target.path = value
	}
	if value := strings.TrimSpace(os.Getenv("ADB_SERIAL")); value != "" {
		target.serial = value
	} else if value := strings.TrimSpace(os.Getenv("ANDROID_SERIAL")); value != "" {
		target.serial = value
	}
	if b == nil {
		return target
	}
	if b.adbPath != "" {
		target.path = b.adbPath
	}
	if b.adbSerial != "" {
		target.serial = b.adbSerial
	}
	return target
}

func runAdbIntent(target adbTarget, channelID int64, text, attachment string) error {
	cmd := exec.Command(target.path, "-s", target.serial, "shell", "sh", "-s")
	cmd.Stdin = strings.NewReader(adbIntentScript(channelID, text, attachment))
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("arisa: adb send: %w: %s", err, strings.TrimSpace(output.String()))
	}
	result := output.String()
	for _, failure := range []string{"Error:", "Exception", "Failure"} {
		if strings.Contains(result, failure) {
			return fmt.Errorf("arisa: adb send: %s", strings.TrimSpace(result))
		}
	}
	return nil
}

func adbIntentScript(channelID int64, text, attachment string) string {
	body := []string{
		"am start -n com.kakao.talk/.activity.RecentExcludeIntentFilterActivity",
		"-a android.intent.action.SEND -t text/plain",
		"--es android.intent.extra.TEXT " + shellQuote(text),
		"--es EXTRA_CHAT_MESSAGE " + shellQuote(text),
	}
	if attachment != "" {
		body = append(body, "--es EXTRA_CHAT_ATTACHMENT "+shellQuote(attachment))
	}
	body = append(body,
		"--ei EXTRA_CHAT_MESSAGE_TYPE_VALUE 1",
		"--el key_id "+strconv.FormatInt(channelID, 10)+" --ei key_type 1 --ez key_from_direct_share true",
	)
	return strings.Join(body, " ") + "\n"
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
