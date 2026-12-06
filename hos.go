package hos

import (
	"errors"
	"math"
)

// CycleRule selects either the 60-hour/7-day or 70-hour/8-day FMCSA cycle.
type CycleRule int

const (
	Cycle60Hour7Day CycleRule = 60
	Cycle70Hour8Day CycleRule = 70
)

// ShiftState captures current property-carrying driver duty-clock consumption.
type ShiftState struct {
	DrivingHoursUsed         float64   // Max 11.0h per 49 CFR 395.3(a)(3)(i)
	WindowHoursElapsed       float64   // Max 14.0h per 49 CFR 395.3(a)(2)
	DrivingSinceLast30mBreak float64   // Break required after 8.0h cumulative driving
	PriorDaysOnDuty          []float64 // Previous 6 days (60h/7d) or 7 days (70h/8d), oldest first
	TodayOnDutyHours         float64   // Total driving + on-duty not driving today
	Cycle                    CycleRule // Cycle60Hour7Day or Cycle70Hour8Day
}

// ClockStatus summarizes remaining legal driving time and dispatch compliance violations.
type ClockStatus struct {
	RemainingDriveHours   float64  `json:"remaining_drive_hours"`
	RemainingWindowHours  float64  `json:"remaining_window_hours"`
	RemainingCycleHours   float64  `json:"remaining_cycle_hours"`
	RemainingBeforeBreak  float64  `json:"remaining_before_break_hours"`
	EffectiveLegalDrive   float64  `json:"effective_legal_drive_hours"`
	TomorrowMidnightRecap float64  `json:"tomorrow_midnight_recap_hours"`
	Needs30MinBreak       bool     `json:"needs_30_min_break"`
	Violations            []string `json:"violations"`
}

// SplitSleeperInput models a qualifying 8/2 or 7/3 split sleeper berth pair under 49 CFR 395.1(g).
type SplitSleeperInput struct {
	LongBerthHours  float64 // Must be >= 7.0h in sleeper berth
	ShortRestHours  float64 // Must be >= 2.0h off-duty or sleeper; Long + Short must be >= 10.0h
	PreSplitDrive   float64 // Driving hours consumed prior to first qualifying period
	PreSplitWindow  float64 // Non-paused window hours elapsed prior to first qualifying period
}

// SplitSleeperResult reports whether a split pair qualifies and recalculated clocks after the first split.
type SplitSleeperResult struct {
	Qualifies              bool    `json:"qualifies"`
	Pattern                string  `json:"pattern"` // "8/2", "7/3", or "INVALID"
	RemainingDriveAfter    float64 `json:"remaining_drive_after_split"`
	RemainingWindowAfter   float64 `json:"remaining_window_after_split"`
	WindowPausedHours      float64 `json:"window_paused_hours"`
}

func round2(v float64) float64 {
	return math.Round(v*100.0) / 100.0
}

// EvaluateClocks computes remaining 11h drive, 14h window, 30m break, and
// 60h/7d or 70h/8d rolling cycle hours plus midnight recap availability.
func EvaluateClocks(s ShiftState) (ClockStatus, error) {
	if s.DrivingHoursUsed < 0 || s.WindowHoursElapsed < 0 || s.DrivingSinceLast30mBreak < 0 || s.TodayOnDutyHours < 0 {
		return ClockStatus{}, errors.New("hours values must be non-negative")
	}
	cycleLimit := 70.0
	windowDays := 7
	if s.Cycle == Cycle60Hour7Day {
		cycleLimit = 60.0
		windowDays = 6
	}

	usedPrior := 0.0
	startIdx := 0
	if len(s.PriorDaysOnDuty) > windowDays {
		startIdx = len(s.PriorDaysOnDuty) - windowDays
	}
	priorSlice := s.PriorDaysOnDuty[startIdx:]
	for _, h := range priorSlice {
		if h > 0 {
			usedPrior += h
		}
	}
	recap := 0.0
	if len(priorSlice) == windowDays {
		recap = priorSlice[0]
	}

	remDrive := math.Max(0, 11.0-s.DrivingHoursUsed)
	remWindow := math.Max(0, 14.0-s.WindowHoursElapsed)
	remCycle := math.Max(0, cycleLimit-(usedPrior+s.TodayOnDutyHours))
	remBreak := math.Max(0, 8.0-s.DrivingSinceLast30mBreak)
	effective := math.Min(math.Min(remDrive, remWindow), math.Min(remCycle, remBreak))

	violations := []string{}
	if s.DrivingHoursUsed > 11.0 {
		violations = append(violations, "49_CFR_395_3_A3_EXCEEDED_11H_DRIVING")
	}
	if s.WindowHoursElapsed > 14.0 {
		violations = append(violations, "49_CFR_395_3_A2_EXCEEDED_14H_WINDOW")
	}
	if s.DrivingSinceLast30mBreak > 8.0 {
		violations = append(violations, "49_CFR_395_3_A3_II_30M_BREAK_OVERDUE")
	}
	if usedPrior+s.TodayOnDutyHours > cycleLimit {
		violations = append(violations, "49_CFR_395_3_B_EXCEEDED_CYCLE_LIMIT")
	}

	return ClockStatus{
		RemainingDriveHours:   round2(remDrive),
		RemainingWindowHours:  round2(remWindow),
		RemainingCycleHours:   round2(remCycle),
		RemainingBeforeBreak:  round2(remBreak),
		EffectiveLegalDrive:   round2(effective),
		TomorrowMidnightRecap: round2(recap),
		Needs30MinBreak:       s.DrivingSinceLast30mBreak >= 8.0,
		Violations:            violations,
	}, nil
}

// QualifiesFor34HourRestart reports whether consecutive off-duty/sleeper hours satisfy 49 CFR 395.3(c).
func QualifiesFor34HourRestart(consecutiveOffDutyHours float64) bool {
	return consecutiveOffDutyHours >= 34.0
}

// EvaluateSplitSleeper validates a 49 CFR 395.1(g) 8/2 or 7/3 split sleeper berth
// pair and returns remaining drive and paused-window clocks.
func EvaluateSplitSleeper(in SplitSleeperInput) SplitSleeperResult {
	if in.LongBerthHours < 7.0 || in.ShortRestHours < 2.0 || (in.LongBerthHours+in.ShortRestHours) < 10.0 {
		return SplitSleeperResult{Qualifies: false, Pattern: "INVALID"}
	}
	pattern := "7/3"
	if in.LongBerthHours >= 8.0 {
		pattern = "8/2"
	}
	return SplitSleeperResult{
		Qualifies:            true,
		Pattern:              pattern,
		RemainingDriveAfter:  round2(math.Max(0, 11.0-in.PreSplitDrive)),
		RemainingWindowAfter: round2(math.Max(0, 14.0-in.PreSplitWindow)),
		WindowPausedHours:    round2(in.LongBerthHours + in.ShortRestHours),
	}
}
