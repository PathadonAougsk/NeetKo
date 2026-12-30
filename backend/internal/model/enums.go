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

// roleRank orders the roles from least to most power. A role missing here
// has rank 0, below every real role.
var roleRank = map[Role]int{
	RoleUser:             1,
	RoleModerator:        2,
	RoleCommunityManager: 3,
	RoleOwner:            4,
}

// AtLeast reports whether r ranks the same as min or higher. An unknown role
// never passes, and an unknown min lets no one through.
func (r Role) AtLeast(min Role) bool {
	rank, minRank := roleRank[r], roleRank[min]
	return rank > 0 && minRank > 0 && rank >= minRank
}

// ReviewStatus is the review state of a novel or a chapter review.
type ReviewStatus string

const (
	ReviewDraft    ReviewStatus = "draft"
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
