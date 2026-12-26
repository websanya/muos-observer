package muos

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/websanya/muos-observer/internal/model"
)

const (
	realUserspaceMetrics = "2026-12-14 14:42:50 Suspend metrics: elapsed=593s capacity=97->94(delta=-3) charge=3104000->3008000(delta=-96000) average_current=582799uA voltage=3998000->3998000 residency=0.000000000 0.000000000"
	realUserspaceWoke    = "2026-12-14 14:42:50 Woke from sleep: no counted source (irq unknown unnamed) fired: rtc axp2202_irq_chip "
	realSupernovaMetrics = "2026-12-17 16:52:39 Suspend metrics: elapsed=185s capacity=47->46(delta=-1) charge=1504000->1472000(delta=-32000) average_current=622702uA voltage=3644000->3654000 residency=0.000000000 0.000000000"
	realSupernovaWoke    = "2026-12-17 16:52:39 Woke from sleep: no counted source (irq unknown unnamed) fired: axp2202_irq_chip axp20x-pek-dbf "
	realS3Metrics        = "2026-12-26 10:58:15 Suspend metrics: elapsed=29s capacity=58->58(delta=0) charge=1856000->1856000(delta=0) average_current=0uA voltage=3810000->3808000 residency=2.115457945 24.439159728"
	realS3Woke           = "2026-12-26 10:58:15 Woke from sleep: no counted source (irq unknown unnamed) fired: rtc "
)

func TestParseWakeTraceRealUserspace(t *testing.T) {
	recs := ParseWakeTraceRaw(realUserspaceMetrics + "\n" + realUserspaceWoke)
	if len(recs) != 1 {
		t.Fatalf("want 1 record, got %d", len(recs))
	}
	r := recs[0]
	if r.LoggedAtText != "2026-12-14 14:42:50" {
		t.Errorf("logged_at_text = %q", r.LoggedAtText)
	}
	wantAt, err := time.Parse("2006-01-02 15:04:05", "2026-12-14 14:42:50")
	if err != nil {
		t.Fatal(err)
	}
	if r.LoggedAt != wantAt.UTC().Unix() {
		t.Errorf("logged_at = %d, want %d", r.LoggedAt, wantAt.UTC().Unix())
	}
	if r.ElapsedS != 593 {
		t.Errorf("elapsed_s = %d", r.ElapsedS)
	}
	if r.CapacityBeforePct == nil || *r.CapacityBeforePct != 97 {
		t.Errorf("capacity_before_pct = %v", r.CapacityBeforePct)
	}
	if r.CapacityAfterPct == nil || *r.CapacityAfterPct != 94 {
		t.Errorf("capacity_after_pct = %v", r.CapacityAfterPct)
	}
	if r.CapacityDeltaPct == nil || *r.CapacityDeltaPct != -3 {
		t.Errorf("capacity_delta_pct = %v", r.CapacityDeltaPct)
	}
	if r.AverageCurrentMA == nil || math.Abs(*r.AverageCurrentMA-582.8) > 1e-9 {
		t.Errorf("average_current_ma = %v, want 582.8", r.AverageCurrentMA)
	}
	if r.VoltageBeforeMV == nil || *r.VoltageBeforeMV != 3998 {
		t.Errorf("voltage_before_mv = %v", r.VoltageBeforeMV)
	}
	if r.VoltageAfterMV == nil || *r.VoltageAfterMV != 3998 {
		t.Errorf("voltage_after_mv = %v", r.VoltageAfterMV)
	}
	if r.SuspendResumeS == nil || *r.SuspendResumeS != 0 {
		t.Errorf("suspend_resume_s = %v", r.SuspendResumeS)
	}
	if r.KernelResidencyS == nil || *r.KernelResidencyS != 0 {
		t.Errorf("kernel_residency_s = %v", r.KernelResidencyS)
	}
	if r.SleepMode != model.SleepModeUserspace {
		t.Errorf("sleep_mode = %q, want %q", r.SleepMode, model.SleepModeUserspace)
	}
	if r.WakeSources != "no counted source" {
		t.Errorf("wake_sources = %q", r.WakeSources)
	}
	if r.WakeIRQ != "unknown unnamed" {
		t.Errorf("wake_irq = %q", r.WakeIRQ)
	}
	wantFired := []string{"rtc", "axp2202_irq_chip"}
	if !reflect.DeepEqual(r.FiredIRQs, wantFired) {
		t.Errorf("fired_irqs = %v, want %v", r.FiredIRQs, wantFired)
	}
}

func TestParseWakeTraceRealSupernova(t *testing.T) {
	recs := ParseWakeTraceRaw(realSupernovaMetrics + "\n" + realSupernovaWoke)
	if len(recs) != 1 {
		t.Fatalf("want 1 record, got %d", len(recs))
	}
	r := recs[0]
	if r.ElapsedS != 185 {
		t.Errorf("elapsed_s = %d", r.ElapsedS)
	}
	if r.AverageCurrentMA == nil || math.Abs(*r.AverageCurrentMA-622.7) > 1e-9 {
		t.Errorf("average_current_ma = %v, want 622.7", r.AverageCurrentMA)
	}
	if r.VoltageBeforeMV == nil || *r.VoltageBeforeMV != 3644 {
		t.Errorf("voltage_before_mv = %v", r.VoltageBeforeMV)
	}
	if r.VoltageAfterMV == nil || *r.VoltageAfterMV != 3654 {
		t.Errorf("voltage_after_mv = %v", r.VoltageAfterMV)
	}
	if r.SleepMode != model.SleepModeUserspace {
		t.Errorf("sleep_mode = %q, want %q", r.SleepMode, model.SleepModeUserspace)
	}
	wantFired := []string{"axp2202_irq_chip", "axp20x-pek-dbf"}
	if !reflect.DeepEqual(r.FiredIRQs, wantFired) {
		t.Errorf("fired_irqs = %v, want %v", r.FiredIRQs, wantFired)
	}
}

func TestParseWakeTraceRealKernelS3(t *testing.T) {
	recs := ParseWakeTraceRaw(realS3Metrics + "\n" + realS3Woke)
	if len(recs) != 1 {
		t.Fatalf("want 1 record, got %d", len(recs))
	}
	r := recs[0]
	if r.SleepMode != model.SleepModeKernelS3 {
		t.Errorf("sleep_mode = %q, want %q", r.SleepMode, model.SleepModeKernelS3)
	}
	if r.SuspendResumeS == nil || math.Abs(*r.SuspendResumeS-2.115457945) > 1e-9 {
		t.Errorf("suspend_resume_s = %v", r.SuspendResumeS)
	}
	if r.KernelResidencyS == nil || math.Abs(*r.KernelResidencyS-24.439159728) > 1e-9 {
		t.Errorf("kernel_residency_s = %v", r.KernelResidencyS)
	}
	if r.AverageCurrentMA == nil || *r.AverageCurrentMA != 0 {
		t.Errorf("average_current_ma = %v, want non-nil 0", r.AverageCurrentMA)
	}
	if r.CapacityBeforePct == nil || *r.CapacityBeforePct != 58 {
		t.Errorf("capacity_before_pct = %v", r.CapacityBeforePct)
	}
	if r.CapacityDeltaPct == nil || *r.CapacityDeltaPct != 0 {
		t.Errorf("capacity_delta_pct = %v", r.CapacityDeltaPct)
	}
	if r.VoltageBeforeMV == nil || *r.VoltageBeforeMV != 3810 {
		t.Errorf("voltage_before_mv = %v", r.VoltageBeforeMV)
	}
	if r.VoltageAfterMV == nil || *r.VoltageAfterMV != 3808 {
		t.Errorf("voltage_after_mv = %v", r.VoltageAfterMV)
	}
	if r.WakeSources != "no counted source" || r.WakeIRQ != "unknown unnamed" {
		t.Errorf("wake pair = %q / %q", r.WakeSources, r.WakeIRQ)
	}
	if !reflect.DeepEqual(r.FiredIRQs, []string{"rtc"}) {
		t.Errorf("fired_irqs = %v, want [rtc]", r.FiredIRQs)
	}
}

func TestParseWakeTraceSingleFloatResidency(t *testing.T) {
	lines := []string{
		"2026-12-26 11:00:00 Suspend metrics: elapsed=90s capacity=50->49(delta=-1) charge=1000000->990000(delta=-10000) average_current=120000uA voltage=3800000->3800000 residency=12.5",
		"2026-12-26 11:01:00 Suspend metrics: elapsed=30s capacity=50->50(delta=0) charge=1000000->1000000(delta=0) average_current=0uA voltage=3800000->3800000 residency=0",
	}
	recs := ParseWakeTraceLines(lines)
	if len(recs) != 2 {
		t.Fatalf("want 2 records, got %d", len(recs))
	}
	if recs[0].SuspendResumeS != nil {
		t.Errorf("single float: suspend_resume_s should be nil, got %v", *recs[0].SuspendResumeS)
	}
	if recs[0].KernelResidencyS == nil || *recs[0].KernelResidencyS != 12.5 {
		t.Errorf("single float: kernel_residency_s = %v, want 12.5", recs[0].KernelResidencyS)
	}
	if recs[0].SleepMode != model.SleepModeKernelS3 {
		t.Errorf("single float: sleep_mode = %q, want %q", recs[0].SleepMode, model.SleepModeKernelS3)
	}
	if recs[1].KernelResidencyS == nil || *recs[1].KernelResidencyS != 0 {
		t.Errorf("single zero float: kernel_residency_s = %v, want 0", recs[1].KernelResidencyS)
	}
	if recs[1].SleepMode != model.SleepModeUserspace {
		t.Errorf("single zero float: sleep_mode = %q, want %q", recs[1].SleepMode, model.SleepModeUserspace)
	}
}

func TestParseWakeTraceUnavailableFields(t *testing.T) {
	line := "2026-12-26 12:00:00 Suspend metrics: elapsed=42s capacity=unavailable charge=unavailable average_current=unavailable voltage=unavailable residency=unavailable"
	recs := ParseWakeTraceRaw(line)
	if len(recs) != 1 {
		t.Fatalf("want 1 record, got %d", len(recs))
	}
	r := recs[0]
	if r.ElapsedS != 42 {
		t.Errorf("elapsed_s = %d", r.ElapsedS)
	}
	if r.CapacityBeforePct != nil || r.CapacityAfterPct != nil || r.CapacityDeltaPct != nil {
		t.Errorf("capacity should be nil, got %v/%v/%v", r.CapacityBeforePct, r.CapacityAfterPct, r.CapacityDeltaPct)
	}
	if r.AverageCurrentMA != nil {
		t.Errorf("average_current_ma should be nil, got %v", *r.AverageCurrentMA)
	}
	if r.VoltageBeforeMV != nil || r.VoltageAfterMV != nil {
		t.Errorf("voltage should be nil, got %v/%v", r.VoltageBeforeMV, r.VoltageAfterMV)
	}
	if r.SuspendResumeS != nil || r.KernelResidencyS != nil {
		t.Errorf("residency should be nil, got %v/%v", r.SuspendResumeS, r.KernelResidencyS)
	}
	if r.SleepMode != model.SleepModeUnknown {
		t.Errorf("sleep_mode = %q, want %q", r.SleepMode, model.SleepModeUnknown)
	}
}

func TestParseWakeTracePartialUnavailable(t *testing.T) {
	line := "2026-12-26 12:05:00 Suspend metrics: elapsed=60s capacity=unavailable charge=unavailable average_current=250000uA voltage=3900000->3900000 residency=0.5 0"
	recs := ParseWakeTraceRaw(line)
	if len(recs) != 1 {
		t.Fatalf("want 1 record, got %d", len(recs))
	}
	r := recs[0]
	if r.CapacityBeforePct != nil || r.CapacityAfterPct != nil || r.CapacityDeltaPct != nil {
		t.Errorf("capacity should be nil, got %v/%v/%v", r.CapacityBeforePct, r.CapacityAfterPct, r.CapacityDeltaPct)
	}
	if r.AverageCurrentMA == nil || math.Abs(*r.AverageCurrentMA-250) > 1e-9 {
		t.Errorf("average_current_ma = %v, want 250", r.AverageCurrentMA)
	}
	if r.KernelResidencyS == nil || *r.KernelResidencyS != 0 {
		t.Errorf("kernel_residency_s = %v, want 0", r.KernelResidencyS)
	}
	if r.SleepMode != model.SleepModeUserspace {
		t.Errorf("sleep_mode = %q, want %q", r.SleepMode, model.SleepModeUserspace)
	}
}

func TestParseWakeTraceMalformedSkipped(t *testing.T) {
	lines := []string{
		"",
		"   ",
		"Dec 26 12:00:00 kernel: something unrelated",
		"2026-12-26 12:00:00 Woke from sleep: no counted source (irq rtc) fired: rtc",
		"2026-12-26 12:00:00 Suspend metrics:",
		"2026-12-26 12:00:00 Suspend metrics: elapsed=abcs capacity=50->50(delta=0)",
		"2026-12-26 12:00:00 Suspend metrics: elapsed=10s",
	}
	recs := ParseWakeTraceLines(lines)
	if len(recs) != 1 {
		t.Fatalf("want 1 record (only the minimal metrics line), got %d: %+v", len(recs), recs)
	}
	if recs[0].ElapsedS != 10 {
		t.Errorf("elapsed_s = %d", recs[0].ElapsedS)
	}
	if recs[0].SleepMode != model.SleepModeUnknown {
		t.Errorf("sleep_mode = %q, want %q", recs[0].SleepMode, model.SleepModeUnknown)
	}
	if recs[0].LoggedAtText != "2026-12-26 12:00:00" {
		t.Errorf("logged_at_text = %q", recs[0].LoggedAtText)
	}
}

func TestParseWakeTracePairingTolerance(t *testing.T) {
	metrics := "2026-12-26 10:00:00 Suspend metrics: elapsed=60s capacity=50->49(delta=-1) charge=1000000->990000(delta=-10000) average_current=100000uA voltage=3800000->3800000 residency=0 0"

	paired := ParseWakeTraceLines([]string{
		metrics,
		"2026-12-26 10:00:05 Woke from sleep: rtc alarm (irq rtc) fired: rtc",
	})
	if len(paired) != 1 || paired[0].WakeSources != "rtc alarm" || len(paired[0].FiredIRQs) != 1 {
		t.Fatalf("woke at +5s should pair: %+v", paired)
	}

	unpaired := ParseWakeTraceLines([]string{
		metrics,
		"2026-12-26 10:00:06 Woke from sleep: rtc alarm (irq rtc) fired: rtc",
	})
	if len(unpaired) != 1 || unpaired[0].WakeSources != "" || unpaired[0].FiredIRQs != nil {
		t.Fatalf("woke at +6s should not pair: %+v", unpaired)
	}

	leading := ParseWakeTraceLines([]string{
		"2026-12-26 09:59:58 Woke from sleep: rtc alarm (irq rtc) fired: rtc",
		metrics,
	})
	if len(leading) != 1 || leading[0].WakeSources != "" {
		t.Fatalf("woke line preceding any metrics record should be dropped: %+v", leading)
	}
}

func TestParseWakeTracePairingExactText(t *testing.T) {
	lines := []string{
		"not-a-real-timestamp Suspend metrics: elapsed=60s capacity=50->49(delta=-1) charge=1000000->990000(delta=-10000) average_current=100000uA voltage=3800000->3800000 residency=0 0",
		"not-a-real-timestamp Woke from sleep: rtc alarm (irq rtc) fired: rtc",
	}
	recs := ParseWakeTraceLines(lines)
	if len(recs) != 1 {
		t.Fatalf("want 1 record, got %d", len(recs))
	}
	if recs[0].LoggedAt != 0 {
		t.Errorf("logged_at should be 0 for an invalid timestamp, got %d", recs[0].LoggedAt)
	}
	if recs[0].WakeSources != "rtc alarm" {
		t.Errorf("exact text match should pair: %+v", recs[0])
	}
}

func TestParseWakeTraceFiredNone(t *testing.T) {
	lines := []string{
		"2026-12-26 10:00:00 Suspend metrics: elapsed=60s capacity=50->49(delta=-1) charge=1000000->990000(delta=-10000) average_current=100000uA voltage=3800000->3800000 residency=0 0",
		"2026-12-26 10:00:00 Woke from sleep: no counted source (irq unknown unnamed) fired: none",
	}
	recs := ParseWakeTraceLines(lines)
	if len(recs) != 1 {
		t.Fatalf("want 1 record, got %d", len(recs))
	}
	if len(recs[0].FiredIRQs) != 0 {
		t.Errorf("fired_irqs should be empty for 'none', got %v", recs[0].FiredIRQs)
	}
	if recs[0].WakeIRQ != "unknown unnamed" {
		t.Errorf("wake_irq = %q", recs[0].WakeIRQ)
	}
}

func TestParseWakeTraceCaps(t *testing.T) {
	line := "2026-12-26 10:00:00 Suspend metrics: elapsed=60s capacity=50->49(delta=-1) charge=1000000->990000(delta=-10000) average_current=100000uA voltage=3800000->3800000 residency=1.0 2.0"

	var lines []string
	for i := 0; i < MaxWakeTraceLines+200; i++ {
		lines = append(lines, line)
	}
	if recs := ParseWakeTraceLines(lines); len(recs) != MaxWakeTraceLines {
		t.Errorf("line cap: want %d records, got %d", MaxWakeTraceLines, len(recs))
	}

	raw := strings.Join(lines, "\n")
	if len(raw) <= MaxWakeTraceBytes {
		t.Fatalf("fixture must exceed %d bytes, got %d", MaxWakeTraceBytes, len(raw))
	}
	if recs := ParseWakeTraceRaw(raw); len(recs) != MaxWakeTraceLines {
		t.Errorf("byte+line cap: want %d records, got %d", MaxWakeTraceLines, len(recs))
	}

	huge := strings.Repeat("x", MaxWakeTraceBytes+16)
	if recs := ParseWakeTraceRaw(huge); len(recs) != 0 {
		t.Errorf("oversized single line should yield no records, got %d", len(recs))
	}
}

func TestParseWakeTraceRejectsNonFiniteAndNegative(t *testing.T) {
	// average_current: non-finite / overflow values must yield nil, not NaN/Inf.
	for _, v := range []string{"inf", "-inf", "nan", "1e999"} {
		line := fmt.Sprintf("2026-12-26 12:00:00 Suspend metrics: elapsed=60s capacity=50->50(delta=0) average_current=%suA voltage=3800000->3800000 residency=1.0 2.0", v)
		recs := ParseWakeTraceRaw(line)
		if len(recs) != 1 {
			t.Fatalf("average_current=%s: want 1 record, got %d", v, len(recs))
		}
		if recs[0].AverageCurrentMA != nil {
			t.Errorf("average_current=%suA should be nil, got %v", v, *recs[0].AverageCurrentMA)
		}
	}

	// residency: non-finite, overflow, negative, and ambiguous trailing tokens.
	for _, v := range []string{"inf", "-inf", "nan", "1e999", "-2.0", "2.0 -1.0", "2.1 unavailable"} {
		line := fmt.Sprintf("2026-12-26 12:00:00 Suspend metrics: elapsed=60s capacity=50->50(delta=0) average_current=100000uA voltage=3800000->3800000 residency=%s", v)
		recs := ParseWakeTraceRaw(line)
		if len(recs) != 1 {
			t.Fatalf("residency=%q: want 1 record, got %d", v, len(recs))
		}
		if recs[0].SuspendResumeS != nil || recs[0].KernelResidencyS != nil {
			t.Errorf("residency=%q: want nil/nil, got %v/%v", v, recs[0].SuspendResumeS, recs[0].KernelResidencyS)
		}
		if recs[0].SleepMode != model.SleepModeUnknown {
			t.Errorf("residency=%q: sleep_mode = %q, want %q", v, recs[0].SleepMode, model.SleepModeUnknown)
		}
	}

	// Negative elapsed rejects the whole record.
	line := "2026-12-26 12:00:00 Suspend metrics: elapsed=-5s capacity=50->50(delta=0) average_current=100000uA voltage=3800000->3800000 residency=1.0 2.0"
	if recs := ParseWakeTraceRaw(line); len(recs) != 0 {
		t.Errorf("negative elapsed should be rejected, got %d records", len(recs))
	}
}

func TestParseWakeTraceIRQClauseWithoutSource(t *testing.T) {
	lines := []string{
		"2026-12-26 10:00:00 Suspend metrics: elapsed=60s capacity=50->50(delta=0) average_current=100000uA voltage=3800000->3800000 residency=1.0 2.0",
		"2026-12-26 10:00:00 Woke from sleep: (irq 275 rtc) fired: rtc",
	}
	recs := ParseWakeTraceLines(lines)
	if len(recs) != 1 {
		t.Fatalf("want 1 record, got %d", len(recs))
	}
	if recs[0].WakeIRQ != "275 rtc" {
		t.Errorf("wake_irq = %q, want %q", recs[0].WakeIRQ, "275 rtc")
	}
	if recs[0].WakeSources != "" {
		t.Errorf("wake_sources = %q, want empty", recs[0].WakeSources)
	}
	if !reflect.DeepEqual(recs[0].FiredIRQs, []string{"rtc"}) {
		t.Errorf("fired_irqs = %v, want [rtc]", recs[0].FiredIRQs)
	}
}

func TestParseWakeTraceLinesKeepsTail(t *testing.T) {
	var lines []string
	for i := 0; i < MaxWakeTraceLines+50; i++ {
		lines = append(lines, fmt.Sprintf("2026-12-26 10:00:00 Suspend metrics: elapsed=%ds capacity=50->50(delta=0) average_current=100000uA voltage=3800000->3800000 residency=1.0 2.0", i))
	}
	recs := ParseWakeTraceLines(lines)
	if len(recs) != MaxWakeTraceLines {
		t.Fatalf("want %d records, got %d", MaxWakeTraceLines, len(recs))
	}
	if recs[0].ElapsedS != 50 {
		t.Errorf("tail retention: first elapsed_s = %d, want 50", recs[0].ElapsedS)
	}
	if recs[len(recs)-1].ElapsedS != MaxWakeTraceLines+49 {
		t.Errorf("tail retention: last elapsed_s = %d, want %d", recs[len(recs)-1].ElapsedS, MaxWakeTraceLines+49)
	}
}
