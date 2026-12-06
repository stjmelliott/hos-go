package hos_test

import (
	"fmt"
	"testing"

	"github.com/stjmelliott/hos-go"
)

func TestEvaluateClocks70HourCycle(t *testing.T) {
	st, err := hos.EvaluateClocks(hos.ShiftState{
		DrivingHoursUsed:         5.5,
		WindowHoursElapsed:       7.0,
		DrivingSinceLast30mBreak: 5.5,
		PriorDaysOnDuty:          []float64{9.0, 8.5, 10.0, 8.0, 9.5, 8.0, 7.0},
		TodayOnDutyHours:         6.5,
		Cycle:                    hos.Cycle70Hour8Day,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if st.RemainingBeforeBreak != 2.5 || st.RemainingCycleHours != 3.5 || st.EffectiveLegalDrive != 2.5 || st.TomorrowMidnightRecap != 9.0 {
		t.Fatalf("unexpected clock calculation: %+v", st)
	}
	if len(st.Violations) != 0 {
		t.Fatalf("expected 0 violations, got %+v", st.Violations)
	}
}

func TestSplitSleeper73And34Restart(t *testing.T) {
	sp := hos.EvaluateSplitSleeper(hos.SplitSleeperInput{
		LongBerthHours: 7.0,
		ShortRestHours: 3.0,
		PreSplitDrive:  6.0,
		PreSplitWindow: 7.5,
	})
	if !sp.Qualifies || sp.Pattern != "7/3" || sp.RemainingDriveAfter != 5.0 || sp.RemainingWindowAfter != 6.5 {
		t.Fatalf("unexpected split sleeper result: %+v", sp)
	}
	if !hos.QualifiesFor34HourRestart(34.0) || hos.QualifiesFor34HourRestart(33.5) {
		t.Fatalf("unexpected 34-hour restart logic")
	}
}

func ExampleEvaluateClocks() {
	st, _ := hos.EvaluateClocks(hos.ShiftState{
		DrivingHoursUsed:         4.0,
		WindowHoursElapsed:       5.0,
		DrivingSinceLast30mBreak: 4.0,
		PriorDaysOnDuty:          []float64{8, 8, 8, 8, 8, 8, 8},
		TodayOnDutyHours:         5.0,
		Cycle:                    hos.Cycle70Hour8Day,
	})
	fmt.Printf("effective_drive=%.1f cycle_rem=%.1f recap=%.1f\n",
		st.EffectiveLegalDrive, st.RemainingCycleHours, st.TomorrowMidnightRecap)
	// Output:
	// effective_drive=4.0 cycle_rem=9.0 recap=8.0
}
