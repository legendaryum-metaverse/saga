package event

import "time"

type MicroserviceEvent string

type PayloadEvent interface {
	Type() MicroserviceEvent
}

const (
	TestImageEvent MicroserviceEvent = "test.image"
	TestMintEvent  MicroserviceEvent = "test.mint"

	// Audit events - track event lifecycle for monitoring and debugging.
	AuditPublishedEvent  MicroserviceEvent = "audit.published"
	AuditReceivedEvent   MicroserviceEvent = "audit.received"
	AuditProcessedEvent  MicroserviceEvent = "audit.processed"
	AuditDeadLetterEvent MicroserviceEvent = "audit.dead_letter"

	AuthBlockedUserEvent                                     MicroserviceEvent = "auth.blocked_user"
	AuthDeletedUserEvent                                     MicroserviceEvent = "auth.deleted_user"
	AuthLogoutUserEvent                                      MicroserviceEvent = "auth.logout_user"
	AuthNewUserEvent                                         MicroserviceEvent = "auth.new_user"
	AuthOperationCreatedEvent                                MicroserviceEvent = "auth.operation_created"
	AuthOperationSnapshotEvent                               MicroserviceEvent = "auth.operation_snapshot"
	LegendMissionsNewMissionCreatedEvent                     MicroserviceEvent = "legend_missions.new_mission_created"
	LegendMissionsOngoingMissionEvent                        MicroserviceEvent = "legend_missions.ongoing_mission"
	LegendMissionsMissionFinishedEvent                       MicroserviceEvent = "legend_missions.mission_finished"
	LegendMissionsMissionApprovedEvent                       MicroserviceEvent = "legend_missions.mission_approved"
	LegendMissionsMissionRejectedEvent                       MicroserviceEvent = "legend_missions.mission_rejected"
	LegendMissionsMissionActivatedEvent                      MicroserviceEvent = "legend_missions.mission_activated"
	LegendMissionsSendEmailCodeExchangeMissionCompletedEvent MicroserviceEvent = "legend_missions.send_email_code_exchange_mission_completed"
	LegendMissionsSendEmailGiftCardMissionCompletedEvent     MicroserviceEvent = "legend_missions.send_email_gift_card_mission_completed"
	LegendRankingsRankingsFinishedEvent                      MicroserviceEvent = "legend_rankings.rankings_finished"
	LegendRankingsBillableParticipantRecordedEvent           MicroserviceEvent = "legend_rankings.billable_participant_recorded"
	LegendRankingsNewRankingCreatedEvent                     MicroserviceEvent = "legend_rankings.new_ranking_created"
	LegendRankingsRankingSubmittedForReviewEvent             MicroserviceEvent = "legend_rankings.ranking_submitted_for_review"
	LegendRankingsRankingApprovedEvent                       MicroserviceEvent = "legend_rankings.ranking_approved"
	LegendRankingsRankingRejectedEvent                       MicroserviceEvent = "legend_rankings.ranking_rejected"
	LegendRankingsRankingActivatedEvent                      MicroserviceEvent = "legend_rankings.ranking_activated"
	LegendRankingsIntermediateRewardEvent                    MicroserviceEvent = "legend_rankings.intermediate_reward"
	LegendRankingsParticipationRewardEvent                   MicroserviceEvent = "legend_rankings.participation_reward"
	LegendShowcaseProductVirtualDeletedEvent                 MicroserviceEvent = "legend_showcase.product_virtual_deleted"
	LegendShowcaseUpdateAllowedMissionSubscriptionIdsEvent   MicroserviceEvent = "legend_showcase.update_allowed_mission_subscription_ids"
	LegendShowcaseUpdateAllowedRankingSubscriptionIdsEvent   MicroserviceEvent = "legend_showcase.update_allowed_ranking_subscription_ids"
	SocialBlockChatEvent                                     MicroserviceEvent = "social.block_chat"
	SocialNewUserEvent                                       MicroserviceEvent = "social.new_user"
	SocialUnblockChatEvent                                   MicroserviceEvent = "social.unblock_chat"
	SocialUpdatedUserEvent                                   MicroserviceEvent = "social.updated_user"
	SocialCountryCreatedEvent                                MicroserviceEvent = "social.country_created"
	SocialCountryUpdatedEvent                                MicroserviceEvent = "social.country_updated"
	SocialCountryDeletedEvent                                MicroserviceEvent = "social.country_deleted"

	// Billing events - Payment and subscription domain events (No Stripe leakage).
	BillingPaymentCreatedEvent       MicroserviceEvent = "billing.payment_created"
	BillingPaymentSucceededEvent     MicroserviceEvent = "billing.payment_succeeded"
	BillingPaymentFailedEvent        MicroserviceEvent = "billing.payment_failed"
	BillingPaymentRefundedEvent      MicroserviceEvent = "billing.payment_refunded"
	BillingInvoiceChargeCreatedEvent MicroserviceEvent = "billing.invoice_charge_created"
	BillingSubscriptionCreatedEvent  MicroserviceEvent = "billing.subscription_created"
	BillingSubscriptionUpdatedEvent  MicroserviceEvent = "billing.subscription_updated"
	BillingSubscriptionRenewedEvent  MicroserviceEvent = "billing.subscription_renewed"
	BillingSubscriptionCanceledEvent MicroserviceEvent = "billing.subscription_canceled"
	BillingSubscriptionExpiredEvent  MicroserviceEvent = "billing.subscription_expired"

	// Platform events - Level 1 entitlements (an operation pays SIPLEI).
	PlatformOperationFeaturesChangedEvent MicroserviceEvent = "platform.operation_features_changed"

	// Legend Events - Event and registration domain events.
	LegendEventsNewEventCreatedEvent      MicroserviceEvent = "legend_events.new_event_created"
	LegendEventsEventStartedEvent         MicroserviceEvent = "legend_events.event_started"
	LegendEventsEventEndedEvent           MicroserviceEvent = "legend_events.event_ended"
	LegendEventsPlayerRegisteredEvent     MicroserviceEvent = "legend_events.player_registered"
	LegendEventsPlayerJoinedWaitlistEvent MicroserviceEvent = "legend_events.player_joined_waitlist"
	LegendEventsScoreSubmittedEvent       MicroserviceEvent = "legend_events.score_submitted"
	LegendEventsEventsFinishedEvent       MicroserviceEvent = "legend_events.events_finished"
	LegendEventsIntermediateRewardEvent   MicroserviceEvent = "legend_events.intermediate_reward"
	LegendEventsParticipationRewardEvent  MicroserviceEvent = "legend_events.participation_reward"
)

func MicroserviceEventValues() []MicroserviceEvent {
	return []MicroserviceEvent{
		TestImageEvent,
		TestMintEvent,

		// Audit events
		AuditPublishedEvent,
		AuditReceivedEvent,
		AuditProcessedEvent,
		AuditDeadLetterEvent,

		AuthBlockedUserEvent,
		AuthDeletedUserEvent,
		AuthLogoutUserEvent,
		AuthNewUserEvent,
		AuthOperationCreatedEvent,
		AuthOperationSnapshotEvent,
		LegendMissionsNewMissionCreatedEvent,
		LegendMissionsOngoingMissionEvent,
		LegendMissionsMissionFinishedEvent,
		LegendMissionsMissionApprovedEvent,
		LegendMissionsMissionRejectedEvent,
		LegendMissionsSendEmailCodeExchangeMissionCompletedEvent,
		LegendMissionsMissionActivatedEvent,
		LegendMissionsSendEmailGiftCardMissionCompletedEvent,
		LegendRankingsRankingsFinishedEvent,
		LegendRankingsBillableParticipantRecordedEvent,
		LegendRankingsNewRankingCreatedEvent,
		LegendRankingsRankingSubmittedForReviewEvent,
		LegendRankingsRankingApprovedEvent,
		LegendRankingsRankingRejectedEvent,
		LegendRankingsRankingActivatedEvent,
		LegendRankingsIntermediateRewardEvent,
		LegendRankingsParticipationRewardEvent,
		LegendShowcaseProductVirtualDeletedEvent,
		LegendShowcaseUpdateAllowedMissionSubscriptionIdsEvent,
		LegendShowcaseUpdateAllowedRankingSubscriptionIdsEvent,
		SocialBlockChatEvent,
		SocialNewUserEvent,
		SocialUnblockChatEvent,
		SocialUpdatedUserEvent,
		SocialCountryCreatedEvent,
		SocialCountryUpdatedEvent,
		SocialCountryDeletedEvent,

		// Billing events
		BillingPaymentCreatedEvent,
		BillingPaymentSucceededEvent,
		BillingPaymentFailedEvent,
		BillingPaymentRefundedEvent,
		BillingInvoiceChargeCreatedEvent,
		BillingSubscriptionCreatedEvent,
		BillingSubscriptionUpdatedEvent,
		BillingSubscriptionRenewedEvent,
		BillingSubscriptionCanceledEvent,
		BillingSubscriptionExpiredEvent,

		// Platform events
		PlatformOperationFeaturesChangedEvent,

		// Legend Events
		LegendEventsNewEventCreatedEvent,
		LegendEventsEventStartedEvent,
		LegendEventsEventEndedEvent,
		LegendEventsPlayerRegisteredEvent,
		LegendEventsPlayerJoinedWaitlistEvent,
		LegendEventsScoreSubmittedEvent,
		LegendEventsEventsFinishedEvent,
		LegendEventsIntermediateRewardEvent,
		LegendEventsParticipationRewardEvent,
	}
}

// TestImagePayload is the payload for the test.image event.
type TestImagePayload struct {
	Image string `json:"image"`
}

func (TestImagePayload) Type() MicroserviceEvent {
	return TestImageEvent
}

// TestMintPayload is the payload for the test.mint event.
type TestMintPayload struct {
	Mint string `json:"mint"`
}

func (TestMintPayload) Type() MicroserviceEvent {
	return TestMintEvent
}

// AuthBlockedUserPayload is the payload for the auth.blocked_user event.
type AuthBlockedUserPayload struct {
	UserID               string `json:"userId"`
	BlockType            string `json:"blockType"`
	BlockReason          string `json:"blockReason,omitempty"`
	BlockExpirationHours int    `json:"blockExpirationHours,omitempty"`
}

func (AuthBlockedUserPayload) Type() MicroserviceEvent {
	return AuthBlockedUserEvent
}

// AuthDeletedUserPayload is the payload for the auth.deleted_user event.
type AuthDeletedUserPayload struct {
	UserID string `json:"userId"`
}

func (AuthDeletedUserPayload) Type() MicroserviceEvent {
	return AuthDeletedUserEvent
}

// AuthLogoutUserPayload is the payload for the auth.logout_user event.
type AuthLogoutUserPayload struct {
	UserID string `json:"userId"`
}

func (AuthLogoutUserPayload) Type() MicroserviceEvent {
	return AuthLogoutUserEvent
}

// AuthNewUserPayload is the payload for the auth.new_user event.
type AuthNewUserPayload struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	Username     string `json:"username"`
	Userlastname string `json:"userlastname"`
	CreatedAt    string `json:"createdAt,omitempty"`
}

func (AuthNewUserPayload) Type() MicroserviceEvent {
	return AuthNewUserEvent
}

// AuthOperationCreatedPayload is the payload for the auth.operation_created
// event. identity_mode is immutable once an operation exists (auth enforces
// this), so consumers only ever need this one, creation-time event to build a
// local {operation_id -> identity_mode} projection — there is no
// corresponding "updated" event for this field.
type AuthOperationCreatedPayload struct {
	OperationID  string `json:"operationId"`
	IdentityMode string `json:"identityMode"`
}

func (AuthOperationCreatedPayload) Type() MicroserviceEvent {
	return AuthOperationCreatedEvent
}

// AuthOperationSnapshotPayload is the payload for the auth.operation_snapshot
// event: the full current state of an operation, published on creation and on
// every update.
//
// It is a snapshot, not a diff, and applying it is idempotent: a consumer
// keeping a local operations catalog overwrites its row wholesale. UpdatedAt
// is what makes that safe under RabbitMQ redelivery and out-of-order arrival —
// a snapshot older than the row already stored is discarded.
//
// OrganizationSlug and ClientType belong to the organization, not the
// operation, and are denormalized here so a consumer does not need a second
// round trip to render or group by them.
//
// This event carries only what a cross-operation catalog needs. Fiscal and
// network identity (tax id, fiscal address, postal code, IP allowlist) stay
// out on purpose: this is broadcast to every subscribed microservice, and
// widening it would spread data that no consumer of this event needs.
type AuthOperationSnapshotPayload struct {
	OperationID      string `json:"operationId"`
	OrganizationID   string `json:"organizationId"`
	OrganizationSlug string `json:"organizationSlug"`
	ClientType       string `json:"clientType"`
	LegalName        string `json:"legalName"`
	CountryCode      string `json:"countryCode"`
	Currency         string `json:"currency"`
	IdentityMode     string `json:"identityMode"`
	Status           string `json:"status"`
	UpdatedAt        string `json:"updatedAt"`
}

func (AuthOperationSnapshotPayload) Type() MicroserviceEvent {
	return AuthOperationSnapshotEvent
}

// PlatformOperationFeaturesChangedPayload is the payload for the
// platform.operation_features_changed event.
//
// An invalidation signal, not a snapshot: a consumer refetches the effective
// feature set from legend-billing rather than trust a payload that could
// drift from the feature schema that lives there.
type PlatformOperationFeaturesChangedPayload struct {
	OperationID string `json:"operationId"`
}

func (PlatformOperationFeaturesChangedPayload) Type() MicroserviceEvent {
	return PlatformOperationFeaturesChangedEvent
}

// LegendMissionsNewMissionCreatedEventPayload is the payload for the legend_missions.new_mission_created.
type LegendMissionsNewMissionCreatedEventPayload struct {
	MissionID   int    `json:"missionId"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	AuthorEmail string `json:"authorEmail"`
	RewardKind  string `json:"rewardKind"`
	StartDate   string `json:"startDate"`
	EndDate     string `json:"endDate"`
}

func (LegendMissionsNewMissionCreatedEventPayload) Type() MicroserviceEvent {
	return LegendMissionsNewMissionCreatedEvent
}

// LegendMissionsMissionApprovedEventPayload is the payload for the legend_missions.mission_approved event.
type LegendMissionsMissionApprovedEventPayload struct {
	MissionID   int    `json:"missionId"`
	Title       string `json:"title"`
	AuthorEmail string `json:"authorEmail"`
	StartDate   string `json:"startDate"`
}

func (LegendMissionsMissionApprovedEventPayload) Type() MicroserviceEvent {
	return LegendMissionsMissionApprovedEvent
}

// LegendMissionsMissionRejectedEventPayload is the payload for the legend_missions.mission_rejected event.
type LegendMissionsMissionRejectedEventPayload struct {
	MissionID   int    `json:"missionId"`
	Title       string `json:"title"`
	AuthorEmail string `json:"authorEmail"`
	AdminNotes  string `json:"adminNotes"`
}

func (LegendMissionsMissionRejectedEventPayload) Type() MicroserviceEvent {
	return LegendMissionsMissionRejectedEvent
}

// LegendMissionsMissionActivatedEventPayload is the payload for the legend_missions.mission_activated event.
// Emitted by the finalize ticker when an approved mission reaches its start_date and becomes active.
// Consumed by legend-send-email to notify the mission author and admin team that the mission is now live.
type LegendMissionsMissionActivatedEventPayload struct {
	Title       string `json:"title"`
	Author      string `json:"author"`
	AuthorEmail string `json:"authorEmail"`
	StartDate   string `json:"startDate"`
	EndDate     string `json:"endDate"`
}

func (LegendMissionsMissionActivatedEventPayload) Type() MicroserviceEvent {
	return LegendMissionsMissionActivatedEvent
}

// LegendMissionsOngoingMissionEventPayload is the payload for the legend_missions.ongoing_mission.
// Used internally by legend-missions WebSocket flow: tracks a user actively playing a mission.
// The RedisKey encodes "{missionId}:{userId}" and is used to check/update player progress.
type LegendMissionsOngoingMissionEventPayload struct {
	RedisKey string `json:"redisKey"`
}

func (LegendMissionsOngoingMissionEventPayload) Type() MicroserviceEvent {
	return LegendMissionsOngoingMissionEvent
}

// MissionFinishedParticipant represents a participant in the mission finished event.
type MissionFinishedParticipant struct {
	UserID   *string `json:"userId,omitempty"`
	Email    *string `json:"email,omitempty"`
	Position *int    `json:"position,omitempty"`
}

// LegendMissionsMissionFinishedEventPayload is the payload for the legend_missions.mission_finished event.
// Emitted by the finalize ticker when an active mission reaches its end_date.
// Participants contains users who completed the mission (for final-report emails).
// Aggregate stat fields are optional — zero values mean not available.
type LegendMissionsMissionFinishedEventPayload struct {
	MissionTitle           string                       `json:"missionTitle"`
	Participants           []MissionFinishedParticipant `json:"participants"`
	Author                 string                       `json:"author,omitempty"`
	AuthorEmail            string                       `json:"authorEmail,omitempty"`
	TotalSeats             int                          `json:"totalSeats,omitempty"`
	RegisteredParticipants int                          `json:"registeredParticipants,omitempty"`
	RewardKind             string                       `json:"rewardKind,omitempty"`
	StartDate              string                       `json:"startDate,omitempty"`
	EndDate                string                       `json:"endDate,omitempty"`
}

func (LegendMissionsMissionFinishedEventPayload) Type() MicroserviceEvent {
	return LegendMissionsMissionFinishedEvent
}

type RankingWinners struct {
	UserID string `json:"userId"`
	Reward string `json:"reward"`
}

type CompletedRanking struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	AuthorEmail string `json:"authorEmail"`
	// End date converted to string
	EndsAt string `json:"endsAt"`
	// JSON stringified with each user's rewards
	Reward     string           `json:"reward"`
	RewardType string           `json:"rewardType"`
	Winners    []RankingWinners `json:"winners"`
	// Present only if reward_type is "Nft"
	NftBlockchainNetwork *string `json:"nftBlockchainNetwork,omitempty"`
	NftContractAddress   *string `json:"nftContractAddress,omitempty"`
	// Present only if reward_type is "Crypto"
	WalletCryptoAsset *string `json:"walletCryptoAsset,omitempty"`
	// Optional notification config (dynamic template data)
	NotificationConfig map[string]any `json:"notificationConfig,omitempty"`
}

// LegendMissionsSendEmailCodeExchangeMissionCompletedEventPayload is the payload for the legend_missions.send_email_code_exchange_mission_completed event.
type LegendMissionsSendEmailCodeExchangeMissionCompletedEventPayload struct {
	UserID             string `json:"userId"`
	MissionTitle       string `json:"missionTitle"`
	CodeValue          string `json:"codeValue"`
	CodeDescription    string `json:"codeDescription"`
	EcommerceRedeemUrl string `json:"ecommerceRedeemUrl,omitempty"`
	MapsRedeemUrl      string `json:"mapsRedeemUrl,omitempty"`
	TemplateName       string `json:"templateName,omitempty"`
}

func (LegendMissionsSendEmailCodeExchangeMissionCompletedEventPayload) Type() MicroserviceEvent {
	return LegendMissionsSendEmailCodeExchangeMissionCompletedEvent
}

// LegendMissionsSendEmailGiftCardMissionCompletedEventPayload is the payload for the legend_missions.send_email_gift_card_mission_completed event.
type LegendMissionsSendEmailGiftCardMissionCompletedEventPayload struct {
	UserID             string `json:"userId"`
	MissionTitle       string `json:"missionTitle"`
	Description        string `json:"description"`
	FileKey            string `json:"fileKey"`
	EcommerceRedeemUrl string `json:"ecommerceRedeemUrl,omitempty"`
	MapsRedeemUrl      string `json:"mapsRedeemUrl,omitempty"`
	TemplateName       string `json:"templateName,omitempty"`
}

func (LegendMissionsSendEmailGiftCardMissionCompletedEventPayload) Type() MicroserviceEvent {
	return LegendMissionsSendEmailGiftCardMissionCompletedEvent
}

// LegendRankingsRankingsFinishedEventPayload is the payload for the legend_rankings.rankings_finished.
type LegendRankingsRankingsFinishedEventPayload struct {
	CompletedRankings []CompletedRanking `json:"completedRankings"`
}

func (LegendRankingsRankingsFinishedEventPayload) Type() MicroserviceEvent {
	return LegendRankingsRankingsFinishedEvent
}

// LegendRankingsBillableParticipantRecordedEventPayload is the payload for
// legend_rankings.billable_participant_recorded — a distinct player's first
// participation in a ranking (the billable unit; the same player playing 50
// times counts once). Invalidation signal, not a snapshot: consumers
// re-fetch the count they need rather than trust a total baked into the
// event.
type LegendRankingsBillableParticipantRecordedEventPayload struct {
	OperationID string `json:"operationId"`
	SourceType  string `json:"sourceType"`
	SourceID    string `json:"sourceId"`
	// Needed so consumers can dedupe on (OperationID, SourceType, SourceID,
	// UserRef) - the same composite key billable_participants uses - and
	// stay correct under RabbitMQ redelivery instead of double-counting.
	UserRef    string `json:"userRef"`
	OccurredAt string `json:"occurredAt"`
}

func (LegendRankingsBillableParticipantRecordedEventPayload) Type() MicroserviceEvent {
	return LegendRankingsBillableParticipantRecordedEvent
}

// LegendRankingsNewRankingCreatedEventPayload is the payload for the legend_rankings.new_ranking_created event.
type LegendRankingsNewRankingCreatedEventPayload struct {
	Title                string              `json:"title"`
	Description          string              `json:"description"`
	AuthorEmail          string              `json:"authorEmail"`
	RewardType           string              `json:"rewardType"`
	StartAt              string              `json:"startAt"`
	EndsAt               string              `json:"endsAt"`
	NftBlockchainNetwork *string             `json:"nftBlockchainNetwork,omitempty"`
	NftContractAddress   *string             `json:"nftContractAddress,omitempty"`
	WalletCryptoAsset    *string             `json:"walletCryptoAsset,omitempty"`
	NotificationConfig   *NotificationConfig `json:"notificationConfig,omitempty"`
}

// NotificationConfig represents the notification configuration.
type NotificationConfig struct {
	CustomEmails *[]string `json:"customEmails,omitempty"`
	TemplateName string    `json:"templateName"`
}

func (LegendRankingsNewRankingCreatedEventPayload) Type() MicroserviceEvent {
	return LegendRankingsNewRankingCreatedEvent
}

type LegendRankingsRankingSubmittedForReviewEventPayload struct {
	RankingID   int    `json:"rankingId"`
	Title       string `json:"title"`
	AuthorEmail string `json:"authorEmail"`
	CreatedAt   string `json:"createdAt"`
}

func (LegendRankingsRankingSubmittedForReviewEventPayload) Type() MicroserviceEvent {
	return LegendRankingsRankingSubmittedForReviewEvent
}

type LegendRankingsRankingApprovedEventPayload struct {
	RankingID   int    `json:"rankingId"`
	Title       string `json:"title"`
	AuthorEmail string `json:"authorEmail"`
	StartAt     string `json:"startAt"`
}

func (LegendRankingsRankingApprovedEventPayload) Type() MicroserviceEvent {
	return LegendRankingsRankingApprovedEvent
}

type LegendRankingsRankingRejectedEventPayload struct {
	RankingID   int    `json:"rankingId"`
	Title       string `json:"title"`
	AuthorEmail string `json:"authorEmail"`
	Reasons     string `json:"reasons"`
}

func (LegendRankingsRankingRejectedEventPayload) Type() MicroserviceEvent {
	return LegendRankingsRankingRejectedEvent
}

type LegendRankingsRankingActivatedEventPayload struct {
	RankingID   int    `json:"rankingId"`
	Title       string `json:"title"`
	AuthorEmail string `json:"authorEmail"`
	StartAt     string `json:"startAt"`
}

func (LegendRankingsRankingActivatedEventPayload) Type() MicroserviceEvent {
	return LegendRankingsRankingActivatedEvent
}

// LegendRankingsIntermediateRewardEventPayload is the payload for the legend_rankings.intermediate_reward event.
type LegendRankingsIntermediateRewardEventPayload struct {
	UserID                 string                 `json:"userId"`
	RankingID              int                    `json:"rankingId"`
	IntermediateRewardType string                 `json:"intermediateRewardType"`
	RewardConfig           map[string]interface{} `json:"rewardConfig"`
	TemplateName           string                 `json:"templateName"`
	TemplateData           map[string]interface{} `json:"templateData"`
}

func (LegendRankingsIntermediateRewardEventPayload) Type() MicroserviceEvent {
	return LegendRankingsIntermediateRewardEvent
}

// LegendRankingsParticipationRewardEventPayload is the payload for the legend_rankings.participation_reward event.
type LegendRankingsParticipationRewardEventPayload struct {
	UserID                  string                 `json:"userId"`
	RankingID               int                    `json:"rankingId"`
	ParticipationRewardType string                 `json:"participationRewardType"`
	RewardConfig            map[string]interface{} `json:"rewardConfig"`
	TemplateName            string                 `json:"templateName"`
	TemplateData            map[string]interface{} `json:"templateData"`
}

func (LegendRankingsParticipationRewardEventPayload) Type() MicroserviceEvent {
	return LegendRankingsParticipationRewardEvent
}

// LegendShowcaseProductVirtualDeletedEventPayload is the payload for the legend_showcase.product_virtual_deleted event.
type LegendShowcaseProductVirtualDeletedEventPayload struct {
	ProductVirtualID   string `json:"productVirtualId"`
	ProductVirtualSlug string `json:"productVirtualSlug"`
}

func (LegendShowcaseProductVirtualDeletedEventPayload) Type() MicroserviceEvent {
	return LegendShowcaseProductVirtualDeletedEvent
}

// LegendShowcaseUpdateAllowedMissionSubscriptionIdsEventPayload is the payload for the legend_showcase.update_allowed_mission_subscription_ids.
type LegendShowcaseUpdateAllowedMissionSubscriptionIdsEventPayload struct {
	ProductVirtualSlug     string   `json:"productVirtualSlug"`
	AllowedSubscriptionIds []string `json:"allowedSubscriptionIds"`
}

func (LegendShowcaseUpdateAllowedMissionSubscriptionIdsEventPayload) Type() MicroserviceEvent {
	return LegendShowcaseUpdateAllowedMissionSubscriptionIdsEvent
}

// LegendShowcaseUpdateAllowedRankingSubscriptionIdsEventPayload is the payload for the legend_showcase.update_allowed_ranking_subscription_ids.
type LegendShowcaseUpdateAllowedRankingSubscriptionIdsEventPayload struct {
	ProductVirtualID       string   `json:"productVirtualId"`
	AllowedSubscriptionIds []string `json:"allowedSubscriptionIds"`
}

func (LegendShowcaseUpdateAllowedRankingSubscriptionIdsEventPayload) Type() MicroserviceEvent {
	return LegendShowcaseUpdateAllowedRankingSubscriptionIdsEvent
}

// SocialBlockChatPayload is the payload for the social.block_chat event.
type SocialBlockChatPayload struct {
	UserID        string `json:"userId"`
	UserToBlockID string `json:"userToBlockId"`
}

func (SocialBlockChatPayload) Type() MicroserviceEvent {
	return SocialBlockChatEvent
}

// Gender represents the possible genders a social user can have.
type Gender string

const (
	GenderMale      Gender = "MALE"
	GenderFemale    Gender = "FEMALE"
	GenderUndefined Gender = "UNDEFINED"
)

// UserLocation represents the geographical location of a user.
type UserLocation struct {
	Continent string `json:"continent" bson:"continent"`
	Country   string `json:"country" bson:"country"`
	Region    string `json:"region" bson:"region"`
	City      string `json:"city" bson:"city"`
}

// SocialMedia represents social media links as a map.
type SocialMedia map[string]string

// SocialUser represents the main user model.
type SocialUser struct {
	ID               string        `json:"_id" bson:"_id"`
	Username         string        `json:"username" bson:"username"`
	FirstName        *string       `json:"firstName,omitempty" bson:"firstName,omitempty"`
	LastName         *string       `json:"lastName,omitempty" bson:"lastName,omitempty"`
	Gender           Gender        `json:"gender" bson:"gender"`
	IsPublicProfile  bool          `json:"isPublicProfile,omitempty" bson:"isPublicProfile,omitempty"`
	Followers        []string      `json:"followers" bson:"followers"`
	Following        []string      `json:"following" bson:"following"`
	Email            string        `json:"email" bson:"email"`
	Birthday         *time.Time    `json:"birthday,omitempty" bson:"birthday,omitempty"`
	Location         *UserLocation `json:"location,omitempty" bson:"location,omitempty"`
	Avatar           *string       `json:"avatar,omitempty" bson:"avatar,omitempty"`
	AvatarScreenshot *string       `json:"avatarScreenshot,omitempty" bson:"avatarScreenshot,omitempty"`
	UserImage        *string       `json:"userImage,omitempty" bson:"userImage,omitempty"`
	GlbURL           *string       `json:"glbUrl,omitempty" bson:"glbUrl,omitempty"`
	Description      *string       `json:"description,omitempty" bson:"description,omitempty"`
	SocialMedia      *SocialMedia  `json:"socialMedia,omitempty" bson:"socialMedia,omitempty"`
	Preferences      []string      `json:"preferences" bson:"preferences"`
	BlockedUsers     []string      `json:"blockedUsers" bson:"blockedUsers"`
	RPMAvatarID      *string       `json:"rpmAvatarId,omitempty" bson:"rpmAvatarId,omitempty"`
	RPMUserID        *string       `json:"rpmUserId,omitempty" bson:"rpmUserId,omitempty"`
	PaidPriceID      *string       `json:"paidPriceId,omitempty" bson:"paidPriceId,omitempty"`
	CreatedAt        time.Time     `json:"createdAt" bson:"createdAt"`
}

// SocialNewUserPayload is the payload for the social.new_user event.
type SocialNewUserPayload struct {
	SocialUser SocialUser `json:"socialUser"`
}

func (SocialNewUserPayload) Type() MicroserviceEvent {
	return SocialNewUserEvent
}

// SocialUnblockChatPayload is the payload for the social.unblock_chat event.
type SocialUnblockChatPayload struct {
	UserID          string `json:"userId"`
	UserToUnblockID string `json:"userToUnblockId"`
}

func (SocialUnblockChatPayload) Type() MicroserviceEvent {
	return SocialUnblockChatEvent
}

// SocialUpdatedUserPayload is the payload for the social.updated_user event.
type SocialUpdatedUserPayload struct {
	SocialUser SocialUser `json:"socialUser"`
}

func (SocialUpdatedUserPayload) Type() MicroserviceEvent {
	return SocialUpdatedUserEvent
}

// SocialCountryCreatedPayload is the payload for the social.country_created event.
type SocialCountryCreatedPayload struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	IsEnabled bool   `json:"isEnabled"`
}

func (SocialCountryCreatedPayload) Type() MicroserviceEvent {
	return SocialCountryCreatedEvent
}

// SocialCountryUpdatedPayload is the payload for the social.country_updated event.
type SocialCountryUpdatedPayload struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	IsEnabled bool   `json:"isEnabled"`
}

func (SocialCountryUpdatedPayload) Type() MicroserviceEvent {
	return SocialCountryUpdatedEvent
}

// SocialCountryDeletedPayload is the payload for the social.country_deleted event.
type SocialCountryDeletedPayload struct {
	Code string `json:"code"`
}

func (SocialCountryDeletedPayload) Type() MicroserviceEvent {
	return SocialCountryDeletedEvent
}

// ********** AUDIT PAYLOADS ************** //

// AuditReceivedPayload is the payload for audit.received event - tracks when event is received before processing.
type AuditReceivedPayload struct {
	// The microservice that published the original event
	PublisherMicroservice string `json:"publisher_microservice"`
	// The microservice that received the event
	ReceiverMicroservice string `json:"receiver_microservice"`
	// The event that was received
	ReceivedEvent string `json:"received_event"`
	// Timestamp when the event was received (UNIX timestamp in milliseconds)
	ReceivedAt uint64 `json:"received_at"`
	// The queue name from which the event was consumed
	QueueName string `json:"queue_name"`
	// Event identifier for tracking across the event lifecycle
	EventID string `json:"event_id"`
}

func (AuditReceivedPayload) Type() MicroserviceEvent {
	return AuditReceivedEvent
}

// AuditProcessedPayload is the payload for audit.processed event - tracks successful event processing.
type AuditProcessedPayload struct {
	// The microservice that published the original event
	PublisherMicroservice string `json:"publisher_microservice"`
	// The microservice that processed the event
	ProcessorMicroservice string `json:"processor_microservice"`
	// The original event that was processed
	ProcessedEvent string `json:"processed_event"`
	// Timestamp when the event was processed (UNIX timestamp in milliseconds)
	ProcessedAt uint64 `json:"processed_at"`
	// The queue name where the event was consumed
	QueueName string `json:"queue_name"`
	// Event identifier for tracking across the event lifecycle
	EventID string `json:"event_id"`
}

func (AuditProcessedPayload) Type() MicroserviceEvent {
	return AuditProcessedEvent
}

// AuditDeadLetterPayload is the payload for audit.dead_letter event - tracks when message is rejected/nacked.
type AuditDeadLetterPayload struct {
	// The microservice that published the original event
	PublisherMicroservice string `json:"publisher_microservice"`
	// The microservice that rejected the event
	RejectorMicroservice string `json:"rejector_microservice"`
	// The original event that was rejected
	RejectedEvent string `json:"rejected_event"`
	// Timestamp when the event was rejected (UNIX timestamp in milliseconds)
	RejectedAt uint64 `json:"rejected_at"`
	// The queue name where the event was rejected from
	QueueName string `json:"queue_name"`
	// Reason for rejection (delay, fibonacci_strategy, etc.)
	RejectionReason string `json:"rejection_reason"`
	// Optional retry count
	RetryCount *uint32 `json:"retry_count,omitempty"`
	// Event identifier for tracking across the event lifecycle
	EventID string `json:"event_id"`
}

func (AuditDeadLetterPayload) Type() MicroserviceEvent {
	return AuditDeadLetterEvent
}

// AuditPublishedPayload is the payload for audit.published event - tracks when event is published by a microservice.
type AuditPublishedPayload struct {
	// The microservice that published the event
	PublisherMicroservice string `json:"publisher_microservice"`
	// The event that was published
	PublishedEvent string `json:"published_event"`
	// Timestamp when the event was published (UNIX timestamp in milliseconds)
	PublishedAt uint64 `json:"published_at"`
	// Event identifier for tracking across the event lifecycle
	EventID string `json:"event_id"`
}

func (AuditPublishedPayload) Type() MicroserviceEvent {
	return AuditPublishedEvent
}

// ======================================================================================================
// BILLING PAYLOADS - Payment and subscription domain events (No Stripe leakage - only internal IDs)
// ======================================================================================================

// BillingPaymentCreatedPayload is the payload for billing.payment.created event.
type BillingPaymentCreatedPayload struct {
	PaymentID  string            `json:"paymentId"`
	UserID     string            `json:"userId"`
	Amount     int64             `json:"amount"`
	Currency   string            `json:"currency"`
	Status     string            `json:"status"` // "pending" | "processing"
	Metadata   map[string]string `json:"metadata"`
	OccurredAt string            `json:"occurredAt"`
}

func (BillingPaymentCreatedPayload) Type() MicroserviceEvent {
	return BillingPaymentCreatedEvent
}

// BillingPaymentSucceededPayload is the payload for billing.payment.succeeded event.
type BillingPaymentSucceededPayload struct {
	PaymentID  string            `json:"paymentId"`
	UserID     string            `json:"userId"`
	Amount     int64             `json:"amount"`
	Currency   string            `json:"currency"`
	Metadata   map[string]string `json:"metadata"`
	OccurredAt string            `json:"occurredAt"`
}

func (BillingPaymentSucceededPayload) Type() MicroserviceEvent {
	return BillingPaymentSucceededEvent
}

// BillingInvoiceChargeCreatedPayload is the payload for billing.invoice_charge_created event.
type BillingInvoiceChargeCreatedPayload struct {
	ChargeID   string            `json:"chargeId"`
	UserID     string            `json:"userId"`
	Amount     int64             `json:"amount"`
	Currency   string            `json:"currency"`
	Metadata   map[string]string `json:"metadata"`
	OccurredAt string            `json:"occurredAt"`
}

func (BillingInvoiceChargeCreatedPayload) Type() MicroserviceEvent {
	return BillingInvoiceChargeCreatedEvent
}

// BillingPaymentFailedPayload is the payload for billing.payment.failed event.
type BillingPaymentFailedPayload struct {
	PaymentID     string            `json:"paymentId"`
	UserID        string            `json:"userId"`
	Amount        int64             `json:"amount"`
	Currency      string            `json:"currency"`
	FailureReason *string           `json:"failureReason,omitempty"`
	Metadata      map[string]string `json:"metadata"`
	OccurredAt    string            `json:"occurredAt"`
}

func (BillingPaymentFailedPayload) Type() MicroserviceEvent {
	return BillingPaymentFailedEvent
}

// BillingPaymentRefundedPayload is the payload for billing.payment.refunded event.
type BillingPaymentRefundedPayload struct {
	PaymentID      string            `json:"paymentId"`
	UserID         string            `json:"userId"`
	Amount         int64             `json:"amount"`
	RefundedAmount int64             `json:"refundedAmount"`
	Currency       string            `json:"currency"`
	Metadata       map[string]string `json:"metadata"`
	OccurredAt     string            `json:"occurredAt"`
}

func (BillingPaymentRefundedPayload) Type() MicroserviceEvent {
	return BillingPaymentRefundedEvent
}

// BillingSubscriptionCreatedPayload is the payload for billing.subscription.created event.
type BillingSubscriptionCreatedPayload struct {
	SubscriptionID string `json:"subscriptionId"`
	UserID         string `json:"userId"`
	PlanID         string `json:"planId"`
	PlanSlug       string `json:"planSlug"`
	// Features is the plan's real, per-client feature set (e.g. "rankings.macro_metrics",
	// "rankings.max_content_per_month=3") — the replacement for PlanSlug-based tier lookups.
	// Consumers should still fetch fresh from the source of truth rather than trust this
	// payload for anything that isn't allowed to go briefly stale.
	Features    []string `json:"features"`
	Status      string   `json:"status"` // "pending" | "active" | "trialing"
	PeriodStart string   `json:"periodStart"`
	PeriodEnd   string   `json:"periodEnd"`
	OccurredAt  string   `json:"occurredAt"`
}

func (BillingSubscriptionCreatedPayload) Type() MicroserviceEvent {
	return BillingSubscriptionCreatedEvent
}

// BillingSubscriptionUpdatedPayload is the payload for billing.subscription.updated event.
type BillingSubscriptionUpdatedPayload struct {
	SubscriptionID string `json:"subscriptionId"`
	UserID         string `json:"userId"`
	PlanID         string `json:"planId"`
	PlanSlug       string `json:"planSlug"`
	// Features is the plan's real, per-client feature set — see BillingSubscriptionCreatedPayload.
	Features          []string `json:"features"`
	Status            string   `json:"status"` // "active" | "past_due" | "unpaid" | "paused" | "trialing"
	CancelAtPeriodEnd bool     `json:"cancelAtPeriodEnd"`
	PeriodStart       string   `json:"periodStart"`
	PeriodEnd         string   `json:"periodEnd"`
	OccurredAt        string   `json:"occurredAt"`
}

func (BillingSubscriptionUpdatedPayload) Type() MicroserviceEvent {
	return BillingSubscriptionUpdatedEvent
}

// BillingSubscriptionRenewedPayload is the payload for billing.subscription.renewed event.
type BillingSubscriptionRenewedPayload struct {
	SubscriptionID string `json:"subscriptionId"`
	UserID         string `json:"userId"`
	PlanID         string `json:"planId"`
	PlanSlug       string `json:"planSlug"`
	// Features is the plan's real, per-client feature set — see BillingSubscriptionCreatedPayload.
	Features    []string `json:"features"`
	PeriodStart string   `json:"periodStart"`
	PeriodEnd   string   `json:"periodEnd"`
	OccurredAt  string   `json:"occurredAt"`
}

func (BillingSubscriptionRenewedPayload) Type() MicroserviceEvent {
	return BillingSubscriptionRenewedEvent
}

// BillingSubscriptionCanceledPayload is the payload for billing.subscription.canceled event.
type BillingSubscriptionCanceledPayload struct {
	SubscriptionID string `json:"subscriptionId"`
	UserID         string `json:"userId"`
	PlanID         string `json:"planId"`
	PlanSlug       string `json:"planSlug"`
	CanceledAt     string `json:"canceledAt"`
	OccurredAt     string `json:"occurredAt"`
}

func (BillingSubscriptionCanceledPayload) Type() MicroserviceEvent {
	return BillingSubscriptionCanceledEvent
}

// BillingSubscriptionExpiredPayload is the payload for billing.subscription.expired event.
type BillingSubscriptionExpiredPayload struct {
	SubscriptionID string `json:"subscriptionId"`
	UserID         string `json:"userId"`
	PlanID         string `json:"planId"`
	PlanSlug       string `json:"planSlug"`
	ExpiredAt      string `json:"expiredAt"`
	OccurredAt     string `json:"occurredAt"`
}

func (BillingSubscriptionExpiredPayload) Type() MicroserviceEvent {
	return BillingSubscriptionExpiredEvent
}

// ======================================================================================================
// LEGEND EVENTS PAYLOADS - Event and registration domain events
// ======================================================================================================

// LegendEventsNewEventCreatedPayload is the payload for legend_events.new_event_created event.
type LegendEventsNewEventCreatedPayload struct {
	EventID            int                 `json:"eventId"`
	Title              string              `json:"title"`
	Description        string              `json:"description"`
	AuthorEmail        string              `json:"authorEmail"`
	RewardType         *string             `json:"rewardType,omitempty"`
	StartDate          string              `json:"startDate"`
	EndDate            string              `json:"endDate"`
	MaxPlayers         *int                `json:"maxPlayers,omitempty"`
	TicketPriceUsd     *float64            `json:"ticketPriceUsd,omitempty"`
	IsFreeTournament   bool                `json:"isFreeTournament"`
	NotificationConfig *NotificationConfig `json:"notificationConfig,omitempty"`
}

func (LegendEventsNewEventCreatedPayload) Type() MicroserviceEvent {
	return LegendEventsNewEventCreatedEvent
}

// LegendEventsEventStartedPayload is the payload for legend_events.event_started event.
type LegendEventsEventStartedPayload struct {
	EventID   int    `json:"eventId"`
	Title     string `json:"title"`
	StartedAt string `json:"startedAt"`
}

func (LegendEventsEventStartedPayload) Type() MicroserviceEvent {
	return LegendEventsEventStartedEvent
}

// LegendEventsEventEndedPayload is the payload for legend_events.event_ended event.
type LegendEventsEventEndedPayload struct {
	EventID           int    `json:"eventId"`
	Title             string `json:"title"`
	EndedAt           string `json:"endedAt"`
	TotalParticipants int    `json:"totalParticipants"`
}

func (LegendEventsEventEndedPayload) Type() MicroserviceEvent {
	return LegendEventsEventEndedEvent
}

// LegendEventsPlayerRegisteredPayload is the payload for legend_events.player_registered event.
type LegendEventsPlayerRegisteredPayload struct {
	EventID      int      `json:"eventId"`
	UserID       string   `json:"userId"`
	PaymentID    *string  `json:"paymentId,omitempty"`
	AmountPaid   *float64 `json:"amountPaid,omitempty"`
	IsFree       bool     `json:"isFree"`
	RegisteredAt string   `json:"registeredAt"`
}

func (LegendEventsPlayerRegisteredPayload) Type() MicroserviceEvent {
	return LegendEventsPlayerRegisteredEvent
}

// LegendEventsPlayerJoinedWaitlistPayload is the payload for legend_events.player_joined_waitlist event.
type LegendEventsPlayerJoinedWaitlistPayload struct {
	EventID  int    `json:"eventId"`
	UserID   string `json:"userId"`
	Position int    `json:"position"`
	JoinedAt string `json:"joinedAt"`
}

func (LegendEventsPlayerJoinedWaitlistPayload) Type() MicroserviceEvent {
	return LegendEventsPlayerJoinedWaitlistEvent
}

// LegendEventsScoreSubmittedPayload is the payload for legend_events.score_submitted event.
type LegendEventsScoreSubmittedPayload struct {
	EventID     int     `json:"eventId"`
	UserID      string  `json:"userId"`
	Score       float64 `json:"score"`
	TotalScore  float64 `json:"totalScore"`
	MatchID     *string `json:"matchId,omitempty"`
	SubmittedAt string  `json:"submittedAt"`
}

func (LegendEventsScoreSubmittedPayload) Type() MicroserviceEvent {
	return LegendEventsScoreSubmittedEvent
}

// CompletedEvent represents a completed event with its winners.
type CompletedEvent struct {
	EventID            int            `json:"eventId"`
	Title              string         `json:"title"`
	Description        string         `json:"description"`
	AuthorEmail        string         `json:"authorEmail"`
	EndsAt             string         `json:"endsAt"`
	Reward             *string        `json:"reward,omitempty"`
	RewardType         *string        `json:"rewardType,omitempty"`
	Winners            []EventWinner  `json:"winners"`
	NotificationConfig map[string]any `json:"notificationConfig,omitempty"`
}

// EventWinner represents a winner in an event.
type EventWinner struct {
	UserID   string  `json:"userId"`
	Position int     `json:"position"`
	Score    float64 `json:"score"`
}

// LegendEventsEventsFinishedPayload is the payload for legend_events.events_finished event.
type LegendEventsEventsFinishedPayload struct {
	CompletedEvents []CompletedEvent `json:"completedEvents"`
}

func (LegendEventsEventsFinishedPayload) Type() MicroserviceEvent {
	return LegendEventsEventsFinishedEvent
}

// LegendEventsIntermediateRewardPayload is the payload for legend_events.intermediate_reward event.
type LegendEventsIntermediateRewardPayload struct {
	UserID                 string                 `json:"userId"`
	EventID                int                    `json:"eventId"`
	IntermediateRewardType string                 `json:"intermediateRewardType"`
	RewardConfig           map[string]interface{} `json:"rewardConfig"`
	TemplateName           string                 `json:"templateName"`
	TemplateData           map[string]interface{} `json:"templateData"`
}

func (LegendEventsIntermediateRewardPayload) Type() MicroserviceEvent {
	return LegendEventsIntermediateRewardEvent
}

// LegendEventsParticipationRewardPayload is the payload for legend_events.participation_reward event.
type LegendEventsParticipationRewardPayload struct {
	UserID                  string                 `json:"userId"`
	EventID                 int                    `json:"eventId"`
	ParticipationRewardType string                 `json:"participationRewardType"`
	RewardConfig            map[string]interface{} `json:"rewardConfig"`
	TemplateName            string                 `json:"templateName"`
	TemplateData            map[string]interface{} `json:"templateData"`
}

func (LegendEventsParticipationRewardPayload) Type() MicroserviceEvent {
	return LegendEventsParticipationRewardEvent
}
