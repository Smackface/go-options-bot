package mocks

import (
	"context"
	"testing"
	"time"
)

func TestNewMockNotificationService(t *testing.T) {
	t.Run("creates with default config", func(t *testing.T) {
		m := NewMockNotificationService()

		if m.config == nil {
			t.Fatal("config should not be nil")
		}
		if m.callStats == nil {
			t.Fatal("callStats should not be nil")
		}
		if m.deliveryFailure {
			t.Error("deliveryFailure should be false by default")
		}
	})

	t.Run("creates with delivery delay", func(t *testing.T) {
		m := NewMockNotificationService(WithDeliveryDelay(100 * time.Millisecond))

		if m.deliveryDelay != 100*time.Millisecond {
			t.Errorf("expected delay 100ms, got %v", m.deliveryDelay)
		}
	})

	t.Run("creates with delivery failure", func(t *testing.T) {
		m := NewMockNotificationService(WithDeliveryFailure(true))

		if !m.deliveryFailure {
			t.Error("deliveryFailure should be true")
		}
	})
}

func TestMockNotificationService_Send(t *testing.T) {
	t.Run("sends notification successfully", func(t *testing.T) {
		m := NewMockNotificationService()

		notification := &Notification{
			Level:   NotificationInfo,
			Title:   "Trade Executed",
			Message: "Bought 10 AAPL at $150",
		}

		err := m.Send(context.Background(), notification)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if notification.ID == "" {
			t.Error("notification ID should be set")
		}
	})

	t.Run("stores sent notifications", func(t *testing.T) {
		m := NewMockNotificationService()

		m.Send(context.Background(), &Notification{Level: NotificationInfo, Title: "Test 1"})
		m.Send(context.Background(), &Notification{Level: NotificationWarning, Title: "Test 2"})

		notifications := m.GetNotifications()
		if len(notifications) != 2 {
			t.Errorf("expected 2 notifications, got %d", len(notifications))
		}
	})

	t.Run("creates delivery status", func(t *testing.T) {
		m := NewMockNotificationService()

		notification := &Notification{ID: "TEST-001", Level: NotificationInfo, Title: "Test"}
		m.Send(context.Background(), notification)

		status, err := m.GetDeliveryStatus(context.Background(), "TEST-001")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if !status.Delivered {
			t.Error("notification should be marked as delivered")
		}
	})

	t.Run("returns error when delivery fails", func(t *testing.T) {
		m := NewMockNotificationService(WithDeliveryFailure(true))

		err := m.Send(context.Background(), &Notification{Level: NotificationInfo, Title: "Test"})
		if err != ErrNotificationDeliveryFailed {
			t.Errorf("expected ErrNotificationDeliveryFailed, got %v", err)
		}
	})

	t.Run("marks as failed when delivery fails", func(t *testing.T) {
		m := NewMockNotificationService(WithDeliveryFailure(true))

		notification := &Notification{ID: "FAIL-001", Level: NotificationError, Title: "Test"}
		m.Send(context.Background(), notification)

		status, _ := m.GetDeliveryStatus(context.Background(), "FAIL-001")
		if status.Delivered {
			t.Error("notification should not be marked as delivered")
		}
		if status.FailureReason == "" {
			t.Error("failure reason should be set")
		}
	})

	t.Run("tracks call statistics", func(t *testing.T) {
		m := NewMockNotificationService()

		m.Send(context.Background(), &Notification{Title: "Test 1"})
		m.Send(context.Background(), &Notification{Title: "Test 2"})

		if m.GetCallStats().GetCallCount("Send") != 2 {
			t.Errorf("expected 2 calls, got %d", m.GetCallStats().GetCallCount("Send"))
		}
	})

	t.Run("respects context cancellation", func(t *testing.T) {
		config := DefaultMockConfig()
		config.ResponseDelay = 1 * time.Second
		m := NewMockNotificationService(WithNotificationConfig(config))

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		err := m.Send(ctx, &Notification{Title: "Test"})
		if err != context.Canceled {
			t.Errorf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("returns error on rate limit", func(t *testing.T) {
		config := DefaultMockConfig()
		config.RateLimitEnabled = true
		config.RateLimitPerSecond = 100
		config.RateLimitBurst = 1
		m := NewMockNotificationService(WithNotificationConfig(config))

		// First should succeed
		err := m.Send(context.Background(), &Notification{Title: "Test 1"})
		if err != nil {
			t.Fatalf("first request should succeed: %v", err)
		}

		// Second should fail
		err = m.Send(context.Background(), &Notification{Title: "Test 2"})
		if err != ErrRateLimited {
			t.Errorf("expected ErrRateLimited, got %v", err)
		}
	})
}

func TestMockNotificationService_SendBatch(t *testing.T) {
	t.Run("sends batch successfully", func(t *testing.T) {
		m := NewMockNotificationService()

		notifications := []*Notification{
			{Level: NotificationInfo, Title: "Batch 1"},
			{Level: NotificationInfo, Title: "Batch 2"},
			{Level: NotificationWarning, Title: "Batch 3"},
		}

		err := m.SendBatch(context.Background(), notifications)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		all := m.GetNotifications()
		if len(all) != 3 {
			t.Errorf("expected 3 notifications, got %d", len(all))
		}
	})

	t.Run("tracks call statistics", func(t *testing.T) {
		m := NewMockNotificationService()

		notifications := []*Notification{
			{Title: "Batch 1"},
			{Title: "Batch 2"},
		}
		m.SendBatch(context.Background(), notifications)

		if m.GetCallStats().GetCallCount("SendBatch") != 1 {
			t.Errorf("expected 1 SendBatch call, got %d", m.GetCallStats().GetCallCount("SendBatch"))
		}
		// SendBatch also calls Send for each notification
		if m.GetCallStats().GetCallCount("Send") != 2 {
			t.Errorf("expected 2 Send calls, got %d", m.GetCallStats().GetCallCount("Send"))
		}
	})

	t.Run("fails if any notification fails", func(t *testing.T) {
		m := NewMockNotificationService(WithDeliveryFailure(true))

		notifications := []*Notification{
			{Title: "Batch 1"},
			{Title: "Batch 2"},
		}

		err := m.SendBatch(context.Background(), notifications)
		if err == nil {
			t.Error("expected error when delivery fails")
		}
	})
}

func TestMockNotificationService_GetDeliveryStatus(t *testing.T) {
	t.Run("returns status for sent notification", func(t *testing.T) {
		m := NewMockNotificationService()

		notification := &Notification{ID: "STATUS-001", Title: "Test"}
		m.Send(context.Background(), notification)

		status, err := m.GetDeliveryStatus(context.Background(), "STATUS-001")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if status.NotificationID != "STATUS-001" {
			t.Errorf("expected ID STATUS-001, got %s", status.NotificationID)
		}
	})

	t.Run("returns error for unknown notification", func(t *testing.T) {
		m := NewMockNotificationService()

		_, err := m.GetDeliveryStatus(context.Background(), "UNKNOWN")
		if err != ErrNotificationNotFound {
			t.Errorf("expected ErrNotificationNotFound, got %v", err)
		}
	})
}

func TestMockNotificationService_GetNotificationsByLevel(t *testing.T) {
	t.Run("filters by level", func(t *testing.T) {
		m := NewMockNotificationService()

		m.Send(context.Background(), &Notification{Level: NotificationInfo, Title: "Info 1"})
		m.Send(context.Background(), &Notification{Level: NotificationWarning, Title: "Warning 1"})
		m.Send(context.Background(), &Notification{Level: NotificationInfo, Title: "Info 2"})
		m.Send(context.Background(), &Notification{Level: NotificationError, Title: "Error 1"})

		infoNotifications := m.GetNotificationsByLevel(NotificationInfo)
		if len(infoNotifications) != 2 {
			t.Errorf("expected 2 info notifications, got %d", len(infoNotifications))
		}

		warningNotifications := m.GetNotificationsByLevel(NotificationWarning)
		if len(warningNotifications) != 1 {
			t.Errorf("expected 1 warning notification, got %d", len(warningNotifications))
		}

		criticalNotifications := m.GetNotificationsByLevel(NotificationCritical)
		if len(criticalNotifications) != 0 {
			t.Errorf("expected 0 critical notifications, got %d", len(criticalNotifications))
		}
	})
}

func TestMockNotificationService_Reset(t *testing.T) {
	t.Run("clears all state", func(t *testing.T) {
		m := NewMockNotificationService(WithDeliveryFailure(true))

		m.Send(context.Background(), &Notification{Title: "Test 1"})
		m.Send(context.Background(), &Notification{Title: "Test 2"})

		m.Reset()

		notifications := m.GetNotifications()
		if len(notifications) != 0 {
			t.Errorf("expected 0 notifications after reset, got %d", len(notifications))
		}

		// deliveryFailure should also be reset
		err := m.Send(context.Background(), &Notification{Title: "After Reset"})
		if err != nil {
			t.Error("deliveryFailure should be reset to false")
		}
	})
}

func TestMockNotificationService_SetDeliveryFailure(t *testing.T) {
	t.Run("can toggle delivery failure", func(t *testing.T) {
		m := NewMockNotificationService()

		// Initially succeeds
		err := m.Send(context.Background(), &Notification{Title: "Test 1"})
		if err != nil {
			t.Fatalf("should succeed initially: %v", err)
		}

		// Enable failure
		m.SetDeliveryFailure(true)
		err = m.Send(context.Background(), &Notification{Title: "Test 2"})
		if err != ErrNotificationDeliveryFailed {
			t.Errorf("should fail after enabling, got %v", err)
		}

		// Disable failure
		m.SetDeliveryFailure(false)
		err = m.Send(context.Background(), &Notification{Title: "Test 3"})
		if err != nil {
			t.Errorf("should succeed after disabling: %v", err)
		}
	})
}

func TestMockNotificationService_WithMetadata(t *testing.T) {
	t.Run("preserves metadata", func(t *testing.T) {
		m := NewMockNotificationService()

		notification := &Notification{
			Level:   NotificationInfo,
			Title:   "Trade Alert",
			Message: "Position opened",
			Metadata: map[string]interface{}{
				"symbol":   "AAPL",
				"quantity": 10,
				"price":    150.50,
			},
		}

		m.Send(context.Background(), notification)

		notifications := m.GetNotifications()
		if len(notifications) != 1 {
			t.Fatal("expected 1 notification")
		}

		meta := notifications[0].Metadata
		if meta["symbol"] != "AAPL" {
			t.Errorf("expected symbol AAPL, got %v", meta["symbol"])
		}
		if meta["quantity"] != 10 {
			t.Errorf("expected quantity 10, got %v", meta["quantity"])
		}
	})
}
