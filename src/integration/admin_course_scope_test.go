//go:build integration

package integration

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"glossias/src/pkg/testdb"
)

// TestCourseAdminStoryScope: a course admin may use the story and course admin
// endpoints only for stories and courses they administer. Every story route
// answers 403 to the admin of another course; the owning course's admin and a
// super admin are let through.
func TestCourseAdminStoryScope(t *testing.T) {
	fx := testdb.Fresh(t)
	fillSeedUsers(fx.Data)
	f := newFixtures(t, fx.Data)

	var outsider string
	var outsiderCourse int
	for course, admin := range fx.Data.CourseAdmins {
		if course != f.ownCourse {
			outsider, outsiderCourse = admin, course
			break
		}
	}
	if outsider == "" {
		t.Fatal("seed has no second course admin")
	}

	do := func(method, path, user string, body string) int {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(testUserHeader, user)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		return rr.Code
	}

	base := fmt.Sprintf("/api/admin/stories/%d", f.story.ID)
	reads := []string{
		base,
		base + "/metadata",
		base + "/annotations",
		base + "/translations",
		base + "/translations/lang/en",
		base + "/content-readiness",
		base + "/target-vocabulary",
		base + "/produce",
		base + "/recall",
	}
	for _, path := range reads {
		if got := do(http.MethodGet, path, outsider, ""); got != http.StatusForbidden {
			t.Errorf("GET %s as another course's admin: %d, want 403", path, got)
		}
		if got := do(http.MethodGet, path, f.admin, ""); got == http.StatusForbidden || got == http.StatusUnauthorized {
			t.Errorf("GET %s as the owning course's admin: %d, want access", path, got)
		}
		if got := do(http.MethodGet, path, f.super, ""); got == http.StatusForbidden || got == http.StatusUnauthorized {
			t.Errorf("GET %s as super admin: %d, want access", path, got)
		}
	}

	// Writes by an outsider are refused, including a body that claims the
	// outsider's own course.
	body := fmt.Sprintf(`{"storyId":%d,"courseId":%d}`, f.story.ID, outsiderCourse)
	for _, w := range []struct{ method, path string }{
		{http.MethodPut, base + "/metadata"},
		{http.MethodPut, base},
		{http.MethodDelete, base},
		{http.MethodDelete, base + "/annotations"},
		{http.MethodDelete, base + "/translations"},
	} {
		if got := do(w.method, w.path, outsider, body); got != http.StatusForbidden {
			t.Errorf("%s %s as another course's admin: %d, want 403", w.method, w.path, got)
		}
	}

	// An admin cannot hand a story they own to a course they do not admin.
	move := fmt.Sprintf(`{"storyId":%d,"courseId":%d}`, f.story.ID, outsiderCourse)
	if got := do(http.MethodPut, base+"/metadata", f.admin, move); got != http.StatusForbidden {
		t.Errorf("moving a story into a course the caller does not admin: %d, want 403", got)
	}

	// The admin course read is for that course's admins, not any admin.
	course := fmt.Sprintf("/api/admin/courses/%d", f.ownCourse)
	if got := do(http.MethodGet, course, outsider, ""); got != http.StatusForbidden {
		t.Errorf("GET %s as another course's admin: %d, want 403", course, got)
	}
	if got := do(http.MethodGet, course, f.admin, ""); got != http.StatusOK {
		t.Errorf("GET %s as its admin: %d, want 200", course, got)
	}
}
