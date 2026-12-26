package muos

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/websanya/muos-observer/internal/model"
)

// Caps for /opt/muos/log/wake.trace parsing.
const (
	// MaxWakeTraceBytes caps the wake.trace payload parsed at once.
	MaxWakeTraceBytes = 64 << 10
	// MaxWakeTraceLines caps the wake.trace lines parsed at once.
	MaxWakeTraceLines = 200
)

const (
	wakeMetricsPrefix  = "Suspend metrics:"
	wakeWokePrefix     = "Woke from sleep:"
	wakeLoggedLayout   = "2006-01-02 15:04:05"
	wakeUnavailable    = "unavailable"
	wakePairToleranceS = 5
	wakeIRQPrefix      = " (irq "
	wakeFiredPrefix    = " fired:"
	wakeFiredNone      = "none"
)

// ParseWakeTraceRaw parses the raw text of /opt/muos/log/wake.trace,
// enforcing MaxWakeTraceBytes and MaxWakeTraceLines. Malformed lines are
// skipped cleanly and never produce errors.
func ParseWakeTraceRaw(raw string) []model.WakeTraceRecord {
	if len(raw) > MaxWakeTraceBytes {
		// Keep the tail (newest lines). If the cut lands mid-line, advance
		// past the next newline so the partial line is dropped cleanly.
		cut := len(raw) - MaxWakeTraceBytes
		if raw[cut-1] != '\n' {
			if i := strings.IndexByte(raw[cut:], '\n'); i >= 0 {
				cut += i + 1
			}
		}
		raw = raw[cut:]
	}
	return ParseWakeTraceLines(strings.Split(raw, "\n"))
}

// ParseWakeTraceLines parses wake.trace lines into records. Each
// "Woke from sleep:" line is paired with the immediately preceding
// "Suspend metrics:" record when the timestamps match within
// wakePairToleranceS seconds or the logged_at_text values match exactly.
func ParseWakeTraceLines(lines []string) []model.WakeTraceRecord {
	if len(lines) > MaxWakeTraceLines {
		// Keep the tail so the newest entries survive the cap.
		lines = lines[len(lines)-MaxWakeTraceLines:]
	}
	out := make([]model.WakeTraceRecord, 0, len(lines))
	lastMetrics := -1
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		switch {
		case strings.Contains(line, wakeMetricsPrefix):
			rec, ok := parseWakeMetricsLine(line)
			if !ok {
				continue
			}
			out = append(out, rec)
			lastMetrics = len(out) - 1
		case strings.Contains(line, wakeWokePrefix):
			if lastMetrics < 0 {
				continue
			}
			tsText, tsAt, sources, irq, fired := parseWakeWokeLine(line)
			if !wakeTimestampsMatch(out[lastMetrics].LoggedAtText, out[lastMetrics].LoggedAt, tsText, tsAt) {
				continue
			}
			out[lastMetrics].WakeSources = sources
			out[lastMetrics].WakeIRQ = irq
			out[lastMetrics].FiredIRQs = fired
		}
	}
	return out
}

func parseWakeMetricsLine(line string) (model.WakeTraceRecord, bool) {
	idx := strings.Index(line, wakeMetricsPrefix)
	if idx < 0 {
		return model.WakeTraceRecord{}, false
	}
	rec := model.WakeTraceRecord{
		LoggedAtText: strings.TrimSpace(line[:idx]),
		SleepMode:    model.SleepModeUnknown,
	}
	rec.LoggedAt = parseWakeUnix(rec.LoggedAtText)

	tokens := strings.Fields(line[idx+len(wakeMetricsPrefix):])
	elapsedRaw, ok := wakeField(tokens, "elapsed")
	if !ok {
		return model.WakeTraceRecord{}, false
	}
	elapsed, err := strconv.ParseInt(strings.TrimSuffix(elapsedRaw, "s"), 10, 64)
	if err != nil || elapsed < 0 {
		return model.WakeTraceRecord{}, false
	}
	rec.ElapsedS = elapsed

	if v, ok := wakeField(tokens, "capacity"); ok {
		rec.CapacityBeforePct, rec.CapacityAfterPct, rec.CapacityDeltaPct = parseWakeArrowDelta(v)
	}
	if v, ok := wakeField(tokens, "average_current"); ok {
		rec.AverageCurrentMA = parseWakeCurrentMA(v)
	}
	if v, ok := wakeField(tokens, "voltage"); ok {
		rec.VoltageBeforeMV, rec.VoltageAfterMV = parseWakeArrowMV(v)
	}
	if i := wakeFieldIndex(tokens, "residency"); i >= 0 {
		rec.SuspendResumeS, rec.KernelResidencyS = parseWakeResidency(tokens, i)
	}
	rec.SleepMode = classifyWakeSleepMode(rec.KernelResidencyS)
	return rec, true
}

func parseWakeWokeLine(line string) (tsText string, tsAt int64, sources, irq string, fired []string) {
	idx := strings.Index(line, wakeWokePrefix)
	if idx < 0 {
		return "", 0, "", "", nil
	}
	tsText = strings.TrimSpace(line[:idx])
	body := strings.TrimSpace(line[idx+len(wakeWokePrefix):])
	if strings.HasPrefix(body, "(irq ") || strings.HasPrefix(body, "fired:") {
		// Leading space lets the " (irq " / " fired:" prefix matching work
		// when the woke line starts directly with an irq or fired clause.
		body = " " + body
	}

	cut := len(body)
	if p := strings.Index(body, wakeIRQPrefix); p >= 0 && p < cut {
		cut = p
	}
	if p := strings.Index(body, wakeFiredPrefix); p >= 0 && p < cut {
		cut = p
	}
	sources = strings.TrimSpace(body[:cut])

	if p := strings.Index(body, wakeIRQPrefix); p >= 0 {
		inner := body[p+len(wakeIRQPrefix):]
		if end := strings.Index(inner, ")"); end >= 0 {
			irq = strings.TrimSpace(inner[:end])
		} else {
			irq = strings.TrimSpace(inner)
		}
	}

	if p := strings.Index(body, wakeFiredPrefix); p >= 0 {
		for _, tok := range strings.Fields(body[p+len(wakeFiredPrefix):]) {
			if strings.EqualFold(tok, wakeFiredNone) {
				continue
			}
			fired = append(fired, tok)
		}
	}
	return tsText, parseWakeUnix(tsText), sources, irq, fired
}

func wakeTimestampsMatch(metricsText string, metricsAt int64, wokeText string, wokeAt int64) bool {
	if metricsText == "" || wokeText == "" {
		return false
	}
	if metricsText == wokeText {
		return true
	}
	if metricsAt > 0 && wokeAt > 0 {
		d := metricsAt - wokeAt
		if d < 0 {
			d = -d
		}
		return d <= wakePairToleranceS
	}
	return false
}

func wakeField(tokens []string, key string) (string, bool) {
	i := wakeFieldIndex(tokens, key)
	if i < 0 {
		return "", false
	}
	return strings.TrimPrefix(tokens[i], key+"="), true
}

func wakeFieldIndex(tokens []string, key string) int {
	prefix := key + "="
	for i, tok := range tokens {
		if strings.HasPrefix(tok, prefix) {
			return i
		}
	}
	return -1
}

// parseWakeArrowDelta parses "97->94(delta=-3)" or "unavailable" into
// nullable before/after/delta percents.
func parseWakeArrowDelta(v string) (before, after, delta *int) {
	v = strings.TrimSpace(v)
	if v == "" || v == wakeUnavailable {
		return nil, nil, nil
	}
	head, tail, _ := strings.Cut(v, "->")
	afterS, deltaS := tail, ""
	if p := strings.Index(tail, "(delta="); p >= 0 {
		afterS = tail[:p]
		deltaS = strings.TrimSuffix(tail[p+len("(delta="):], ")")
	}
	if n, ok := parseWakeInt(head); ok {
		before = &n
	}
	if afterS != "" {
		if n, ok := parseWakeInt(afterS); ok {
			after = &n
		}
	}
	if deltaS != "" {
		if n, ok := parseWakeInt(deltaS); ok {
			delta = &n
		}
	}
	return before, after, delta
}

// parseWakeArrowMV parses "3998000->3998000" microvolts into nullable
// millivolt pointers.
func parseWakeArrowMV(v string) (before, after *int) {
	v = strings.TrimSpace(v)
	if v == "" || v == wakeUnavailable {
		return nil, nil
	}
	beforeS, afterS, _ := strings.Cut(v, "->")
	if uv, ok := parseWakeInt(beforeS); ok {
		mv := int(math.Round(float64(uv) / 1000.0))
		before = &mv
	}
	if afterS != "" {
		if uv, ok := parseWakeInt(afterS); ok {
			mv := int(math.Round(float64(uv) / 1000.0))
			after = &mv
		}
	}
	return before, after
}

// parseWakeCurrentMA converts "582799uA" to milliamps rounded to 2 decimals.
func parseWakeCurrentMA(v string) *float64 {
	v = strings.TrimSpace(v)
	v = strings.TrimSuffix(v, "uA")
	v = strings.TrimSuffix(v, "UA")
	ma, ok := parseWakeFloat(v)
	if !ok {
		return nil
	}
	ma = math.Round(ma/1000.0*100) / 100
	return &ma
}

// parseWakeResidency parses the residency field starting at tokens[idx].
// Two floats mean suspend_resume_s and kernel_sleep_s; a single float is
// kernel_sleep_s only. "unavailable" or garbage yields two nils.
func parseWakeResidency(tokens []string, idx int) (suspendResume, kernel *float64) {
	first, ok := parseWakeFloat(strings.TrimPrefix(tokens[idx], "residency="))
	if !ok || first < 0 {
		return nil, nil
	}
	if idx+1 < len(tokens) && !strings.Contains(tokens[idx+1], "=") {
		second, ok := parseWakeFloat(tokens[idx+1])
		if !ok || second < 0 {
			// A trailing non-numeric or negative token after the first float
			// (e.g. "residency=2.1 unavailable") makes the pair ambiguous:
			// drop both values instead of mislabeling first as kernel.
			return nil, nil
		}
		return &first, &second
	}
	return nil, &first
}

func classifyWakeSleepMode(kernelResidency *float64) string {
	if kernelResidency == nil {
		return model.SleepModeUnknown
	}
	switch {
	case *kernelResidency > 0:
		return model.SleepModeKernelS3
	case *kernelResidency == 0:
		return model.SleepModeUserspace
	default:
		return model.SleepModeUnknown
	}
}

func parseWakeUnix(text string) int64 {
	if text == "" {
		return 0
	}
	t, err := time.Parse(wakeLoggedLayout, text)
	if err != nil {
		return 0
	}
	return t.UTC().Unix()
}

func parseWakeInt(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" || s == wakeUnavailable {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}

func parseWakeFloat(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" || s == wakeUnavailable {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	// Reject NaN/Inf spellings ("nan"/"inf") outright; overflow like
	// "1e999" already fails via ErrRange.
	return f, err == nil && !math.IsNaN(f) && !math.IsInf(f, 0)
}
