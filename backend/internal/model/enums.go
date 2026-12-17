package model

// The enums from the requirements doc. In the database they are stored as
// text and limited by a CHECK constraint.

// Role is what a user is allowed to do.
type Role string

const (
	RoleUser             Role = "user"
	RoleModerator        Role = "moderator"
	RoleCommunityManager Role = "community_manager"
	RoleOwner            Role = "owner"
)

// ReviewStatus is the review state of a novel or a chapter review.
type ReviewStatus string

const (
	ReviewPending  ReviewStatus = "pending"
	ReviewApproved ReviewStatus = "approved"
	ReviewRejected ReviewStatus = "rejected"
)

// ChapterState is where a chapter is in the publishing flow.
type ChapterState string

const (
	ChapterDraft     ChapterState = "draft"
	ChapterSubmitted ChapterState = "submitted"
	ChapterScheduled ChapterState = "scheduled"
	ChapterPublished ChapterState = "published"
)
