package quiz

import (
	"math"
	"testing"
	"time"
)

func TestCalculateSRS_firstCorrect(t *testing.T) {
	state := SRSState{EasinessFactor: 2.5, TotalReviews: 0}
	result := CalculateSRS(state, true)

	if result.EasinessFactor != 2.5 {
		t.Errorf("EF should remain 2.5 on correct, got %f", result.EasinessFactor)
	}
	if result.Interval != 1 {
		t.Errorf("first correct interval should be 1 day, got %d", result.Interval)
	}
	if result.ConsecutiveCorrect != 1 {
		t.Errorf("consecutive correct should be 1, got %d", result.ConsecutiveCorrect)
	}
	if result.TotalReviews != 1 {
		t.Errorf("total reviews should be 1, got %d", result.TotalReviews)
	}
	if result.NextReview.Before(time.Now().Add(23 * time.Hour)) {
		t.Error("next review should be roughly 1 day from now")
	}
}

func TestCalculateSRS_secondCorrect(t *testing.T) {
	state := SRSState{
		EasinessFactor:     2.5,
		Interval:           1,
		ConsecutiveCorrect: 1,
		TotalReviews:       1,
	}
	result := CalculateSRS(state, true)

	if result.Interval != 6 {
		t.Errorf("second correct interval should be 6 days, got %d", result.Interval)
	}
	if result.ConsecutiveCorrect != 2 {
		t.Errorf("consecutive correct should be 2, got %d", result.ConsecutiveCorrect)
	}
}

func TestCalculateSRS_thirdCorrect(t *testing.T) {
	state := SRSState{
		EasinessFactor:     2.5,
		Interval:           6,
		ConsecutiveCorrect: 2,
		TotalReviews:       2,
	}
	result := CalculateSRS(state, true)

	expected := int(math.Round(6 * 2.5)) // 15
	if result.Interval != expected {
		t.Errorf("third correct interval should be %d (6*2.5), got %d", expected, result.Interval)
	}
	if result.ConsecutiveCorrect != 3 {
		t.Errorf("consecutive correct should be 3, got %d", result.ConsecutiveCorrect)
	}
}

func TestCalculateSRS_incorrect(t *testing.T) {
	state := SRSState{
		EasinessFactor:     2.5,
		Interval:           15,
		ConsecutiveCorrect: 5,
		TotalReviews:       10,
	}
	result := CalculateSRS(state, false)

	if result.Interval != 1 {
		t.Errorf("incorrect should reset interval to 1, got %d", result.Interval)
	}
	if result.ConsecutiveCorrect != 0 {
		t.Errorf("consecutive correct should reset to 0, got %d", result.ConsecutiveCorrect)
	}
	if result.EasinessFactor >= 2.5 {
		t.Errorf("EF should decrease on incorrect, got %f", result.EasinessFactor)
	}
}

func TestCalculateSRS_efFloor(t *testing.T) {
	state := SRSState{
		EasinessFactor:     MinEF, // already at minimum
		Interval:           30,
		ConsecutiveCorrect: 3,
		TotalReviews:       5,
	}
	result := CalculateSRS(state, false)

	if result.EasinessFactor < MinEF {
		t.Errorf("EF should not go below %f, got %f", MinEF, result.EasinessFactor)
	}
	// Incorrect at min EF should still work
	if result.Interval != 1 {
		t.Errorf("interval should reset to 1 even at min EF, got %d", result.Interval)
	}
}

func TestCalculateSRS_maxInterval(t *testing.T) {
	state := SRSState{
		EasinessFactor:     2.5,
		Interval:           170, // close to max
		ConsecutiveCorrect: 10,
		TotalReviews:       10,
	}
	result := CalculateSRS(state, true)

	if result.Interval > MaxInterval {
		t.Errorf("interval should not exceed %d, got %d", MaxInterval, result.Interval)
	}
}

func TestCalculateSRS_recoveryAfterIncorrect(t *testing.T) {
	state := SRSState{
		EasinessFactor:     2.5,
		Interval:           30,
		ConsecutiveCorrect: 4,
		TotalReviews:       5,
	}
	// Got it wrong
	r1 := CalculateSRS(state, false)
	if r1.Interval != 1 || r1.ConsecutiveCorrect != 0 {
		t.Fatal("incorrect should reset")
	}

	// Got it right again
	r2 := CalculateSRS(r1, true)
	if r2.Interval != 1 {
		t.Errorf("first correct after reset should give 1 day interval, got %d", r2.Interval)
	}
	if r2.ConsecutiveCorrect != 1 {
		t.Errorf("consecutive correct should be 1 after recovery, got %d", r2.ConsecutiveCorrect)
	}

	// Got it right again
	r3 := CalculateSRS(r2, true)
	if r3.Interval != 6 {
		t.Errorf("second correct after reset should give 6 day interval, got %d", r3.Interval)
	}
}

func TestCalculateSRS_initialZeroState(t *testing.T) {
	state := SRSState{} // zero value
	result := CalculateSRS(state, true)

	if result.EasinessFactor != InitialEF {
		t.Errorf("initial EF should be %f, got %f", InitialEF, result.EasinessFactor)
	}
	if result.Interval != 1 {
		t.Errorf("first interval should be 1, got %d", result.Interval)
	}
}

func TestCalculateSRS_efCalculation(t *testing.T) {
	tests := []struct {
		name     string
		current  float64
		correct  bool
		expected float64
	}{
		{"correct preserves EF", 2.5, true, 2.5},
		{"correct at high EF", 3.0, true, 3.0},
		{"incorrect drops EF", 2.5, false, 1.7},
		{"incorrect at high EF", 3.0, false, 2.2},
		{"incorrect at very high EF", 4.0, false, 3.2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			state := SRSState{
				EasinessFactor:     tc.current,
				Interval:           30,
				ConsecutiveCorrect: 5,
				TotalReviews:       5,
			}
			result := CalculateSRS(state, tc.correct)
			if math.Abs(result.EasinessFactor-tc.expected) > 0.001 {
				t.Errorf("EF = %f, want %f", result.EasinessFactor, tc.expected)
			}
		})
	}
}
