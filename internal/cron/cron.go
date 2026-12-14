package cron

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Schedule represents a parsed 5-field standard cron expression:
// minute (0-59), hour (0-23), day of month (1-31), month (1-12), day of week (0-6, Sun=0 or 7).
type Schedule struct {
	expr          string
	minutes       [60]bool
	hours         [24]bool
	doms          [32]bool
	months        [13]bool
	dows          [7]bool
	domRestricted bool
	dowRestricted bool
}

// Parse parses a 5-field cron expression.
func Parse(expr string) (*Schedule, error) {
	norm := strings.Join(strings.Fields(expr), " ")
	fields := strings.Fields(norm)
	if len(fields) != 5 {
		return nil, fmt.Errorf("定时 Cron 表达式格式无效，应为 5 段空格分隔格式（例如: 0 */6 * * *）")
	}

	s := &Schedule{
		expr:          norm,
		domRestricted: fields[2] != "*",
		dowRestricted: fields[4] != "*",
	}

	if err := parseField(fields[0], 0, 59, false, s.minutes[:]); err != nil {
		return nil, fmt.Errorf("Cron 分钟字段无效 (%s): %w", fields[0], err)
	}
	if err := parseField(fields[1], 0, 23, false, s.hours[:]); err != nil {
		return nil, fmt.Errorf("Cron 小时字段无效 (%s): %w", fields[1], err)
	}
	if err := parseField(fields[2], 1, 31, false, s.doms[:]); err != nil {
		return nil, fmt.Errorf("Cron 日期字段无效 (%s): %w", fields[2], err)
	}
	if err := parseField(fields[3], 1, 12, false, s.months[:]); err != nil {
		return nil, fmt.Errorf("Cron 月份字段无效 (%s): %w", fields[3], err)
	}
	if err := parseField(fields[4], 0, 7, true, s.dows[:]); err != nil {
		return nil, fmt.Errorf("Cron 星期字段无效 (%s): %w", fields[4], err)
	}

	return s, nil
}

func parseField(field string, minVal, maxVal int, wrapSunday bool, dst []bool) error {
	if field == "" {
		return fmt.Errorf("字段不能为空")
	}
	parts := strings.Split(field, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return fmt.Errorf("存在空列表项")
		}

		rangeExpr := part
		step := 1
		if slashIdx := strings.IndexByte(part, '/'); slashIdx >= 0 {
			if strings.Contains(part[slashIdx+1:], "/") {
				return fmt.Errorf("步长语法错误: %s", part)
			}
			rangeExpr = part[:slashIdx]
			stepStr := part[slashIdx+1:]
			parsedStep, err := strconv.Atoi(stepStr)
			if err != nil || parsedStep < 1 {
				return fmt.Errorf("步长必须为正整数: %s", stepStr)
			}
			step = parsedStep
		}

		var start, end int
		switch {
		case rangeExpr == "*":
			start = minVal
			end = maxVal
		case strings.Contains(rangeExpr, "-"):
			bounds := strings.Split(rangeExpr, "-")
			if len(bounds) != 2 {
				return fmt.Errorf("范围语法错误: %s", rangeExpr)
			}
			var err error
			start, err = strconv.Atoi(bounds[0])
			if err != nil {
				return fmt.Errorf("起始值无效: %s", bounds[0])
			}
			end, err = strconv.Atoi(bounds[1])
			if err != nil {
				return fmt.Errorf("结束值无效: %s", bounds[1])
			}
			if start < minVal || end > maxVal || start > end {
				return fmt.Errorf("范围超出允许区间 [%d-%d]: %s", minVal, maxVal, rangeExpr)
			}
		default:
			val, err := strconv.Atoi(rangeExpr)
			if err != nil {
				return fmt.Errorf("数值无效: %s", rangeExpr)
			}
			if val < minVal || val > maxVal {
				return fmt.Errorf("数值超出允许区间 [%d-%d]: %d", minVal, maxVal, val)
			}
			start = val
			if step > 1 {
				end = maxVal
			} else {
				end = val
			}
		}

		for v := start; v <= end; v += step {
			idx := v
			if wrapSunday && idx == 7 {
				idx = 0
			}
			if idx >= 0 && idx < len(dst) {
				dst[idx] = true
			}
		}
	}
	return nil
}

// String returns the normalized cron expression.
func (s *Schedule) String() string {
	if s == nil {
		return ""
	}
	return s.expr
}

// Matches reports whether t satisfies the schedule at minute granularity.
func (s *Schedule) Matches(t time.Time) bool {
	if s == nil {
		return false
	}
	if !s.minutes[t.Minute()] || !s.hours[t.Hour()] || !s.months[int(t.Month())] {
		return false
	}
	return s.dayMatches(t)
}

func (s *Schedule) dayMatches(t time.Time) bool {
	domOK := s.doms[t.Day()]
	dowOK := s.dows[int(t.Weekday())]
	if s.domRestricted && s.dowRestricted {
		return domOK || dowOK
	}
	return domOK && dowOK
}

// Next returns the next matching time strictly after the minute containing `after`.
// Returns the zero time if no match is found within 5 years.
func (s *Schedule) Next(after time.Time) time.Time {
	if s == nil {
		return time.Time{}
	}
	loc := after.Location()
	t := time.Date(after.Year(), after.Month(), after.Day(), after.Hour(), after.Minute(), 0, 0, loc).Add(time.Minute)
	limit := t.AddDate(5, 0, 0)

	for t.Before(limit) {
		if !s.months[int(t.Month())] {
			t = time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, loc)
			continue
		}
		if !s.dayMatches(t) {
			t = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, loc)
			continue
		}
		if !s.hours[t.Hour()] {
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour()+1, 0, 0, 0, loc)
			continue
		}
		if !s.minutes[t.Minute()] {
			t = t.Add(time.Minute)
			continue
		}
		return t
	}
	return time.Time{}
}

// Scheduler runs an in-process cron scheduler that checks at each minute boundary.
type Scheduler struct {
	mu              sync.Mutex
	enabled         bool
	expr            string
	sched           *Schedule
	onTrigger       func(trigger string)
	updateCh        chan struct{}
	lastFiredMinute string
}

// NewScheduler creates a new Scheduler that invokes onTrigger on matching minutes.
func NewScheduler(onTrigger func(trigger string)) *Scheduler {
	return &Scheduler{
		onTrigger: onTrigger,
		updateCh:  make(chan struct{}, 1),
	}
}

// Update reconfigures the scheduler with a new enable flag and 5-field cron expression.
func (s *Scheduler) Update(enabled bool, expr string) error {
	var parsed *Schedule
	if strings.TrimSpace(expr) != "" {
		var err error
		parsed, err = Parse(expr)
		if err != nil {
			if enabled {
				return err
			}
		}
	} else if enabled {
		return fmt.Errorf("开启定时运行时 Cron 表达式不能为空")
	}

	s.mu.Lock()
	s.enabled = enabled
	s.expr = strings.TrimSpace(expr)
	s.sched = parsed
	s.mu.Unlock()

	select {
	case s.updateCh <- struct{}{}:
	default:
	}
	return nil
}

// NextRun returns the next scheduled fire time, or nil if scheduling is disabled.
func (s *Scheduler) NextRun() *time.Time {
	s.mu.Lock()
	enabled := s.enabled
	sched := s.sched
	s.mu.Unlock()

	if !enabled || sched == nil {
		return nil
	}
	next := sched.Next(time.Now())
	if next.IsZero() {
		return nil
	}
	return &next
}

// Start blocks until ctx is canceled, firing onTrigger at matching minute boundaries.
func (s *Scheduler) Start(ctx context.Context) {
	for {
		now := time.Now()
		nextMinute := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute()+1, 0, 0, now.Location())
		waitDur := time.Until(nextMinute)
		if waitDur < 10*time.Millisecond {
			waitDur = 10 * time.Millisecond
		}

		timer := time.NewTimer(waitDur)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-s.updateCh:
			timer.Stop()
			continue
		case <-timer.C:
			fireTime := time.Now()
			minuteKey := fireTime.Format("2006-01-02 15:04")

			s.mu.Lock()
			shouldFire := s.enabled && s.sched != nil && s.sched.Matches(fireTime) && s.lastFiredMinute != minuteKey
			if shouldFire {
				s.lastFiredMinute = minuteKey
			}
			cb := s.onTrigger
			s.mu.Unlock()

			if shouldFire && cb != nil {
				go cb("定时任务触发")
			}
		}
	}
}
