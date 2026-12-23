package officialjoin

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"element-skin/backend/internal/util"
)

const (
	officialHTTPTimeout     = 10 * time.Second
	maxOfficialResponseSize = 1 << 20
)

func (s Service) sessionBaseURL() string {
	if trimmed := strings.TrimSpace(s.SessionBaseURL); trimmed != "" {
		return trimmed
	}
	return DefaultSessionBaseURL
}

func (s Service) servicesBaseURL() string {
	if trimmed := strings.TrimSpace(s.ServicesBaseURL); trimmed != "" {
		return trimmed
	}
	return DefaultServicesBaseURL
}

func (s Service) getBody(ctx context.Context, rawURL string) (int, []byte, error) {
	client := s.Client
	if client == nil {
		if err := util.ValidateOutboundURL(rawURL); err != nil {
			return 0, nil, err
		}
		client = util.NewSecureOutboundHTTPClient(officialHTTPTimeout)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, nil, nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxOfficialResponseSize+1))
	if err != nil {
		return 0, nil, err
	}
	if len(body) > maxOfficialResponseSize {
		return 0, nil, errors.New("official response too large")
	}
	return resp.StatusCode, body, nil
}
