package manning

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

// EventType 船员上下船事件类型。
type EventType string

const (
	EventSignOn  EventType = "sign_on"  // 登船任职
	EventSignOff EventType = "sign_off" // 离船
)

// CrewEvent 换班事件:某港口某时刻有船员上船或下船。
type CrewEvent struct {
	At     time.Time `json:"at"`
	Type   EventType `json:"type"`
	Port   string    `json:"port"`
	CrewID string    `json:"crew_id,omitempty"` // sign_off 用,引用已在船船员
	// Crew 为 sign_on 事件携带的船员资料。
	Crew *CrewMember `json:"crew,omitempty"`
}

// Voyage 一次航次的完整输入。
type Voyage struct {
	ID    string     `json:"id"`
	Ship  Ship       `json:"ship"`
	Area  VoyageArea `json:"area"`
	Start time.Time  `json:"start"`
	End   time.Time  `json:"end"`
	// InitialCrew 航次开始时已在船的船员。
	InitialCrew []CrewMember `json:"initial_crew"`
	// Events 航次中的换班事件。
	Events []CrewEvent `json:"events"`
}

// SlotAssignment 报告中一条岗位分配。
type SlotAssignment struct {
	Rank     string `json:"rank"`
	CrewID   string `json:"crew_id"`
	CrewName string `json:"crew_name"`
}

// IntervalReport 某一时间段内的配员校验结果。
// 时间段为左闭右开 [From, To),期间在船人员与证书有效性均不变。
type IntervalReport struct {
	From        time.Time        `json:"from"`
	To          time.Time        `json:"to"`
	Compliant   bool             `json:"compliant"`
	OnboardIDs  []string         `json:"onboard_ids"`
	Assignments []SlotAssignment `json:"assignments"`
	// Unfilled 未满足的岗位(职务名)。
	Unfilled []string `json:"unfilled"`
}

// Report 整个航次的校验报告。
type Report struct {
	VoyageID  string           `json:"voyage_id"`
	Compliant bool             `json:"compliant"`
	Required  []Slot           `json:"required"`
	Intervals []IntervalReport `json:"intervals"`
}

// stint 一段在船时间 [on, off),off 为零值表示直到航次结束。
type stint struct {
	crew    CrewMember
	on, off time.Time
}

// Evaluate 校验整个航次的最低安全配员。
//
// 方法:把航次时间轴按"在船人员变化点"(上下船事件)和
// "证书有效性变化点"(适任证书/健康证到期时刻)切成若干区间,
// 每个区间内人员与证书状态不变,逐区间做岗位匹配。
// 任一区间不满足最低配员,整个航次即判定不合规。
func Evaluate(v Voyage) (Report, error) {
	if v.ID == "" {
		return Report{}, errors.New("voyage id is required")
	}
	if !v.End.After(v.Start) {
		return Report{}, fmt.Errorf("voyage end %s must be after start %s", v.End, v.Start)
	}
	if _, ok := ParseVoyageArea(v.Area.String()); !ok {
		return Report{}, fmt.Errorf("invalid voyage area: %v", v.Area)
	}

	stints, err := buildStints(v)
	if err != nil {
		return Report{}, err
	}

	// 收集切分点:航次起止、上下船时刻、所有相关证书的到期时刻
	cuts := map[time.Time]bool{v.Start: true, v.End: true}
	addCut := func(t time.Time) {
		if t.After(v.Start) && t.Before(v.End) {
			cuts[t] = true
		}
	}
	for _, st := range stints {
		addCut(st.on)
		if !st.off.IsZero() {
			addCut(st.off)
		}
		for _, c := range st.crew.Certs {
			addCut(c.ExpiresAt)
		}
		addCut(st.crew.HealthCertExpiresAt)
	}
	points := make([]time.Time, 0, len(cuts))
	for t := range cuts {
		points = append(points, t)
	}
	sort.Slice(points, func(i, j int) bool { return points[i].Before(points[j]) })

	slots := RequiredSlots(v.Ship, v.Area)
	rep := Report{VoyageID: v.ID, Compliant: true, Required: slots}

	for i := 0; i+1 < len(points); i++ {
		from, to := points[i], points[i+1]
		// 区间 [from, to) 内的在船船员
		var onboard []CrewMember
		for _, st := range stints {
			if !st.on.After(from) && (st.off.IsZero() || from.Before(st.off)) {
				onboard = append(onboard, st.crew)
			}
		}
		ctx := evalCtx{
			ship:      v.Ship,
			area:      v.Area,
			at:        from,
			deckLevel: v.Ship.DeckCertLevel(),
			engLevel:  v.Ship.EngineCertLevel(),
			dualRole:  v.Ship.DualRoleAllowed(),
		}
		assignments, unfilled := assign(slots, onboard, ctx)

		ir := IntervalReport{From: from, To: to, Compliant: len(unfilled) == 0}
		for _, m := range onboard {
			ir.OnboardIDs = append(ir.OnboardIDs, m.ID)
		}
		sort.Strings(ir.OnboardIDs)
		for _, a := range assignments {
			ir.Assignments = append(ir.Assignments, SlotAssignment{
				Rank:     slots[a.SlotIndex].Rank.String(),
				CrewID:   onboard[a.CrewIndex].ID,
				CrewName: onboard[a.CrewIndex].Name,
			})
		}
		sort.Slice(ir.Assignments, func(a, b int) bool {
			if ir.Assignments[a].Rank != ir.Assignments[b].Rank {
				return ir.Assignments[a].Rank < ir.Assignments[b].Rank
			}
			return ir.Assignments[a].CrewID < ir.Assignments[b].CrewID
		})
		for _, s := range unfilled {
			ir.Unfilled = append(ir.Unfilled, s.Rank.String())
		}
		if !ir.Compliant {
			rep.Compliant = false
		}
		rep.Intervals = append(rep.Intervals, ir)
	}
	return rep, nil
}

// buildStints 由初始船员与换班事件计算每人的在船时间段。
func buildStints(v Voyage) ([]stint, error) {
	var stints []stint
	open := map[string]int{} // crewID -> stints 中未结束段的下标

	for _, m := range v.InitialCrew {
		if m.ID == "" {
			return nil, errors.New("initial crew member missing id")
		}
		if _, dup := open[m.ID]; dup {
			return nil, fmt.Errorf("duplicate crew id %q in initial crew", m.ID)
		}
		open[m.ID] = len(stints)
		stints = append(stints, stint{crew: m, on: v.Start})
	}

	events := make([]CrewEvent, len(v.Events))
	copy(events, v.Events)
	sort.SliceStable(events, func(i, j int) bool { return events[i].At.Before(events[j].At) })

	for _, ev := range events {
		if ev.At.Before(v.Start) || ev.At.After(v.End) {
			return nil, fmt.Errorf("event at %s (%s) outside voyage window", ev.At, ev.Port)
		}
		switch ev.Type {
		case EventSignOn:
			if ev.Crew == nil || ev.Crew.ID == "" {
				return nil, fmt.Errorf("sign_on event at %s missing crew data", ev.At)
			}
			if _, dup := open[ev.Crew.ID]; dup {
				return nil, fmt.Errorf("crew %q signs on at %s while already onboard", ev.Crew.ID, ev.At)
			}
			open[ev.Crew.ID] = len(stints)
			stints = append(stints, stint{crew: *ev.Crew, on: ev.At})
		case EventSignOff:
			idx, ok := open[ev.CrewID]
			if !ok {
				return nil, fmt.Errorf("sign_off at %s references unknown or already departed crew %q", ev.At, ev.CrewID)
			}
			stints[idx].off = ev.At
			delete(open, ev.CrewID)
		default:
			return nil, fmt.Errorf("unknown event type %q", ev.Type)
		}
	}
	return stints, nil
}
