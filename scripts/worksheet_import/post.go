package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"glossias/src/pkg/worksheets"
)

func encodeDraft(draft worksheets.ImportRequest) ([]byte, error) {
	raw, err := json.MarshalIndent(draft, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

func postDraft(endpoint string, course int, devAuth string, replace bool, draft worksheets.ImportRequest) error {
	draft.CourseID = course
	body, err := json.Marshal(draft)
	if err != nil {
		return err
	}
	url := strings.TrimRight(endpoint, "/")
	if !strings.Contains(url, "/api/admin/worksheets/import") {
		url += "/api/admin/worksheets/import"
	}
	url += fmt.Sprintf("?course_id=%d", course)
	if replace {
		url += "&replace=1"
	}
	// The backend rate-limits per IP; a 429 waits and tries again.
	var resp *http.Response
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		if devAuth != "" {
			req.Header.Set("dev_auth", devAuth)
		}
		resp, err = http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		if resp.StatusCode != http.StatusTooManyRequests || attempt >= 4 {
			break
		}
		resp.Body.Close()
		time.Sleep(time.Second << attempt)
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusCreated {
		label := "charts"
		if draft.Worksheet != nil {
			label = draft.Worksheet.Code
		}
		return fmt.Errorf("import %s: %s: %s", label, resp.Status, strings.TrimSpace(string(respBody)))
	}
	return nil
}
