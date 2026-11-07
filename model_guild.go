package flo

import (
	"context"
	"fmt"
	"strconv"
	"time"
)

//go:generate stringer -type=GuildSplashCardAlignment,GuildVerifLevel,GuildMFALevel,GuildNSFWLevel,GuildExplicitContentFilter -output=model_guild_string.go

type Guild struct {
	ID                       ID                         `json:"id"`
	Name                     string                     `json:"name"`
	Icon                     *string                    `json:"icon"`
	Banner                   *string                    `json:"banner"`
	BannerWidth              *int                       `json:"banner_width"`
	BannerHeight             *int                       `json:"banner_height"`
	Splash                   *string                    `json:"splash"`
	SplashWidth              *int                       `json:"splash_width"`
	SplashHeight             *int                       `json:"splash_height"`
	SplashCardAlignment      GuildSplashCardAlignment   `json:"splash_card_alignment"`
	EmbedSplash              *string                    `json:"embed_splash"`
	EmbedSplashWidth         *int                       `json:"embed_splash_width"`
	EmbedSplashHeight        *int                       `json:"embed_splash_height"`
	VanityURLCode            *string                    `json:"vanity_url_code"`
	OwnerID                  ID                         `json:"owner_id"`
	SystemChannelID          *ID                        `json:"system_channel_id"`
	SystemChannelFlags       GuildSystemChannelFlags    `json:"system_channel_flags"`
	RulesChannelID           *ID                        `json:"rules_channel_id"`
	AFKChannelID             *ID                        `json:"afk_channel_id"`
	AFKTimeoutSecs           int                        `json:"afk_timeout"`
	Features                 []GuildFeature             `json:"features"`
	VerifLevel               GuildVerifLevel            `json:"verification_level"`
	MFALevel                 GuildMFALevel              `json:"mfa_level"`
	NSFWLevel                GuildNSFWLevel             `json:"nsfw_level"`
	ExplicitContentFilter    GuildExplicitContentFilter `json:"explicit_content_filter"`
	DefaultMessageNotifs     UserNotifSettings          `json:"default_message_notifications"`
	DisabledOperations       GuildOperations            `json:"disabled_operations"`
	MessageHistoryCutoff     *time.Time                 `json:"message_history_cutoff"`
	MemberCount              *int                       `json:"member_count"`
	OnlineCount              *int                       `json:"online_count"`
	ApproximateMemberCount   *int                       `json:"approximate_member_count"`
	ApproximatePresenceCount *int                       `json:"approximate_presence_count"`

	// Channels is the known channels of the guild.
	// If the guild is cached, they will be automatically updated.
	Channels *Collection[Channel] `json:"-"`
	// Threads is the known threads of the guild.
	// If the guild is cached, they will be automatically updated.
	Threads *Collection[Channel] `json:"-"`
	// Roles is the known roles of the guild.
	// If the guild is cached, they will be automatically updated.
	Roles *Collection[Role] `json:"-"`
	// Members is the known members of the guild.
	// If the guild is cached, they will be automatically updated.
	Members *Collection[Member] `json:"-"`
	// Emojis is the known emojis of the guild.
	// If the guild is cached, they will be automatically updated.
	Emojis *Collection[GuildEmoji] `json:"-"`
	// Stickers is the known stickers of the guild.
	// If the guild is cached, they will be automatically updated.
	Stickers *Collection[GuildSticker] `json:"-"`
}

func (g *Guild) CreatedAt() time.Time {
	return g.ID.CreatedAt()
}

// ResolvePerms resolves the permissions from the roles which are available in [Guild.Roles].
// If a Role is not available, it will be ignored.
func (g *Guild) ResolvePerms(member Member) Perms {
	if member.ID() == g.OwnerID {
		return PermsAll
	}

	var result Perms
	for _, roleID := range member.Roles {
		role, ok := g.Roles.Get(roleID)
		if !ok {
			continue
		}

		if role.Perms.Has(PermAdministrator) {
			return PermsAll
		}

		result = result.Union(role.Perms)
	}

	return result
}

// ResolvePermsInChannel resolves permissions of a member for a channel in this guild.
// Perms{}, false is returned if the channel is from outside this guild.
func (g *Guild) ResolvePermsInChannel(member Member, channel Channel) (Perms, bool) {
	if channel.GuildID == nil || *channel.GuildID != g.ID {
		return Perms{}, false
	}

	result := g.ResolvePerms(member)
	if result.Has(PermAdministrator) {
		return result, true
	}

	if everyonePerms, ok := channel.RoleOverwrite(g.ID); ok {
		result = result.Difference(everyonePerms.Deny)
		result = result.Union(everyonePerms.Allow)
	}

	var roleAllow Perms
	var roleDeny Perms
	for _, roleID := range member.Roles {
		rolePerms, ok := channel.RoleOverwrite(roleID)
		if !ok {
			continue
		}

		roleAllow = roleAllow.Union(rolePerms.Allow)
		roleDeny = roleDeny.Union(rolePerms.Deny)
	}

	result = result.Difference(roleDeny)
	result = result.Union(roleAllow)

	if memberPerms, ok := channel.MemberOverwrite(member.ID()); ok {
		result = result.Difference(memberPerms.Deny)
		result = result.Union(memberPerms.Allow)
	}

	return result, true
}

func (g *Guild) Update(ctx context.Context, rest *REST, opts UpdateGuildOpts) error {
	guild, err := rest.UpdateGuild(ctx, g.ID, opts)
	if err != nil {
		return err
	}

	*g = guild
	return nil
}

func (g *Guild) ChannelOrThread(id ID) (Channel, bool) {
	if channel, ok := g.Channels.Get(id); ok {
		return channel, ok
	}
	if thread, ok := g.Threads.Get(id); ok {
		return thread, ok
	}
	return Channel{}, false
}

func (g *Guild) CreateChannel(ctx context.Context, rest *REST, opts CreateGuildChannelOpts) (Channel, error) {
	return rest.CreateGuildChannel(ctx, g.ID, opts)
}

func (g *Guild) GetRole(ctx context.Context, rest *REST, roleID ID) (Role, error) {
	return rest.GetRole(ctx, g.ID, roleID)
}

func (g *Guild) CreateRole(ctx context.Context, rest *REST, opts CreateRoleOpts) (Role, error) {
	return rest.CreateRole(ctx, g.ID, opts)
}

func (g *Guild) UpdateRole(ctx context.Context, rest *REST, roleID ID, opts UpdateRoleOpts) (Role, error) {
	return rest.UpdateRole(ctx, g.ID, roleID, opts)
}

func (g *Guild) DeleteRole(ctx context.Context, rest *REST, roleID ID) error {
	return rest.DeleteRole(ctx, g.ID, roleID)
}

func (g *Guild) GetMember(ctx context.Context, rest *REST, userID ID) (Member, error) {
	return rest.GetMember(ctx, g.ID, userID)
}

func (g *Guild) GetCurrentMember(ctx context.Context, rest *REST) (Member, error) {
	return rest.GetCurrentMember(ctx, g.ID)
}

func (g *Guild) GetMembers(ctx context.Context, rest *REST, opts GetMembersOpts) ([]Member, error) {
	return rest.GetMembers(ctx, g.ID, opts)
}

func (g *Guild) UpdateMember(ctx context.Context, rest *REST, userID ID, opts UpdateMemberOpts) (Member, error) {
	return rest.UpdateMember(ctx, g.ID, userID, opts)
}

func (g *Guild) UpdateCurrentMember(ctx context.Context, rest *REST, opts UpdateCurrentMemberOpts) (Member, error) {
	return rest.UpdateCurrentMember(ctx, g.ID, opts)
}

func (g *Guild) AddMemberRole(ctx context.Context, rest *REST, userID ID, roleID ID) error {
	return rest.AddMemberRole(ctx, g.ID, userID, roleID)
}

func (g *Guild) AddMemberRoleWithReason(ctx context.Context, rest *REST, userID ID, roleID ID, reason string) error {
	return rest.AddMemberRoleWithReason(ctx, g.ID, userID, roleID, reason)
}

func (g *Guild) RemoveMemberRole(ctx context.Context, rest *REST, userID ID, roleID ID) error {
	return rest.RemoveMemberRole(ctx, g.ID, userID, roleID)
}

func (g *Guild) RemoveMemberRoleWithReason(ctx context.Context, rest *REST, userID ID, roleID ID, reason string) error {
	return rest.RemoveMemberRoleWithReason(ctx, g.ID, userID, roleID, reason)
}

func (g *Guild) RemoveMember(ctx context.Context, rest *REST, userID ID) error {
	return rest.RemoveMember(ctx, g.ID, userID)
}

func (g *Guild) RemoveMemberWithReason(ctx context.Context, rest *REST, userID ID, reason string) error {
	return rest.RemoveMemberWithReason(ctx, g.ID, userID, reason)
}

func (g *Guild) GetBans(ctx context.Context, rest *REST) ([]GuildBan, error) {
	return rest.GetGuildBans(ctx, g.ID)
}

func (g *Guild) CreateBan(ctx context.Context, rest *REST, userID ID, opts CreateGuildBanOpts) error {
	return rest.CreateGuildBan(ctx, g.ID, userID, opts)
}

func (g *Guild) RemoveBan(ctx context.Context, rest *REST, userID ID) error {
	return rest.RemoveGuildBan(ctx, g.ID, userID)
}

func (g *Guild) RemoveBanWithReason(ctx context.Context, rest *REST, userID ID, reason string) error {
	return rest.RemoveGuildBanWithReason(ctx, g.ID, userID, reason)
}

func (g *Guild) Leave(ctx context.Context, rest *REST) error {
	return rest.LeaveGuild(ctx, g.ID)
}

func (g *Guild) GetEmoji(ctx context.Context, rest *REST, emojiID ID) (GuildEmoji, error) {
	return rest.GetGuildEmoji(ctx, g.ID, emojiID)
}

func (g *Guild) CreateEmoji(ctx context.Context, rest *REST, opts CreateGuildEmojiOpts) (GuildEmoji, error) {
	return rest.CreateGuildEmoji(ctx, g.ID, opts)
}

func (g *Guild) UpdateEmoji(ctx context.Context, rest *REST, emojiID ID, opts UpdateGuildEmojiOpts) (GuildEmoji, error) {
	return rest.UpdateGuildEmoji(ctx, g.ID, emojiID, opts)
}

func (g *Guild) DeleteEmoji(ctx context.Context, rest *REST, emojiID ID) error {
	return rest.DeleteGuildEmoji(ctx, g.ID, emojiID)
}

func (g *Guild) GetSticker(ctx context.Context, rest *REST, stickerID ID) (GuildSticker, error) {
	return rest.GetGuildSticker(ctx, g.ID, stickerID)
}

func (g *Guild) CreateSticker(ctx context.Context, rest *REST, opts CreateGuildStickerOpts) (GuildSticker, error) {
	return rest.CreateGuildSticker(ctx, g.ID, opts)
}

func (g *Guild) UpdateSticker(ctx context.Context, rest *REST, stickerID ID, opts UpdateGuildStickerOpts) (GuildSticker, error) {
	return rest.UpdateGuildSticker(ctx, g.ID, stickerID, opts)
}

func (g *Guild) DeleteSticker(ctx context.Context, rest *REST, stickerID ID) error {
	return rest.DeleteGuildSticker(ctx, g.ID, stickerID)
}

func (g *Guild) GetWebhooks(ctx context.Context, rest *REST) ([]Webhook, error) {
	return rest.GetGuildWebhooks(ctx, g.ID)
}

func (g *Guild) updateProperties(guild *Guild) {
	oldChannels := g.Channels
	oldRoles := g.Roles
	oldMember := g.Members
	oldEmojis := g.Emojis
	oldStickers := g.Stickers

	*g = *guild

	g.Channels = oldChannels
	g.Roles = oldRoles
	g.Members = oldMember
	g.Emojis = oldEmojis
	g.Stickers = oldStickers
}

type GuildSplashCardAlignment uint

const (
	GuildSplashCardAlignCenter GuildSplashCardAlignment = 0
	GuildSplashCardAlignLeft   GuildSplashCardAlignment = 1
	GuildSplashCardAlignRight  GuildSplashCardAlignment = 2
)

type GuildSystemChannelFlags uint

const (
	SystemChannelFlagSupressJoinNotifications GuildSystemChannelFlags = 1 << 0
)

type GuildFeature string

const (
	GuildFeatureAnimatedIcon                   GuildFeature = "ANIMATED_ICON"
	GuildFeatureAnimatedBanner                 GuildFeature = "ANIMATED_BANNER"
	GuildFeatureBanner                         GuildFeature = "BANNER"
	GuildFeatureDetachedBanner                 GuildFeature = "DETACHED_BANNER"
	GuildFeatureInviteSplash                   GuildFeature = "INVITE_SPLASH"
	GuildFeatureInvitesDisabled                GuildFeature = "INVITES_DISABLED"
	GuildFeatureTextChannelFlexibleNames       GuildFeature = "TEXT_CHANNEL_FLEXIBLE_NAMES"
	GuildFeatureMoreEmoji                      GuildFeature = "MORE_EMOJI"
	GuildFeatureMoreStickers                   GuildFeature = "MORE_STICKERS"
	GuildFeatureUnlimitedEmoji                 GuildFeature = "UNLIMITED_EMOJI"
	GuildFeatureUnlimitedStickers              GuildFeature = "UNLIMITED_STICKERS"
	GuildFeatureExpressionPurgeAllowed         GuildFeature = "EXPRESSION_PURGE_ALLOWED"
	GuildFeatureVanityURL                      GuildFeature = "VANITY_URL"
	GuildFeatureDiscoverable                   GuildFeature = "DISCOVERABLE"
	GuildFeaturePartnered                      GuildFeature = "PARTNERED"
	GuildFeatureVerified                       GuildFeature = "VERIFIED"
	GuildFeatureVIPVoice                       GuildFeature = "VIP_VOICE"
	GuildFeatureUnavailableForEveryone         GuildFeature = "UNAVAILABLE_FOR_EVERYONE"
	GuildFeatureUnavailableForEveryoneButStaff GuildFeature = "UNAVAILABLE_FOR_EVERYONE_BUT_STAFF"
	GuildFeatureVisionary                      GuildFeature = "VISIONARY"
	GuildFeatureOperator                       GuildFeature = "OPERATOR"
	GuildFeatureLargeGuildOverride             GuildFeature = "LARGE_GUILD_OVERRIDE"
	GuildFeatureVeryLargeGuild                 GuildFeature = "VERY_LARGE_GUILD"
)

type GuildVerifLevel uint

const (
	GuildVerifLevelNone      GuildVerifLevel = 0
	GuildVerifLevelLow       GuildVerifLevel = 1
	GuildVerifLevelMedium    GuildVerifLevel = 2
	GuildVerifLevelHigh      GuildVerifLevel = 3
	GuildVerifLevelVeryHeigh GuildVerifLevel = 4
)

type GuildMFALevel uint

const (
	GuildMFALevelNone     GuildMFALevel = 0
	GuildMFALevelElevated GuildMFALevel = 1
)

type GuildNSFWLevel uint

const (
	GuildNSFWLevelDefault       GuildNSFWLevel = 0
	GuildNSFWLevelExplicit      GuildNSFWLevel = 1
	GuildNSFWLevelSafe          GuildNSFWLevel = 2
	GuildNSFWLevelAgeRestricted GuildNSFWLevel = 3
)

type GuildExplicitContentFilter uint

const (
	GuildExplicitContentFilterDisabled            GuildExplicitContentFilter = 0
	GuildExplicitContentFilterMembersWithoutRoles GuildExplicitContentFilter = 1
	GuildExplicitContentFilterAllMembers          GuildExplicitContentFilter = 2
)

type GuildOperations uint

const (
	GuildOperationPushNotifications GuildOperations = 1 << 0
	GuildOperationEveryoneMentions  GuildOperations = 1 << 1
	GuildOperationTypingEvents      GuildOperations = 1 << 2
	GuildOperationInstantInvites    GuildOperations = 1 << 3
	GuildOperationSendMessage       GuildOperations = 1 << 4
	GuildOperationReactions         GuildOperations = 1 << 5
	GuildOperationMemberListUpdates GuildOperations = 1 << 6
)

type Role struct {
	ID            ID       `json:"id"`
	Name          string   `json:"name"`
	Color         ColorInt `json:"color"`
	Position      int      `json:"position"`
	HoistPosition *int     `json:"hoist_position"`
	Perms         Perms    `json:"permissions"`
	Hoist         bool     `json:"hoist"`
	Mentionable   bool     `json:"mentionable"`
	UnicodeEmoji  *string  `json:"unicode_emoji"`
}

func (r *Role) Mention() string {
	return fmt.Sprintf("<@&%d>", r.ID)
}

type Member struct {
	User              User               `json:"user"`
	Nick              *string            `json:"nick"`
	Avatar            *string            `json:"avatar"`
	Banner            *string            `json:"banner"`
	AccentColor       *ColorInt          `json:"accent_color"`
	Roles             []ID               `json:"roles"`
	JoinedAt          time.Time          `json:"joined_at"`
	Mute              bool               `json:"mute"`
	Deaf              bool               `json:"deaf"`
	CommDisabledUntil *time.Time         `json:"communication_disabled_until"`
	ProfileFlags      MemberProfileFlags `json:"profile_flags"`
	MentionPref       UserMentionPref    `json:"mention_flags"`
}

func (m *Member) ID() ID {
	return m.User.ID
}

func (m *Member) CreatedAt() time.Time {
	return m.User.CreatedAt()
}

func (m *Member) Mention() string {
	return m.User.Mention()
}

// DisplayName returns the member's rendered name in chat.
func (m *Member) DisplayName() string {
	if m.Nick != nil {
		return *m.Nick
	} else {
		return m.User.DisplayName()
	}
}

type MemberProfileFlags uint

const (
	MemberProfileFlagAvatarUnset MemberProfileFlags = 1 << 0
	MemberProfileFlagBannerUnset MemberProfileFlags = 1 << 1
)

// Perms respresents a set of member permissions.
// The zero value can be used to represent no permissions.
// The underlying uint64 cannot be accessed directly since more than 64 permissions may be available at some point.
type Perms struct {
	val uint64
}

var (
	PermCreateInstantInvite  = NewPermsBit(0)
	PermKickMembers          = NewPermsBit(1)
	PermBanMembers           = NewPermsBit(2)
	PermAdministrator        = NewPermsBit(3)
	PermManageChannels       = NewPermsBit(4)
	PermManageGuild          = NewPermsBit(5)
	PermAddReactions         = NewPermsBit(6)
	PermViewAuditLog         = NewPermsBit(7)
	PermPrioritySpeaker      = NewPermsBit(8)
	PermStream               = NewPermsBit(9)
	PermViewChannel          = NewPermsBit(10)
	PermSendMessages         = NewPermsBit(11)
	PermSendTTSMessages      = NewPermsBit(12)
	PermManageMessages       = NewPermsBit(13)
	PermEmbedLinks           = NewPermsBit(14)
	PermAttachFiles          = NewPermsBit(15)
	PermReadMessageHistory   = NewPermsBit(16)
	PermMentionEveryone      = NewPermsBit(17)
	PermUseExternalEmojis    = NewPermsBit(18)
	PermConnect              = NewPermsBit(20)
	PermSpeak                = NewPermsBit(21)
	PermMuteMembers          = NewPermsBit(22)
	PermDeafenMembers        = NewPermsBit(23)
	PermMoveMembers          = NewPermsBit(24)
	PermUseVAD               = NewPermsBit(25)
	PermChangeNickname       = NewPermsBit(26)
	PermManageNicknames      = NewPermsBit(27)
	PermManageRoles          = NewPermsBit(28)
	PermManageWebhooks       = NewPermsBit(29)
	PermManageExpressions    = NewPermsBit(30)
	PermManageThreads        = NewPermsBit(34)
	PermCreatePublicThreads  = NewPermsBit(35)
	PermCreatePrivateThreads = NewPermsBit(36)
	PermUseExternalStickers  = NewPermsBit(37)
	PermModerateMembers      = NewPermsBit(40)
	PermCreateExpressions    = NewPermsBit(43)
	PermPinMessages          = NewPermsBit(51)
	PermBypassSlowmode       = NewPermsBit(52)
	PermUpdateRTCRegion      = NewPermsBit(53)
	PermViewChannelMembers   = NewPermsBit(54)
	PermsAll                 = NewPerms(
		PermCreateInstantInvite,
		PermKickMembers,
		PermBanMembers,
		PermAdministrator,
		PermManageChannels,
		PermManageGuild,
		PermAddReactions,
		PermViewAuditLog,
		PermPrioritySpeaker,
		PermStream,
		PermViewChannel,
		PermSendMessages,
		PermSendTTSMessages,
		PermManageMessages,
		PermEmbedLinks,
		PermAttachFiles,
		PermReadMessageHistory,
		PermMentionEveryone,
		PermUseExternalEmojis,
		PermConnect,
		PermSpeak,
		PermMuteMembers,
		PermDeafenMembers,
		PermMoveMembers,
		PermUseVAD,
		PermChangeNickname,
		PermManageNicknames,
		PermManageRoles,
		PermManageWebhooks,
		PermManageExpressions,
		PermManageThreads,
		PermCreatePublicThreads,
		PermCreatePrivateThreads,
		PermUseExternalStickers,
		PermModerateMembers,
		PermCreateExpressions,
		PermPinMessages,
		PermBypassSlowmode,
		PermUpdateRTCRegion,
		PermViewChannelMembers,
	)
)

// NewPerms creates permissions as a combination of all provided permissions.
func NewPerms(p ...Perms) Perms {
	var result Perms

	for _, perms := range p {
		result = result.Union(perms)
	}

	return result
}

func NewPermsBit(bit uint) Perms {
	return Perms{1 << bit}
}

func PermsFromUint64(i uint64) Perms {
	return Perms{i}
}

// ToUint64 returns the lower 64 bits of the permissions.
func (p Perms) ToUint64() uint64 {
	return p.val
}

// Intersection returns the common permissions between p and p2.
func (p Perms) Intersection(p2 Perms) Perms {
	return Perms{p.val & p2.val}
}

// Union returns a combination of permissions between p and p2.
func (p Perms) Union(p2 Perms) Perms {
	return Perms{p.val | p2.val}
}

// Difference returns the set of permissions which are in p but not in p2.
func (p Perms) Difference(p2 Perms) Perms {
	return Perms{p.val & ^p2.val}
}

// Equal returns true if p and p2 represent the same set of permissions.
func (p Perms) Equal(p2 Perms) bool {
	return p.val == p2.val
}

// Has returns true if p contains all the perms in p2.
func (p Perms) Has(p2 ...Perms) bool {
	other := NewPerms(p2...)
	return p.Intersection(other).Equal(other)
}

// Set adds all of the permissions on p2 to p.
func (p *Perms) Set(p2 ...Perms) {
	*p = p.Union(NewPerms(p2...))
}

// Clear removes all of the permissions on p2 from p.
// If p2 is empty, p is fully cleared instead.
func (p *Perms) Clear(p2 ...Perms) {
	*p = p.Difference(NewPerms(p2...))
}

func (p Perms) String() string {
	return strconv.FormatUint(p.val, 10)
}

func (p Perms) MarshalJSON() ([]byte, error) {
	return fmt.Appendf(nil, `"%s"`, p), nil
}

func (p *Perms) UnmarshalJSON(data []byte) error {
	if len(data) < 2 || data[0] != '"' || data[len(data)-1] != '"' {
		return fmt.Errorf("expected JSON string")
	}

	unquoted := data[1 : len(data)-1]

	val, err := strconv.ParseUint(string(unquoted), 10, 64)
	if err != nil {
		return err
	}

	p.val = val
	return nil
}

// GuildEmoji represents a custom emoji in a guild.
type GuildEmoji struct {
	ID       ID     `json:"id"`
	Name     string `json:"name"`
	Animated bool   `json:"animated"`
	// User is the user who uploaded the emoji, which may not be available in all responses.
	User *User `json:"user"`
}

func (e *GuildEmoji) CreatedAt() time.Time {
	return e.ID.CreatedAt()
}

// Render creates a string that can be used to display the emoji in chat.
func (e *GuildEmoji) Render() string {
	if !e.Animated {
		return fmt.Sprintf("<:%s:%d>", e.Name, e.ID)
	} else {
		return fmt.Sprintf("<a:%s:%d>", e.Name, e.ID)
	}
}

// GuildSticker reperesents a custom sticker in a guild.
type GuildSticker struct {
	ID          ID       `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Animated    bool     `json:"animated"`
	// User is the user who uploaded the emoji, which may not be available in all responses.
	User *User `json:"user"`
}

// GuildBan represents a member ban in a guild.
type GuildBan struct {
	User        User       `json:"user"`
	Reason      string     `json:"reason"`
	ModeratorID ID         `json:"moderator_id"`
	BannedAt    time.Time  `json:"banned_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
}
