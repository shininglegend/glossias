package models

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"time"

	"glossias/src/pkg/generated/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const accessYear = 365 * 24 * time.Hour

var (
	ErrPaymentRequired  = errors.New("payment_required")
	ErrTrialCourse      = errors.New("trial course does not require payment")
	ErrNotEnrolled      = errors.New("not enrolled in course")
	ErrAlreadyHasAccess = errors.New("already has access")
	// ErrUnknownUser: a grant named a user this database has never seen.
	// Checkout only creates sessions for users that exist here, so this is a
	// checkout from another environment sharing the Stripe account, not a
	// write-path failure.
	ErrUnknownUser = errors.New("user not in this database")
)

// asUnknownUser maps a foreign-key violation on the user column into
// ErrUnknownUser, keeping the original error for errors.As.
func asUnknownUser(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" && strings.Contains(pgErr.ConstraintName, "user_id") {
		return fmt.Errorf("%w: %v", ErrUnknownUser, err)
	}
	return err
}

// PaymentRequiredError is returned for enrolled students who still need to pay.
type PaymentRequiredError struct {
	PayableCourseIDs []int
}

func (e *PaymentRequiredError) Error() string { return ErrPaymentRequired.Error() }
func (e *PaymentRequiredError) Unwrap() error { return ErrPaymentRequired }

// PaywallEnabled is true when PAYWALL_ENABLED is 1/true/yes.
func PaywallEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("PAYWALL_ENABLED"))) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}

// paywallActive is true when the paywall is configured on and payments are
// not paused. It is the gate every content check uses.
func paywallActive() bool { return PaywallEnabled() && !PaymentsPaused() }

// paywallDebug logs one paywall decision at DEBUG (LOG_LEVEL=DEBUG).
func paywallDebug(ctx context.Context, msg string, args ...any) {
	slog.Default().DebugContext(ctx, "paywall: "+msg, args...)
}

// paywallOffReason names why the paywall is inactive, or "" when it is active.
func paywallOffReason() string {
	switch {
	case !PaywallEnabled():
		return "PAYWALL_ENABLED is off"
	case PaymentsPaused():
		return "payments paused"
	default:
		return ""
	}
}

// CheckCourseContentLock applies the story paywall rule to other course
// content, such as worksheets. courseIDs is the content's course and its
// sections; the caller has already decided the user may see the content at
// all (enrolled, admin, or a trial course). Any trial or entitled course
// opens it; otherwise an enrolled user gets *PaymentRequiredError listing the
// courses they can pay for. It is nil while the paywall is off.
func CheckCourseContentLock(ctx context.Context, userID string, courseIDs []int) error {
	if reason := paywallOffReason(); reason != "" {
		paywallDebug(ctx, "open, paywall inactive", "courses", courseIDs, "user", userID, "reason", reason)
		return nil
	}
	if userID == "" || len(courseIDs) == 0 {
		return nil
	}
	access, err := loadCourseAccess(ctx, userID, courseIDs)
	if err != nil {
		return err
	}
	locked, payable := lockState(courseIDs, access)
	if !locked {
		paywallDebug(ctx, "open, trial or entitled", "courses", courseIDs, "user", userID)
		return nil
	}
	paywallDebug(ctx, "402, payment required", "courses", courseIDs, "user", userID, "payable", payable)
	return &PaymentRequiredError{PayableCourseIDs: payable}
}

// CheckStoryContentAccess is nil when the user may open story content.
// ErrNotFound hides the story; *PaymentRequiredError is a 402.
func CheckStoryContentAccess(ctx context.Context, userID string, storyID int32) error {
	if !CanUserAccessStory(ctx, userID, storyID) {
		return ErrNotFound
	}
	if reason := paywallOffReason(); reason != "" {
		paywallDebug(ctx, "open, paywall inactive", "story", storyID, "user", userID, "reason", reason)
		return nil
	}
	if userID == "" {
		paywallDebug(ctx, "open, no user id", "story", storyID)
		return nil
	}
	if CanUserAdminLinkedStory(ctx, userID, storyID) {
		paywallDebug(ctx, "open, user admins a linked course", "story", storyID, "user", userID)
		return nil
	}
	courseIDs, err := ListStoryCourseIDs(ctx, storyID)
	if err != nil {
		return err
	}
	if len(courseIDs) == 0 {
		paywallDebug(ctx, "open, story linked to no course", "story", storyID, "user", userID)
		return nil
	}
	access, err := loadCourseAccess(ctx, userID, courseIDs)
	if err != nil {
		return err
	}
	locked, payable := lockState(courseIDs, access)
	if !locked {
		paywallDebug(ctx, "open, trial or entitled", "story", storyID, "user", userID, "courses", courseIDs)
		return nil
	}
	if len(payable) == 0 {
		paywallDebug(ctx, "hidden, locked and not enrolled", "story", storyID, "user", userID, "courses", courseIDs)
		return ErrNotFound
	}
	paywallDebug(ctx, "402, payment required", "story", storyID, "user", userID, "payable", payable)
	return &PaymentRequiredError{PayableCourseIDs: payable}
}

// AnnotateStoryLocks sets Locked and PayableCourseIDs on listed stories.
func AnnotateStoryLocks(ctx context.Context, userID string, stories []Story) error {
	if len(stories) == 0 {
		return nil
	}
	if reason := paywallOffReason(); reason != "" {
		paywallDebug(ctx, "list unlocked, paywall inactive", "user", userID, "reason", reason, "stories", len(stories))
		return nil
	}
	if userID == "" {
		paywallDebug(ctx, "list unlocked, no user id", "stories", len(stories))
		return nil
	}
	super := IsUserSuperAdmin(ctx, userID)
	if super {
		paywallDebug(ctx, "list unlocked, super admin", "user", userID, "stories", len(stories))
		return nil
	}
	adminIDs := map[int]bool{}
	rights, err := GetUserCourseAdminRights(ctx, userID)
	if err != nil {
		return err
	}
	for _, r := range rights {
		adminIDs[int(r.CourseID)] = true
	}
	lockedCount, adminSkipped, unlinked := 0, 0, 0
	toLock := make([]int, 0, len(stories))
	var courseIDs []int
	seen := map[int]bool{}
	for i := range stories {
		ids := stories[i].Metadata.LinkedCourseIDs
		if len(ids) == 0 {
			unlinked++
			continue
		}
		if slices.ContainsFunc(ids, func(id int) bool { return adminIDs[id] }) {
			adminSkipped++
			continue
		}
		toLock = append(toLock, i)
		for _, id := range ids {
			if !seen[id] {
				seen[id] = true
				courseIDs = append(courseIDs, id)
			}
		}
	}
	access, err := loadCourseAccess(ctx, userID, courseIDs)
	if err != nil {
		return err
	}
	for _, i := range toLock {
		locked, payable := lockState(stories[i].Metadata.LinkedCourseIDs, access)
		if locked {
			lockedCount++
		}
		stories[i].Metadata.Locked = locked
		stories[i].Metadata.PayableCourseIDs = payable
	}
	paywallDebug(ctx, "list annotated", "user", userID, "stories", len(stories),
		"locked", lockedCount, "admin_linked", adminSkipped, "unlinked", unlinked)
	return nil
}

// courseAccess is one user's standing in one course, as the paywall sees it.
type courseAccess struct {
	trial    bool
	enrolled bool
	entitled bool
}

// loadCourseAccess fetches the user's standing in every given course with one
// query. Courses that do not exist are absent from the map.
func loadCourseAccess(ctx context.Context, userID string, courseIDs []int) (map[int]courseAccess, error) {
	out := make(map[int]courseAccess, len(courseIDs))
	if len(courseIDs) == 0 {
		return out, nil
	}
	ids32 := make([]int32, len(courseIDs))
	for i, id := range courseIDs {
		ids32[i] = int32(id)
	}
	rows, err := queries.ListCourseAccessForUser(ctx, db.ListCourseAccessForUserParams{
		UserID:    userID,
		CourseIds: ids32,
	})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[int(r.CourseID)] = courseAccess{trial: r.IsTrial, enrolled: r.Enrolled, entitled: r.Entitled}
	}
	return out, nil
}

// lockState decides whether a story linked to courseIDs is locked for the user
// whose access is given. Any trial or entitled course opens it; otherwise it
// is locked when the user is enrolled in at least one of its (non-trial)
// courses, and payable lists those courses in courseIDs order. A course
// missing from access counts as not trial, not entitled and not enrolled.
func lockState(courseIDs []int, access map[int]courseAccess) (locked bool, payable []int) {
	for _, id := range courseIDs {
		if a := access[id]; a.trial || a.entitled {
			return false, nil
		}
	}
	for _, id := range courseIDs {
		if access[id].enrolled {
			payable = append(payable, id)
		}
	}
	return len(payable) > 0, payable
}

// AnnotateUserCourses fills is_trial, has_access, and expires_at.
func AnnotateUserCourses(ctx context.Context, userID string, courses []UserCourse) error {
	if len(courses) == 0 {
		return nil
	}
	super := IsUserSuperAdmin(ctx, userID)
	adminIDs := map[int]bool{}
	if !super {
		rights, err := GetUserCourseAdminRights(ctx, userID)
		if err != nil {
			return err
		}
		for _, r := range rights {
			adminIDs[int(r.CourseID)] = true
		}
	}
	ents, err := queries.ListActiveEntitlementsForUser(ctx, userID)
	if err != nil {
		return err
	}
	expByCourse := map[int]time.Time{}
	for _, e := range ents {
		if e.ExpiresAt.Valid {
			expByCourse[int(e.CourseID)] = e.ExpiresAt.Time
		}
	}
	for i := range courses {
		reason := ""
		switch {
		case courses[i].IsTrial:
			reason = "trial course"
		case super:
			reason = "super admin"
		case adminIDs[courses[i].CourseID]:
			reason = "course admin"
		case !paywallActive():
			reason = paywallOffReason()
		}
		if reason != "" {
			courses[i].HasAccess = true
		}
		if exp, ok := expByCourse[courses[i].CourseID]; ok {
			courses[i].HasAccess = true
			t := exp
			courses[i].ExpiresAt = &t
			reason = "active entitlement"
		}
		if reason == "" {
			reason = "none"
		}
		paywallDebug(ctx, "course access", "user", userID, "course", courses[i].CourseID,
			"has_access", courses[i].HasAccess, "reason", reason)
	}
	return nil
}

type GrantAccessParams struct {
	UserID          string
	CourseID        int32
	Source          string
	AmountCents     *int32
	SessionID       string
	PaymentIntentID string
	GrantedBy       string
}

// GrantCourseAccess writes a year of access, extending from the current expiry.
func GrantCourseAccess(ctx context.Context, p GrantAccessParams) (*time.Time, error) {
	if p.Source == "" {
		p.Source = "comp"
	}
	now := time.Now()
	start := now
	exp := now.Add(accessYear)
	latest, err := queries.GetLatestEntitlementExpiryForUserCourse(ctx, db.GetLatestEntitlementExpiryForUserCourseParams{
		UserID:   p.UserID,
		CourseID: p.CourseID,
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err == nil && latest.Valid && latest.Time.After(now) {
		exp = latest.Time.Add(accessYear)
	}
	rows, err := queries.InsertAccessEntitlement(ctx, db.InsertAccessEntitlementParams{
		UserID:                  p.UserID,
		CourseID:                p.CourseID,
		Source:                  p.Source,
		StartsAt:                pgtype.Timestamptz{Time: start, Valid: true},
		ExpiresAt:               pgtype.Timestamptz{Time: exp, Valid: true},
		AmountCents:             int4Ptr(p.AmountCents),
		StripeCheckoutSessionID: textOrNull(p.SessionID),
		StripePaymentIntentID:   textOrNull(p.PaymentIntentID),
		GrantedBy:               textOrNull(p.GrantedBy),
	})
	if err != nil {
		return nil, asUnknownUser(err)
	}
	if rows == 0 {
		// The session was already granted by the other path (confirm vs.
		// webhook). Nothing new was written, so there is no new expiry.
		return nil, nil
	}
	return &exp, nil
}

// GrantFromCheckoutSession is idempotent on Stripe session id: a repeat of a
// session that is already on record is a no-op, including when two callers
// race.
func GrantFromCheckoutSession(ctx context.Context, userID string, courseID int32, sessionID, paymentIntentID string, amountCents int32, source string) error {
	_, err := GrantCourseAccess(ctx, GrantAccessParams{
		UserID:          userID,
		CourseID:        courseID,
		Source:          source,
		AmountCents:     &amountCents,
		SessionID:       sessionID,
		PaymentIntentID: paymentIntentID,
	})
	return err
}

func ExpireEntitlementsForPaymentIntent(ctx context.Context, paymentIntentID string) error {
	defer BumpAccessEpoch()
	_, err := queries.ExpireEntitlementsByPaymentIntent(ctx, textOrNull(paymentIntentID))
	return err
}

func ActiveAccessExpiresAt(ctx context.Context, userID string, courseID int32) (*time.Time, error) {
	row, err := queries.GetActiveEntitlementForUserCourse(ctx, db.GetActiveEntitlementForUserCourseParams{
		UserID:   userID,
		CourseID: courseID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !row.ExpiresAt.Valid {
		return nil, nil
	}
	t := row.ExpiresAt.Time
	return &t, nil
}

func UserStripeCustomerID(ctx context.Context, userID string) (string, error) {
	id, err := queries.GetUserStripeCustomerID(ctx, userID)
	if err != nil {
		return "", err
	}
	if !id.Valid {
		return "", nil
	}
	return id.String, nil
}

func SetUserStripeCustomerID(ctx context.Context, userID, customerID string) error {
	return queries.SetUserStripeCustomerID(ctx, db.SetUserStripeCustomerIDParams{
		UserID:           userID,
		StripeCustomerID: textOrNull(customerID),
	})
}

func IsUserEnrolledInCourse(ctx context.Context, userID string, courseID int32) (bool, error) {
	return queries.IsUserEnrolledInCourse(ctx, db.IsUserEnrolledInCourseParams{
		UserID:   userID,
		CourseID: courseID,
	})
}

func StoryCountForCourse(ctx context.Context, courseID int32) (int, error) {
	rows, err := queries.CountStoriesForCourses(ctx, []int32{courseID})
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, nil
	}
	return int(rows[0].StoryCount), nil
}

func StoryCountsForCourses(ctx context.Context, courseIDs []int32) (map[int32]int, error) {
	out := map[int32]int{}
	if len(courseIDs) == 0 {
		return out, nil
	}
	rows, err := queries.CountStoriesForCourses(ctx, courseIDs)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.CourseID] = int(r.StoryCount)
	}
	return out, nil
}

func LatestEntitlementsForCourseUsers(ctx context.Context, courseID int32, userIDs []string) (map[string]time.Time, error) {
	out := map[string]time.Time{}
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := queries.ListLatestEntitlementsForCourseUsers(ctx, db.ListLatestEntitlementsForCourseUsersParams{
		CourseID: courseID,
		UserIds:  userIDs,
	})
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if r.ExpiresAt.Valid {
			out[r.UserID] = r.ExpiresAt.Time
		}
	}
	return out, nil
}

func textOrNull(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func int4Ptr(v *int32) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: *v, Valid: true}
}
