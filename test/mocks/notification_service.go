package mocks

import (
	"context"
	"sync"
	"time"
)

// NotificationLevel represents the severity level of a notification
type NotificationLevel string

const (
	NotificationInfo    NotificationLevel = "info"
	NotificationWarning NotificationLevel = "warning"
	NotificationError   NotificationLevel = "error"
	NotificationCritical NotificationLevel = "critical"
)

// Notification represents a notification message
type Notification struct {
	ID        string                 `json:"id"`
	Level     NotificationLevel      `json:"level"`
	Title     string                 `json:"title"`
	Message   string                 `json:"message"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
}

// NotificationService defines the interface for notification services
type NotificationService interface {
	Send(ctx context.Context, notification *Notification) error
	SendBatch(ctx context.Context, notifications []*Notification) error
	GetDeliveryStatus(ctx context.Context, notificationID string) (*DeliveryStatus, error)
}

// DeliveryStatus represents the delivery status of a notification
type DeliveryStatus struct {
	NotificationID string    `json:"notification_id"`
	Delivered      bool      `json:"delivered"`
	DeliveredAt    time.Time `json:"delivered_at,omitempty"`
	FailureReason  string    `json:"failure_reason,omitempty"`
	RetryCount     int       `json:"retry_count"`
}

// MockNotificationService implements NotificationService for testing
type MockNotificationService struct {
	mu sync.RWMutex

	// Configuration
	config *MockConfig

	// State
	notifications    []*Notification
	deliveryStatuses map[string]*DeliveryStatus

	// Testing infrastructure
	rateLimiter     *RateLimiter
	failureInjector *FailureInjector
	callStats       *CallStats

	// Simulation settings
	deliveryDelay   time.Duration
	deliveryFailure bool
}

// MockNotificationServiceOption is a functional option for configuring MockNotificationService
type MockNotificationServiceOption func(*MockNotificationService)

// NewMockNotificationService creates a new mock notification service
func NewMockNotificationService(opts ...MockNotificationServiceOption) *MockNotificationService {
	m := &MockNotificationService{
		config:           DefaultMockConfig(),
		notifications:    make([]*Notification, 0),
		deliveryStatuses: make(map[string]*DeliveryStatus),
		callStats:        NewCallStats(),
		deliveryDelay:    0,
		deliveryFailure:  false,
	}

	for _, opt := range opts {
		opt(m)
	}

	if m.config.RateLimitEnabled {
		m.rateLimiter = NewRateLimiter(m.config.RateLimitPerSecond, m.config.RateLimitBurst)
	}

	if m.config.FailureRate > 0 {
		m.failureInjector = NewFailureInjector(m.config.FailureRate, m.config.FailureError)
	}

	return m
}

// WithNotificationConfig sets the mock configuration
func WithNotificationConfig(config *MockConfig) MockNotificationServiceOption {
	return func(m *MockNotificationService) {
		m.config = config
	}
}

// WithDeliveryDelay sets the simulated delivery delay
func WithDeliveryDelay(delay time.Duration) MockNotificationServiceOption {
	return func(m *MockNotificationService) {
		m.deliveryDelay = delay
	}
}

// WithDeliveryFailure configures the service to fail delivery
func WithDeliveryFailure(fail bool) MockNotificationServiceOption {
	return func(m *MockNotificationService) {
		m.deliveryFailure = fail
	}
}

// WithNotificationFailureRate sets the failure rate
func WithNotificationFailureRate(rate float64, err error) MockNotificationServiceOption {
	return func(m *MockNotificationService) {
		m.config.FailureRate = rate
		if err != nil {
			m.config.FailureError = err
		}
	}
}

// applyDelayAndCheck applies configured delay and checks for rate limits/failures
func (m *MockNotificationService) applyDelayAndCheck(ctx context.Context) error {
	if m.rateLimiter != nil && !m.rateLimiter.Allow() {
		return ErrRateLimited
	}

	if m.failureInjector != nil && m.failureInjector.ShouldFail() {
		return m.failureInjector.GetError()
	}

	if m.config.ResponseDelay > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(m.config.ResponseDelay):
		}
	}

	return nil
}

// Send sends a notification
func (m *MockNotificationService) Send(ctx context.Context, notification *Notification) error {
	m.callStats.Record("Send", notification)

	if err := m.applyDelayAndCheck(ctx); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// Generate ID if not set
	if notification.ID == "" {
		notification.ID = generateNotificationID()
	}
	notification.Timestamp = time.Now()

	// Store the notification
	m.notifications = append(m.notifications, notification)

	// Create delivery status
	status := &DeliveryStatus{
		NotificationID: notification.ID,
		Delivered:      !m.deliveryFailure,
		RetryCount:     0,
	}

	if m.deliveryFailure {
		status.FailureReason = "simulated delivery failure"
	} else {
		status.DeliveredAt = time.Now().Add(m.deliveryDelay)
	}

	m.deliveryStatuses[notification.ID] = status

	if m.deliveryFailure {
		return ErrNotificationDeliveryFailed
	}

	return nil
}

// ErrNotificationDeliveryFailed is returned when notification delivery fails
var ErrNotificationDeliveryFailed = ErrInjectedFailure

// SendBatch sends multiple notifications
func (m *MockNotificationService) SendBatch(ctx context.Context, notifications []*Notification) error {
	m.callStats.Record("SendBatch", notifications)

	if err := m.applyDelayAndCheck(ctx); err != nil {
		return err
	}

	for _, n := range notifications {
		if err := m.Send(ctx, n); err != nil {
			return err
		}
	}

	return nil
}

// GetDeliveryStatus retrieves the delivery status of a notification
func (m *MockNotificationService) GetDeliveryStatus(ctx context.Context, notificationID string) (*DeliveryStatus, error) {
	m.callStats.Record("GetDeliveryStatus", notificationID)

	if err := m.applyDelayAndCheck(ctx); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	status, ok := m.deliveryStatuses[notificationID]
	if !ok {
		return nil, ErrNotificationNotFound
	}

	return status, nil
}

// ErrNotificationNotFound is returned when a notification is not found
var ErrNotificationNotFound = ErrInjectedFailure

// GetNotifications returns all sent notifications (for testing)
func (m *MockNotificationService) GetNotifications() []*Notification {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.notifications
}

// GetNotificationsByLevel returns notifications filtered by level
func (m *MockNotificationService) GetNotificationsByLevel(level NotificationLevel) []*Notification {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var filtered []*Notification
	for _, n := range m.notifications {
		if n.Level == level {
			filtered = append(filtered, n)
		}
	}
	return filtered
}

// GetCallStats returns the call statistics
func (m *MockNotificationService) GetCallStats() *CallStats {
	return m.callStats
}

// Reset resets the mock to its initial state
func (m *MockNotificationService) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.notifications = make([]*Notification, 0)
	m.deliveryStatuses = make(map[string]*DeliveryStatus)
	m.deliveryFailure = false

	if m.callStats != nil {
		m.callStats.Reset()
	}
	if m.failureInjector != nil {
		m.failureInjector.Reset()
	}
	if m.rateLimiter != nil {
		m.rateLimiter.Reset()
	}
}

// SetDeliveryFailure configures whether delivery should fail
func (m *MockNotificationService) SetDeliveryFailure(fail bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.deliveryFailure = fail
}

// SetFailureInjector sets a custom failure injector
func (m *MockNotificationService) SetFailureInjector(injector *FailureInjector) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failureInjector = injector
}

var notificationIDCounter int
var notificationIDMu sync.Mutex

func generateNotificationID() string {
	notificationIDMu.Lock()
	defer notificationIDMu.Unlock()
	notificationIDCounter++
	return "NOTIF-" + time.Now().Format("20060102150405") + "-" + string(rune('0'+notificationIDCounter%10))
}
