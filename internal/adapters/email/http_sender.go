package email

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"taskforge/internal/domain"
)

type HTTPSender struct {
	endpoint string
	client   *http.Client
	breaker  *CircuitBreaker
}

func NewHTTPSender(endpoint string, timeout time.Duration, breaker *CircuitBreaker) HTTPSender {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return HTTPSender{
		endpoint: strings.TrimRight(endpoint, "/"),
		client:   &http.Client{Timeout: timeout},
		breaker:  breaker,
	}
}

func (s HTTPSender) SendInvite(ctx context.Context, email string, teamName string) error {
	if s.endpoint == "" {
		return nil
	}
	if err := s.breaker.Allow(); err != nil {
		return domain.ErrEmailSend
	}
	payload, err := json.Marshal(map[string]string{
		"email": email,
		"team":  teamName,
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint+"/invite", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		s.breaker.Failure()
		return domain.ErrEmailSend
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		s.breaker.Failure()
		return fmt.Errorf("%w: status %d", domain.ErrEmailSend, resp.StatusCode)
	}
	s.breaker.Success()
	return nil
}
