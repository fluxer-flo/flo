package flo

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"time"
)

func (r *REST) GetChannel(ctx context.Context, channelID ID) (Channel, error) {
	var resp Channel
	err := r.RequestJSON(ctx, RESTRequest{
		Method: "GET",
		Path:   fmt.Sprintf("/v1/channels/%d", channelID),
		Bucket: fmt.Sprintf("channel:read:%d", channelID),
	}, &resp)
	if err != nil {
		return Channel{}, err
	}

	cacheChannel(&resp, r.Cache)
	return resp, nil
}

type UpdateChannelOpts struct {
	Name           *string                `json:"name,omitempty"`
	Topic          *string                `json:"topic,omitempty"`
	URL            *string                `json:"url,omitempty"`
	Icon           *string                `json:"icon,omitempty"`
	OwnerID        *string                `json:"owner_id,omitempty"`
	Position       *int                   `json:"position,omitempty"`
	ParentID       *ID                    `json:"parent_id,omitempty"`
	Bitrate        *int                   `json:"bitrate,omitempty"`
	UserLimit      *int                   `json:"user_limit,omitempty"`
	RTCRegion      *string                `json:"rtc_region,omitempty"`
	PermOverwrites []ChannelPermOverwrite `json:"permission_overwrites,omitzero"`
	Recipients     []User                 `json:"recipients,omitzero"`
	NSFW           *bool                  `json:"nsfw,omitempty"`
	RateLimitSecs  *int                   `json:"rate_limit_per_user,omitempty"`
	Nicks          map[ID]string          `json:"nicks,omitzero"`
}

func (r *REST) UpdateChannel(ctx context.Context, channelID ID, opts UpdateChannelOpts) (Channel, error) {
	var resp Channel
	err := r.RequestJSON(ctx, RESTRequest{
		Method:  "PATCH",
		Path:    fmt.Sprintf("/v1/channels/%d", channelID),
		Bucket:  fmt.Sprintf("channel:update:%d", channelID),
		Payload: opts,
	}, &resp)
	if err != nil {
		return Channel{}, err
	}

	cacheChannel(&resp, r.Cache)
	return resp, nil
}

func (r *REST) DeleteChannel(ctx context.Context, channelID ID) error {
	return r.RequestNoContent(ctx, RESTRequest{
		Method: "DELETE",
		Path:   fmt.Sprintf("/v1/channels/%d", channelID),
		Bucket: fmt.Sprintf("channel:delete:%d", channelID),
	})
}

type GetMessagesOpts struct {
	// Around is specified as around=... in the URL if not 0.
	Around ID
	// Before is specified as before=... in the URL if not 0.
	Before ID
	// After is specified as after=... in the URL if not 0.
	After ID
	// Limit is specified as limit=... in the URL if not 0.
	Limit int
}

func (r *REST) GetMessages(ctx context.Context, channelID ID, opts GetMessagesOpts) ([]Message, error) {
	query := url.Values{}
	if opts.Around != 0 {
		query.Set("around", fmt.Sprint(opts.Around))
	}
	if opts.Before != 0 {
		query.Set("before", fmt.Sprint(opts.Before))
	}
	if opts.After != 0 {
		query.Set("after", fmt.Sprint(opts.After))
	}
	if opts.Limit != 0 {
		query.Set("limit", fmt.Sprint(opts.Limit))
	}

	var resp []Message
	err := r.RequestJSON(ctx, RESTRequest{
		Method: "GET",
		Path:   fmt.Sprintf("/v1/channels/%d/messages", channelID),
		Query:  query.Encode(),
		Bucket: fmt.Sprintf("channel:messages:read:%d", channelID),
	}, &resp)
	if err != nil {
		return nil, err
	}

	cacheMessages(channelID, resp, r.Cache)
	return resp, nil
}

func (r *REST) GetMessage(ctx context.Context, channelID ID, msgID ID) (Message, error) {
	var resp Message
	err := r.RequestJSON(ctx, RESTRequest{
		Method: "GET",
		Path:   fmt.Sprintf("/v1/channels/%d/messages/%d", channelID, msgID),
		Bucket: fmt.Sprintf("channel:message:read:%d", channelID),
	}, &resp)
	if err != nil {
		return Message{}, err
	}

	cacheMessage(&resp, r.Cache)
	return resp, nil
}

// CreateMessageOpts specifies a message to send.
type CreateMessageOpts struct {
	Content          string                 `json:"content,omitempty"`
	Embeds           []EmbedOpts            `json:"embeds,omitempty"`
	Attachments      []CreateAttachmentOpts `json:"attachments,omitempty"`
	MessageReference MessageReferenceOpts   `json:"message_reference,omitzero"`
	AllowedMentions  *AllowedMentions       `json:"allowed_mentions,omitempty"`
	Flags            MessageFlags           `json:"flags,omitzero"`
	Nonce            string                 `json:"nonce,omitempty"`
	StickerIDs       []ID                   `json:"sticker_ids,omitempty"`
	TTS              bool                   `json:"tts,omitzero"`
}

// EmbedOpts specifies a rich embed when creating or editing a message.
type EmbedOpts struct {
	URL         string          `json:"url,omitempty"`
	Title       string          `json:"title,omitempty"`
	Color       ColorInt        `json:"color,omitzero"`
	Timestamp   time.Time       `json:"timestamp,omitzero"`
	Description string          `json:"description,omitempty"`
	Author      EmbedAuthorOpts `json:"author,omitzero"`
	Image       EmbedMediaOpts  `json:"image,omitzero"`
	Thumbnail   EmbedMediaOpts  `json:"thumbnail,omitzero"`
	Footer      EmbedFooterOpts `json:"footer,omitzero"`
	Fields      []EmbedField    `json:"fields,omitempty"`
}

// EmbedAuthorOpts specifies an embed author when creating or editing a message.
type EmbedAuthorOpts struct {
	Name    string `json:"name"`
	URL     string `json:"url,omitempty"`
	IconURL string `json:"icon_url,omitempty"`
}

// EmbedAuthorOpts specifies embed media when creating or editing a message.
type EmbedMediaOpts struct {
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
}

// EmbedAuthorOpts specifies an embed footer when creating or editing a message.
type EmbedFooterOpts struct {
	Text    string `json:"text"`
	IconURL string `json:"icon_url,omitempty"`
}

// CreateAttachmentOpts specifies an attachment when creating a message.
type CreateAttachmentOpts struct {
	// ID is the fake ID used for the attachment in the request.
	// If left as 0, ascending numbers will be used.
	// An actual [ID] will be generated in the response.
	ID          uint            `json:"id"`
	Filename    string          `json:"filename"`
	Title       string          `json:"title,omitempty"`
	Description string          `json:"description,omitempty"`
	Flags       AttachmentFlags `json:"flags,omitzero"`
	// Content is used to provide attachment data. It should not be nil.
	Content io.ReadCloser `json:"-"`
	// TODO: waveform?
}

// AllowedMentions specifies allowed mentions when creating or editing a message.
type AllowedMentions struct {
	Parse       []AllowedMentionsParse `json:"parse,omitzero"`
	Users       []ID                   `json:"users,omitzero"`
	Roles       []ID                   `json:"roles,omitzero"`
	RepliedUser *bool                  `json:"replied_user,omitempty"`
}

// AllowedMentionsNone is an [AllowedMentions] value which disables all mentions.
var AllowedMentionsNone = func() AllowedMentions {
	f := false
	return AllowedMentions{
		Parse:       []AllowedMentionsParse{},
		RepliedUser: &f,
	}
}()

type AllowedMentionsParse string

const (
	AllowedMentionsParseUsers    AllowedMentionsParse = "users"
	AllowedMentionsParseRoles    AllowedMentionsParse = "roles"
	AllowedMentionsParseEveryone AllowedMentionsParse = "everyone"
)

// MessageReferenceOpts specifies a message reference (reply or forward) when sending or editing a message.
type MessageReferenceOpts struct {
	MessageID ID                   `json:"message_id"`
	ChannelID ID                   `json:"channel_id,omitzero"`
	GuildID   ID                   `json:"guild_id,omitzero"`
	Type      MessageReferenceType `json:"type"`
}

func (r *REST) CreateMessage(ctx context.Context, channelID ID, opts CreateMessageOpts) (Message, error) {
	if opts.AllowedMentions == nil {
		opts.AllowedMentions = r.DefaultAllowedMentions
	}

	var resp Message
	err := r.RequestJSON(ctx, RESTRequest{
		Method:  "POST",
		Path:    fmt.Sprintf("/v1/channels/%d/messages", channelID),
		Bucket:  fmt.Sprintf("channel:message:create:%d", channelID),
		Payload: opts,
		Form:    createAttachmentOptsToForm(opts.Attachments),
	}, &resp)
	if err != nil {
		return Message{}, err
	}

	cacheMessage(&resp, r.Cache)
	return resp, nil
}

func createAttachmentOptsToForm(attachments []CreateAttachmentOpts) []RESTFormField {
	if len(attachments) == 0 {
		return nil
	}

	result := make([]RESTFormField, 0, len(attachments))

	var id uint
	for i := range attachments {
		attachment := &attachments[i]
		if attachment.ID == 0 {
			id++
			attachment.ID = id
		}

		result = append(result, RESTFormField{
			FieldName: fmt.Sprintf("files[%d]", id),
			FileName:  "-",
			Content:   attachment.Content,
		})
	}

	return result
}

// EditMessageOpts specifies message fields to edit.
// A field being left as nil indicates to keep it the same.
type EditMessageOpts struct {
	Content         *string              `json:"content,omitempty"`
	Embeds          []EmbedOpts          `json:"embeds,omitzero"`
	AllowedMentions *AllowedMentions     `json:"allowed_mentions,omitempty"`
	Attachments     []EditAttachmentOpts `json:"attachments,omitzero"`
	Flags           *MessageFlags        `json:"flags,omitempty"`
}

// EditAttachmentOpts specifies a possibly preexisting attachment when editing a message.
type EditAttachmentOpts struct {
	// ID is the ID of an existing attachment to keep or a fake ID for a new attachment.
	// If left as 0 ascending numbers will be be used in the request - you probably want to do this for new attachments.
	// An actual [ID] will be generated for new attachments in the response.
	ID       ID     `json:"id"`
	Filename string `json:"filename"`
	// Content is used to provide attachment data. It should be nil for existing attachments but not for new ones.
	Content io.ReadCloser `json:"-"`
}

func (r *REST) EditMessage(ctx context.Context, channelID ID, msgID ID, opts EditMessageOpts) (Message, error) {
	if opts.AllowedMentions == nil {
		opts.AllowedMentions = r.DefaultAllowedMentions
	}

	var files []RESTFormField
	if len(opts.Attachments) != 0 {
		files = make([]RESTFormField, 0, len(opts.Attachments))

		var id ID
		for i := range opts.Attachments {
			attachment := &opts.Attachments[i]
			if attachment.ID == 0 {
				id++
				attachment.ID = id
			}

			if attachment.Content != nil {
				files = append(files, RESTFormField{
					FieldName: fmt.Sprintf("files[%d]", id),
					FileName:  "-",
					Content:   attachment.Content,
				})
			}
		}
	}

	var resp Message
	err := r.RequestJSON(ctx, RESTRequest{
		Method:  "PATCH",
		Path:    fmt.Sprintf("/v1/channels/%d/messages/%d", channelID, msgID),
		Bucket:  fmt.Sprintf("channel:message:update:%d", channelID),
		Payload: opts,
		Form:    files,
	}, &resp)
	if err != nil {
		return Message{}, err
	}

	cacheMessage(&resp, r.Cache)
	return resp, nil

}

func (r *REST) DeleteMessage(ctx context.Context, channelID ID, msgID ID) error {
	return r.RequestNoContent(ctx, RESTRequest{
		Method: "DELETE",
		Path:   fmt.Sprintf("/v1/channels/%d/messages/%d", channelID, msgID),
		Bucket: fmt.Sprintf("channel:message:delete:%d", channelID),
	})
}

func (r *REST) BulkDeleteMessages(ctx context.Context, channelID ID, messageIDs []ID) error {
	var payload struct {
		MessageIDs []ID `json:"message_ids"`
	}
	payload.MessageIDs = messageIDs

	return r.RequestNoContent(ctx, RESTRequest{
		Method:  "POST",
		Path:    fmt.Sprintf("/v1/channels/%d/messages/bulk-delete", channelID),
		Payload: payload,
		Bucket:  fmt.Sprintf("channel:message:bulk_delete:%d", channelID),
	})
}

func (r *REST) StartTyping(ctx context.Context, channelID ID) error {
	return r.RequestNoContent(ctx, RESTRequest{
		Method: "POST",
		Path:   fmt.Sprintf("/v1/channels/%d/typing", channelID),
		Bucket: fmt.Sprintf("channel:typing:%d", channelID),
	})
}

// CreateReaction adds a reaction to the specified message with a custom or unicode emoji.
// A custom emoji should be formatted as name:id.
func (r *REST) CreateReaction(ctx context.Context, channelID ID, messageID ID, emoji string) error {
	return r.RequestNoContent(ctx, RESTRequest{
		Method: "PUT",
		Path:   fmt.Sprintf("/v1/channels/%d/messages/%d/reactions/%s/@me", channelID, messageID, url.PathEscape(emoji)),
		Bucket: fmt.Sprintf("channel:reactions:%d", channelID),
	})
}

func (r *REST) RemoveReaction(ctx context.Context, channelID ID, messageID ID, emoji string, userID ID) error {
	return r.RequestNoContent(ctx, RESTRequest{
		Method: "DELETE",
		Path:   fmt.Sprintf("/v1/channels/%d/messages/%d/reactions/%s/%d", channelID, messageID, url.PathEscape(emoji), userID),
		Bucket: fmt.Sprintf("channel:reactions:%d", channelID),
	})
}

func (r *REST) RemoveOwnReaction(ctx context.Context, channelID ID, messageID ID, emoji string) error {
	return r.RequestNoContent(ctx, RESTRequest{
		Method: "DELETE",
		Path:   fmt.Sprintf("/v1/channels/%d/messages/%d/reactions/%s/@me", channelID, messageID, url.PathEscape(emoji)),
		Bucket: fmt.Sprintf("channel:reactions:%d", channelID),
	})
}

func (r *REST) RemoveEmojiReactions(ctx context.Context, channelID ID, messageID ID, emoji string) error {
	return r.RequestNoContent(ctx, RESTRequest{
		Method: "DELETE",
		Path:   fmt.Sprintf("/v1/channels/%d/messages/%d/reactions/%s", channelID, messageID, url.PathEscape(emoji)),
		Bucket: fmt.Sprintf("channel:reactions:%d", channelID),
	})
}

func (r *REST) RemoveAllReactions(ctx context.Context, channelID ID, messageID ID) error {
	return r.RequestNoContent(ctx, RESTRequest{
		Method: "DELETE",
		Path:   fmt.Sprintf("/v1/channels/%d/messages/%d/reactions", channelID, messageID),
		Bucket: fmt.Sprintf("channel:reactions:%d", channelID),
	})
}

type CreateThreadOpts struct {
	Name            string      `json:"name"`
	Type            ChannelType `json:"type"`
	AutoArchiveMins *int        `json:"auto_archive_duration,omitempty"`
	RateLimitSecs   *int        `json:"rate_limit_per_user,omitempty"`
	Invitable       *bool       `json:"invitable,omitempty"`
}

// CreateThread creates a thread for a text or announcement channel.
func (r *REST) CreateThread(ctx context.Context, channelID ID, opts CreateThreadOpts) (Channel, error) {
	var resp Channel
	err := r.RequestJSON(ctx, RESTRequest{
		Method:  "POST",
		Path:    fmt.Sprintf("/v1/channels/%d/threads", channelID),
		Bucket:  fmt.Sprintf("channel:thread:create:%d", channelID),
		Payload: opts,
	}, &resp)
	if err != nil {
		return Channel{}, err
	}

	cacheChannel(&resp, r.Cache)
	return resp, nil
}

// CreateThreadFromMessage creates a thread for a text or announcement channel from an existing message.
func (r *REST) CreateThreadFromMessage(ctx context.Context, channelID ID, messageID ID, opts CreateThreadOpts) (Channel, error) {
	var resp Channel
	err := r.RequestJSON(ctx, RESTRequest{
		Method:  "POST",
		Path:    fmt.Sprintf("/v1/channels/%d/messages/%d/threads", channelID, messageID),
		Bucket:  fmt.Sprintf("channel:thread:create:%d", channelID),
		Payload: opts,
	}, &resp)
	if err != nil {
		return Channel{}, err
	}

	cacheChannel(&resp, r.Cache)
	return resp, nil
}

type CreateForumPostOpts struct {
	Name            string            `json:"name"`
	Message         CreateMessageOpts `json:"message"`
	AppliedTags     []ID              `json:"applied_tags,omitempty"`
	AutoArchiveMins *int              `json:"auto_archive_duration,omitempty"`
	RateLimitSecs   *int              `json:"rate_limit_per_user,omitempty"`
	Invitable       *bool             `json:"invitable,omitempty"`
}

func (r *REST) CreateForumPost(ctx context.Context, channelID ID, opts CreateForumPostOpts) (Channel, error) {
	var resp Channel
	err := r.RequestJSON(ctx, RESTRequest{
		Method:  "POST",
		Path:    fmt.Sprintf("/v1/channels/%d/threads", channelID),
		Bucket:  fmt.Sprintf("channel:thread:create:%d", channelID),
		Payload: opts,
	}, &resp)
	if err != nil {
		return Channel{}, err
	}

	cacheChannel(&resp, r.Cache)
	return resp, nil
}

type UpdateThreadOpts struct {
	Name            *string       `json:"name,omitempty"`
	Archived        *bool         `json:"archived,omitempty"`
	AutoArchiveMins *int          `json:"auto_archive_duration,omitempty"`
	Locked          *bool         `json:"locked,omitempty"`
	RateLimitSecs   *int          `json:"rate_limit_per_user,omitempty"`
	Flags           *ChannelFlags `json:"flags,omitempty"`
	AppliedTags     []ID          `json:"applied_tags,omitzero"`
	Invitable       *bool         `json:"invitable,omitzero"`
}

func (r *REST) UpdateThread(ctx context.Context, channelID ID, opts UpdateThreadOpts) (Channel, error) {
	var resp Channel
	err := r.RequestJSON(ctx, RESTRequest{
		Method:  "PATCH",
		Path:    fmt.Sprintf("/v1/channels/%d", channelID),
		Bucket:  fmt.Sprintf("channel:update:%d", channelID),
		Payload: opts,
	}, &resp)
	if err != nil {
		return Channel{}, err
	}

	cacheChannel(&resp, r.Cache)
	return resp, nil
}

func (r *REST) GetThreadMember(ctx context.Context, channelID ID, userID ID) (ThreadMember, error) {
	var resp ThreadMember
	err := r.RequestJSON(ctx, RESTRequest{
		Method: "GET",
		Path:   fmt.Sprintf("/v1/channels/%d/thread-members/%d", channelID, userID),
		Bucket: fmt.Sprintf("channel:thread:member:get:%d", channelID),
	}, &resp)
	if err != nil {
		return ThreadMember{}, err
	}

	if r.Cache != nil {
		if thread, ok := r.Cache.Thread(channelID); ok {
			thread.Members.Set(userID, resp)
		}
	}

	return resp, nil
}

type GetThreadMembersOpts struct {
	WithMember bool
	After      ID
	Limit      int
}

func (r *REST) GetThreadMembers(ctx context.Context, channelID ID, opts GetThreadMembersOpts) ([]ThreadMember, error) {
	query := url.Values{}
	if opts.WithMember {
		query.Set("with_member", "true")
	}
	if opts.After != 0 {
		query.Set("after", fmt.Sprint(opts.After))
	}

	var resp []ThreadMember
	err := r.RequestJSON(ctx, RESTRequest{
		Method: "GET",
		Path:   fmt.Sprintf("/v1/channels/%d/thread-members", channelID),
		Query:  query.Encode(),
		Bucket: fmt.Sprintf("channel:thread:members:list:%d", channelID),
	}, &resp)
	if err != nil {
		return nil, err
	}

	if r.Cache != nil {
		if thread, ok := r.Cache.Thread(channelID); ok {
			for _, member := range resp {
				thread.Members.Set(member.ID, member)
			}
		}
	}

	return resp, nil

}

func (r *REST) RemoveThreadMember(ctx context.Context, channelID ID, userID ID) error {
	return r.RequestNoContent(ctx, RESTRequest{
		Method: "DELETE",
		Path:   fmt.Sprintf("/v1/channels/%d/thread-members/%d", userID),
	})
}
