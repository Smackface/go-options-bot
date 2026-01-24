package mocks

import (
	"testing"
	"time"
)

func TestDefaultMockConfig(t *testing.T) {
	config := DefaultMockConfig()

	if config.ResponseDelay != 0 {
		t.Errorf("expected ResponseDelay 0, got %v", config.ResponseDelay)
	}
	if config.FailureRate != 0 {
		t.Errorf("expected FailureRate 0, got %v", config.FailureRate)
	}
	if config.FailureError != ErrInjectedFailure {
		t.Errorf("expected FailureError ErrInjectedFailure, got %v", config.FailureError)
	}
	if config.RateLimitEnabled {
		t.Error("expected RateLimitEnabled false")
	}
	if config.RateLimitPerSecond != 100 {
		t.Errorf("expected RateLimitPerSecond 100, got %d", config.RateLimitPerSecond)
	}
}

func TestRateLimiter_Allow(t *testing.T) {
	t.Run("allows requests within limit", func(t *testing.T) {
		rl := NewRateLimiter(10, 5)

		// Should allow burst capacity
		for i := 0; i < 5; i++ {
			if !rl.Allow() {
				t.Errorf("request %d should be allowed within burst", i)
			}
		}
	})

	t.Run("denies requests over limit", func(t *testing.T) {
		rl := NewRateLimiter(10, 2)

		// Exhaust burst
		rl.Allow()
		rl.Allow()

		// Next should be denied
		if rl.Allow() {
			t.Error("request should be denied after exhausting burst")
		}
	})

	t.Run("refills tokens over time", func(t *testing.T) {
		rl := NewRateLimiter(100, 1) // 100 per second, burst of 1

		// Exhaust burst
		rl.Allow()
		if rl.Allow() {
			t.Error("should be denied immediately after exhausting burst")
		}

		// Wait for refill (10ms should give us ~1 token at 100/sec)
		time.Sleep(15 * time.Millisecond)

		if !rl.Allow() {
			t.Error("should be allowed after refill time")
		}
	})

	t.Run("reset restores tokens", func(t *testing.T) {
		rl := NewRateLimiter(10, 5)

		// Exhaust all tokens
		for i := 0; i < 5; i++ {
			rl.Allow()
		}

		// Reset
		rl.Reset()

		// Should have tokens again
		if !rl.Allow() {
			t.Error("should be allowed after reset")
		}
	})
}

func TestFailureInjector_ShouldFail(t *testing.T) {
	t.Run("never fails with zero rate", func(t *testing.T) {
		fi := NewFailureInjector(0, nil)

		for i := 0; i < 100; i++ {
			if fi.ShouldFail() {
				t.Error("should never fail with zero rate")
			}
		}
	})

	t.Run("always fails with 100% rate", func(t *testing.T) {
		fi := NewFailureInjector(1.0, ErrInjectedFailure)

		for i := 0; i < 10; i++ {
			if !fi.ShouldFail() {
				t.Error("should always fail with 100% rate")
			}
		}
	})

	t.Run("uses custom error", func(t *testing.T) {
		customErr := ErrNetworkFailure
		fi := NewFailureInjector(1.0, customErr)
		fi.ShouldFail()

		if fi.GetError() != customErr {
			t.Errorf("expected custom error %v, got %v", customErr, fi.GetError())
		}
	})

	t.Run("tracks statistics", func(t *testing.T) {
		fi := NewFailureInjector(1.0, nil)

		fi.ShouldFail()
		fi.ShouldFail()
		fi.ShouldFail()

		reqCount, failCount, consecutive := fi.Stats()
		if reqCount != 3 {
			t.Errorf("expected 3 requests, got %d", reqCount)
		}
		if failCount != 3 {
			t.Errorf("expected 3 failures, got %d", failCount)
		}
		if consecutive != 3 {
			t.Errorf("expected 3 consecutive failures, got %d", consecutive)
		}
	})

	t.Run("reset clears statistics", func(t *testing.T) {
		fi := NewFailureInjector(1.0, nil)
		fi.ShouldFail()
		fi.ShouldFail()

		fi.Reset()

		reqCount, failCount, _ := fi.Stats()
		if reqCount != 0 || failCount != 0 {
			t.Error("stats should be zero after reset")
		}
	})
}

func TestDeterministicFailureInjector(t *testing.T) {
	t.Run("follows pattern exactly", func(t *testing.T) {
		pattern := []bool{true, false, true, false, false}
		fi := NewDeterministicFailureInjector(pattern, nil)

		for i, expected := range pattern {
			got := fi.ShouldFail()
			if got != expected {
				t.Errorf("request %d: expected %v, got %v", i, expected, got)
			}
		}
	})

	t.Run("wraps around pattern", func(t *testing.T) {
		pattern := []bool{true, false}
		fi := NewDeterministicFailureInjector(pattern, nil)

		// First cycle
		if !fi.ShouldFail() {
			t.Error("first should fail")
		}
		if fi.ShouldFail() {
			t.Error("second should not fail")
		}

		// Second cycle (wraps)
		if !fi.ShouldFail() {
			t.Error("third should fail (wrapped)")
		}
		if fi.ShouldFail() {
			t.Error("fourth should not fail (wrapped)")
		}
	})

	t.Run("empty pattern never fails", func(t *testing.T) {
		fi := NewDeterministicFailureInjector([]bool{}, nil)

		for i := 0; i < 10; i++ {
			if fi.ShouldFail() {
				t.Error("should never fail with empty pattern")
			}
		}
	})
}

func TestCallStats(t *testing.T) {
	t.Run("records method calls", func(t *testing.T) {
		cs := NewCallStats()

		cs.Record("MethodA")
		cs.Record("MethodA")
		cs.Record("MethodB", "arg1", 42)

		if cs.GetCallCount("MethodA") != 2 {
			t.Errorf("expected 2 calls to MethodA, got %d", cs.GetCallCount("MethodA"))
		}
		if cs.GetCallCount("MethodB") != 1 {
			t.Errorf("expected 1 call to MethodB, got %d", cs.GetCallCount("MethodB"))
		}
		if cs.GetCallCount("MethodC") != 0 {
			t.Errorf("expected 0 calls to MethodC, got %d", cs.GetCallCount("MethodC"))
		}
	})

	t.Run("tracks last call time", func(t *testing.T) {
		cs := NewCallStats()

		before := time.Now()
		cs.Record("TestMethod")
		after := time.Now()

		lastCalled := cs.GetLastCalled("TestMethod")
		if lastCalled.Before(before) || lastCalled.After(after) {
			t.Error("last called time should be between before and after")
		}
	})

	t.Run("stores last arguments", func(t *testing.T) {
		cs := NewCallStats()

		cs.Record("MyMethod", "hello", 123, true)

		args := cs.GetLastArgs("MyMethod")
		if len(args) != 3 {
			t.Fatalf("expected 3 args, got %d", len(args))
		}
		if args[0] != "hello" {
			t.Errorf("expected first arg 'hello', got %v", args[0])
		}
		if args[1] != 123 {
			t.Errorf("expected second arg 123, got %v", args[1])
		}
		if args[2] != true {
			t.Errorf("expected third arg true, got %v", args[2])
		}
	})

	t.Run("calculates total calls", func(t *testing.T) {
		cs := NewCallStats()

		cs.Record("A")
		cs.Record("B")
		cs.Record("A")
		cs.Record("C")

		if cs.GetTotalCalls() != 4 {
			t.Errorf("expected 4 total calls, got %d", cs.GetTotalCalls())
		}
	})

	t.Run("reset clears all stats", func(t *testing.T) {
		cs := NewCallStats()

		cs.Record("Method1")
		cs.Record("Method2")

		cs.Reset()

		if cs.GetTotalCalls() != 0 {
			t.Error("total calls should be 0 after reset")
		}
		if cs.GetCallCount("Method1") != 0 {
			t.Error("Method1 count should be 0 after reset")
		}
	})
}
