package sim

import "slices"

// Day talk (rule `day_talk`). Two grown-ups who are awake and within
// day_talk_near squares of each other, standing still at work, at rest or
// at the storehouse between 08:00 and the evening choice, may talk for
// day_talk_ticks ticks and go on with what they were doing. It is the
// evening's chat with smaller changes in liking: the same pairWarmth
// draw, halved. Nobody begins more than day_talk_per_day conversations
// a day, the same two talk by day only once a day, and day_talk_gap
// ticks pass between two day talks of one person. The counters ride
// the save and, while the rule is on, the state hash; with the rule off
// nothing here runs and the hash is the one from before this rule.

// dayTalkOn: the rule counts only with the shifts it talks inside.
func (w *World) dayTalkOn() bool { return w.shiftsOn() && w.ruleAt(ruleDayTalk) == 1 }

// dayTalkNearEnough is nearEnough with the day_talk_near rule.
func (w *World) dayTalkNearEnough(i, j int) bool {
	a, b := &w.villagers[i], &w.villagers[j]
	d := w.ruleAt(ruleDayTalkNear)
	return abs(a.X-b.X) <= d && abs(a.Y-b.Y) <= d
}

// resetDayTalk starts a new day's counters for i when the day has moved.
func (w *World) resetDayTalk(i int) {
	if day := w.tick / DayTicks; w.villagers[i].dayTalkDay != day {
		w.villagers[i].dayTalkDay, w.villagers[i].dayTalkBegun, w.villagers[i].dayTalkPartners = day, 0, nil
	}
}

// dayTalkWindow is the day-talk hours: from 08:00 to the evening choice.
func (w *World) dayTalkWindow() bool {
	tod := w.tick % DayTicks
	return tod >= 48 && tod < w.Rule("evening_at")
}

// dayTalk is one villager's day-talk tick, called from shiftStep once
// it is awake, standing still and past its body needs. It reports
// "talk" for the tick, or "" when it goes on with its work. A talk it
// has begun with another stands for day_talk_ticks ticks: both stay
// where they stand and resume afterwards.
func (w *World) dayTalk(i int) string {
	v := &w.villagers[i]
	if v.dayTalkUntil > w.tick {
		v.Action = "talk"
		return "talk"
	}
	if !w.dayTalkOn() || !w.dayTalkWindow() || v.IsChild || v.Dead || v.Sleeping || v.shift.Goal == "meal" || v.shift.Goal == "school" {
		return ""
	}
	if w.tick-v.lastDayTalk < w.ruleAt(ruleDayTalkGap) {
		return ""
	}
	w.resetDayTalk(i)
	if v.dayTalkBegun >= w.ruleAt(ruleDayTalkMax) {
		return ""
	}
	// The teacher at the school in the morning teaches, it does not chat.
	if v.shift.Do == "teacher" && w.teacherOn() && w.schoolOpen() && w.tick%DayTicks < schoolMorningEnd {
		return ""
	}
	best, bj := 0, -1
	for j := range w.villagers {
		o := &w.villagers[j]
		if j == i || o.Dead || o.IsChild || o.Sleeping || o.shift.Goal == "meal" || o.shift.Goal == "school" || !w.dayTalkNearEnough(i, j) {
			continue
		}
		w.resetDayTalk(j)
		if w.tick-o.lastDayTalk < w.ruleAt(ruleDayTalkGap) || slices.Contains(w.villagers[i].dayTalkPartners, j) || slices.Contains(o.dayTalkPartners, i) {
			continue
		}
		if score := w.Relation(i, j); bj < 0 || score > best {
			best, bj = score, j
		}
	}
	if bj < 0 {
		return ""
	}
	d := w.charm(i, bj, w.pairWarmth(v.Name, w.villagers[bj].Name)) / 2
	w.adjustRelation(i, bj, d)
	w.adjustRelation(bj, i, d)
	w.noteChat(i, bj, d, true)
	w.dayTalkPartners(i, bj)
	v.dayTalkUntil = w.tick + w.ruleAt(ruleDayTalkLen)
	w.villagers[bj].dayTalkUntil = v.dayTalkUntil
	v.Action = "talk"
	return "talk"
}

// dayTalkPartners records a day talk in both counters, and counts it
// as begun by i.
func (w *World) dayTalkPartners(i, j int) {
	w.resetDayTalk(i)
	w.resetDayTalk(j)
	w.villagers[i].dayTalkPartners = append(w.villagers[i].dayTalkPartners, j)
	w.villagers[j].dayTalkPartners = append(w.villagers[j].dayTalkPartners, i)
	w.villagers[i].lastDayTalk, w.villagers[j].lastDayTalk = w.tick, w.tick
	w.villagers[i].dayTalkBegun++
}

// hashDayTalk adds the day-talk counters to the state hash. It runs
// only with the rule on, so a world with it off keeps the hash from
// before this rule.
func (w *World) hashDayTalk(h *quickHash) {
	putInt(h, int64(w.Rule("day_talk")))
	putInt(h, int64(w.Rule("day_talk_per_day")))
	putInt(h, int64(w.Rule("day_talk_near")))
	putInt(h, int64(w.Rule("day_talk_gap")))
	putInt(h, int64(w.Rule("day_talk_ticks")))
	for i := range w.villagers {
		v := &w.villagers[i]
		putInt(h, int64(v.dayTalkDay))
		putInt(h, int64(v.dayTalkBegun))
		putInt(h, int64(v.lastDayTalk))
		putInt(h, int64(v.dayTalkUntil))
		putInt(h, int64(len(v.dayTalkPartners)))
		for _, p := range v.dayTalkPartners {
			putInt(h, int64(p))
		}
	}
}
