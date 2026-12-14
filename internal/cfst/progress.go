package cfst

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	ansiEscapeRE  = regexp.MustCompile("\x1b(?:[@-Z\\\\\\-_]|\\[[0-?]*[ -/]*[@-~])")
	latencyBarRE  = regexp.MustCompile(`(\d+)\s*/\s*(\d+)\s*\[[-_↖↗↘↙\s.=]*\]\s*可用:\s*(\d+)`)
	downloadBarRE = regexp.MustCompile(`(\d+)\s*/\s*(\d+)\s*\[[-_↖↗↘↙\s.=]*\]`)
	barNoiseRE    = regexp.MustCompile(`(?:\d+\s*/\s*\d+\s*)?\[?[-_↖↗↘↙.=]{4,}\]?(?:\s*可用:\s*\d+)?`)
)

// SanitizeLine strips ANSI escape sequences and normalizes cfst progress bars into clean status lines.
func SanitizeLine(line string) string {
	clean := ansiEscapeRE.ReplaceAllString(line, "")
	clean = strings.Trim(clean, "\r\n")
	if clean == "" {
		return ""
	}

	if matches := latencyBarRE.FindAllStringSubmatch(clean, -1); len(matches) > 0 {
		last := matches[len(matches)-1]
		cur, total, avail := last[1], last[2], last[3]
		pct := calcPct(cur, total, 100)
		return fmt.Sprintf("[测速进度] 延迟测速: %s / %s (%d%%) | 可用: %s", cur, total, pct, avail)
	}

	if matches := downloadBarRE.FindAllStringSubmatch(clean, -1); len(matches) > 0 {
		last := matches[len(matches)-1]
		cur, total := last[1], last[2]
		pct := calcPct(cur, total, 100)
		return fmt.Sprintf("[测速进度] 下载测速: %s / %s (%d%%)", cur, total, pct)
	}

	if strings.ContainsAny(clean, "↖↗↘↙") || strings.Contains(clean, "----------") || strings.Contains(clean, "__________") {
		clean = strings.TrimSpace(barNoiseRE.ReplaceAllString(clean, ""))
	}
	return clean
}

func calcPct(curStr, totalStr string, zeroFallback int) int {
	cur, err1 := strconv.Atoi(curStr)
	total, err2 := strconv.Atoi(totalStr)
	if err1 != nil || err2 != nil || total <= 0 {
		return zeroFallback
	}
	return (cur * 100) / total
}

// StreamProcessor parses live cfst stdout/stderr chunks, separating transient progress bars
// from permanent log lines.
type StreamProcessor struct {
	buf           string
	stage         string
	transientLine string
	onLine        func(string)
	onProgress    func(progressText, phaseText, stage string)
	onCommit      func(string)
}

// NewStreamProcessor constructs a StreamProcessor.
func NewStreamProcessor(
	onLine func(string),
	onProgress func(progressText, phaseText, stage string),
	onCommit func(string),
) *StreamProcessor {
	return &StreamProcessor{
		onLine:     onLine,
		onProgress: onProgress,
		onCommit:   onCommit,
	}
}

// Feed consumes a chunk of output from cfst.
func (sp *StreamProcessor) Feed(chunk []byte) {
	if len(chunk) == 0 {
		return
	}
	text := ansiEscapeRE.ReplaceAllString(string(chunk), "")
	text = strings.ReplaceAll(text, "\r", "\n")
	sp.buf += text
	sp.process(false)
}

// Flush flushes any remaining buffered output after the stream closes.
func (sp *StreamProcessor) Flush() {
	sp.process(true)
}

func (sp *StreamProcessor) commitTransient() {
	if sp.transientLine == "" {
		return
	}
	line := sp.transientLine
	sp.transientLine = ""
	sp.stage = ""
	if sp.onCommit != nil {
		sp.onCommit(line)
	} else if sp.onLine != nil {
		sp.onLine(line)
	}
}

func (sp *StreamProcessor) emitLine(line string) {
	if line == "" {
		return
	}
	if !strings.HasPrefix(line, "[测速进度]") {
		sp.commitTransient()
	} else {
		sp.transientLine = ""
		sp.stage = ""
	}
	if sp.onLine != nil {
		sp.onLine(line)
	}
}

func (sp *StreamProcessor) emitProgress(progressText, phaseText, stage string) {
	sp.transientLine = progressText
	if stage != "" {
		sp.stage = stage
	}
	if sp.onProgress != nil {
		sp.onProgress(progressText, phaseText, stage)
	}
}

func (sp *StreamProcessor) process(isFinal bool) {
	for {
		idx := strings.IndexByte(sp.buf, '\n')
		if idx < 0 {
			break
		}
		rawLine := sp.buf[:idx]
		sp.buf = sp.buf[idx+1:]
		lineClean := SanitizeLine(rawLine)
		if lineClean == "" {
			continue
		}
		if strings.HasPrefix(lineClean, "[测速进度]") {
			newStage := "download"
			if strings.Contains(lineClean, "延迟测速") {
				newStage = "latency"
			}
			if sp.stage != "" && sp.stage != newStage {
				sp.commitTransient()
			}
			if !strings.Contains(lineClean, "(100%)") {
				sp.emitProgress(lineClean, strings.TrimPrefix(lineClean, "[测速进度] "), newStage)
			} else {
				sp.emitLine(lineClean)
			}
		} else {
			if strings.Contains(lineClean, "开始延迟测速") {
				sp.stage = "latency"
			} else if strings.Contains(lineClean, "开始下载测速") {
				sp.stage = "download"
			}
			sp.emitLine(lineClean)
		}
	}

	if latLocs := latencyBarRE.FindAllStringSubmatchIndex(sp.buf, -1); len(latLocs) > 0 {
		last := latLocs[len(latLocs)-1]
		cur := sp.buf[last[2]:last[3]]
		total := sp.buf[last[4]:last[5]]
		avail := sp.buf[last[6]:last[7]]
		pct := calcPct(cur, total, 0)
		msg := fmt.Sprintf("[测速进度] 延迟测速: %s / %s (%d%%) | 可用: %s", cur, total, pct, avail)
		sp.emitProgress(msg, fmt.Sprintf("延迟测速中: %s/%s (可用: %s)", cur, total, avail), "latency")
		if cur == total {
			sp.emitLine(msg)
		}
		sp.buf = sp.buf[last[1]:]
	} else {
		inLatency := sp.stage == "latency"
		if dlLocs := downloadBarRE.FindAllStringSubmatchIndex(sp.buf, -1); len(dlLocs) > 0 && !inLatency && !strings.Contains(sp.buf, "可用") {
			last := dlLocs[len(dlLocs)-1]
			afterBar := strings.TrimSpace(sp.buf[last[1]:])
			if !strings.HasPrefix(afterBar, "可") {
				cur := sp.buf[last[2]:last[3]]
				total := sp.buf[last[4]:last[5]]
				pct := calcPct(cur, total, 0)
				msg := fmt.Sprintf("[测速进度] 下载测速: %s / %s (%d%%)", cur, total, pct)
				sp.emitProgress(msg, fmt.Sprintf("下载测速中: %s/%s (%d%%)", cur, total, pct), "download")
				if cur == total {
					sp.emitLine(msg)
				}
				sp.buf = sp.buf[last[1]:]
			}
		}
	}

	if isFinal {
		if strings.TrimSpace(sp.buf) != "" {
			if finalClean := SanitizeLine(sp.buf); finalClean != "" {
				sp.emitLine(finalClean)
			}
			sp.buf = ""
		}
		sp.commitTransient()
	}
}
