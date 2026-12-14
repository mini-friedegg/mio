package arisa

import "context"

func (ch *Channel) Reply(ctx context.Context, text string, opts ...SendOption) error {
	if ch == nil {
		return ErrNilChannel
	}
	return ch.send(ctx, text, opts...)
}

func (ch *Channel) ReplyMedia(ctx context.Context, source string, opts ...MediaOption) error {
	if ch == nil {
		return ErrNilChannel
	}
	return ch.sendMediaSource(ctx, source, MediaSingle, opts...)
}

func (ch *Channel) ReplyMultiMedia(ctx context.Context, sources ...string) error {
	if ch == nil {
		return ErrNilChannel
	}
	if len(sources) == 0 {
		return ErrNoMedia
	}
	files, err := mediaFromPaths(ctx, ch.mediaClient(), sources)
	if err != nil {
		return err
	}
	return ch.sendMedia(ctx, files, MediaMultiple)
}

func (ch *Channel) ReplyMediaBase64(ctx context.Context, encoded string, opts ...MediaOption) error {
	if ch == nil {
		return ErrNilChannel
	}
	mf, err := PrepareMediaBase64(encoded, opts...)
	if err != nil {
		return err
	}
	return ch.sendMedia(ctx, []MediaFile{mf}, MediaSingle)
}

func (ch *Channel) ReplyMultiMediaBase64(ctx context.Context, encoded ...string) error {
	if ch == nil {
		return ErrNilChannel
	}
	if len(encoded) == 0 {
		return ErrNoMedia
	}
	files, err := mediaFromBase64(encoded)
	if err != nil {
		return err
	}
	return ch.sendMedia(ctx, files, MediaMultiple)
}

func (ch *Channel) ReplyImage(ctx context.Context, source string, opts ...MediaOption) error {
	if ch == nil {
		return ErrNilChannel
	}
	return ch.sendImage(ctx, source, opts...)
}

func (ch *Channel) ReplyImageBytes(ctx context.Context, name string, data []byte) error {
	if ch == nil {
		return ErrNilChannel
	}
	return ch.sendMedia(ctx, imageMedia(name, data), MediaSingle)
}

func (ch *Channel) ReplyAudio(ctx context.Context, source string, opts ...MediaOption) error {
	if ch == nil {
		return ErrNilChannel
	}
	return ch.sendAudio(ctx, source, opts...)
}

func (ch *Channel) ReplyAudioBytes(ctx context.Context, name string, data []byte) error {
	if ch == nil {
		return ErrNilChannel
	}
	return ch.sendMedia(ctx, audioMedia(name, data), MediaSingle)
}

func (ch *Channel) ReplyFile(ctx context.Context, source string, opts ...MediaOption) error {
	if ch == nil {
		return ErrNilChannel
	}
	return ch.sendFile(ctx, source, opts...)
}

func (ch *Channel) ReplyFileBytes(ctx context.Context, name string, data []byte) error {
	if ch == nil {
		return ErrNilChannel
	}
	return ch.sendMedia(ctx, fileMedia(name, data), MediaSingle)
}

func (ch *Channel) ReplyMarkdown(ctx context.Context, text string, opts ...SendOption) error {
	if ch == nil {
		return ErrNilChannel
	}
	return markdownOn(ctx, ch.client, ch.bot, ch.ID, text, opts...)
}

func (ch *Channel) ReplyRawMarkdown(ctx context.Context, text string, rich RichText, opts ...SendOption) error {
	if ch == nil {
		return ErrNilChannel
	}
	return rawMarkdownOn(ctx, ch.client, ch.bot, ch.ID, text, rich, opts...)
}

func (ch *Channel) ReplyLocation(ctx context.Context, loc Location) error {
	if ch == nil {
		return ErrNilChannel
	}
	return locationOn(ctx, ch.client, ch.bot, ch.ID, loc)
}

func (ch *Channel) ReplyMiniEmoji(ctx context.Context, text string, emojis ...MiniEmoji) error {
	if ch == nil {
		return ErrNilChannel
	}
	return miniEmojiOn(ctx, ch.client, ch.bot, ch.ID, text, emojis)
}

func (ch *Channel) ReplyProfile(ctx context.Context, card ProfileCard) error {
	if ch == nil {
		return ErrNilChannel
	}
	return profileOn(ctx, ch.client, ch.bot, ch.ID, card)
}

func (ch *Channel) ReplyContact(ctx context.Context, ct Contact) error {
	if ch == nil {
		return ErrNilChannel
	}
	return contactOn(ctx, ch.client, ch.bot, ch.ID, ct)
}
