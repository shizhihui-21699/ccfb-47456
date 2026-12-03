package manning

import (
	"sort"
	"time"
)

// evalCtx 某一时刻的评估上下文。
type evalCtx struct {
	ship      Ship
	area      VoyageArea
	at        time.Time
	deckLevel CertLevel
	engLevel  CertLevel
	dualRole  bool
}

// canFill 判断船员在 ctx.at 时刻是否有资格担任 slot 岗位:
//  1. 健康证在效期内;
//  2. 持有同部门适任证书;
//  3. 专职岗位要求职务完全对应;普通高级船员岗位允许高职务证书
//     顶替低职务;普通船员岗位(水手/机工)必须证书职务一致;
//  4. 证书等级覆盖船舶等级、航区覆盖航次航区、证书未过期。
func canFill(m CrewMember, s Slot, ctx evalCtx) bool {
	if !m.HealthValidAt(ctx.at) {
		return false
	}
	reqLevel := ctx.deckLevel
	if s.Rank.Department() == DeptEngine {
		reqLevel = ctx.engLevel
	}
	for _, c := range m.Certs {
		if c.Rank.Department() != s.Rank.Department() {
			continue
		}
		switch {
		case s.Dedicated:
			if c.Rank != s.Rank {
				continue
			}
		case s.Rank.IsOfficer():
			// 高职务证书可顶低职务岗位,低顶高不行
			if !c.Rank.IsOfficer() || c.Rank < s.Rank {
				continue
			}
		default:
			// 普通船员岗位:职务必须一致
			if c.Rank != s.Rank {
				continue
			}
		}
		if c.Covers(reqLevel, ctx.area, ctx.at) {
			return true
		}
	}
	return false
}

// pairOK 判断两个岗位是否允许由同一人兼任:
// 同部门、均非专职岗位(船长/轮机长不可兼任)。
func pairOK(a, b Slot) bool {
	return a.Rank.Department() == b.Rank.Department() && !a.Dedicated && !b.Dedicated
}

// Assignment 一个岗位的分配结果。
type Assignment struct {
	SlotIndex int
	CrewIndex int
}

// assign 在时刻 ctx.at 把在船船员分配到配员岗位,使满足岗位数最大化。
// 返回分配结果与未被满足的岗位。一人一岗;船舶允许兼岗时一人最多两岗,
// 且两岗必须满足 pairOK。
//
// 岗位数与在船人数都很小(十几个),用带回溯的深度优先搜索加剪枝即可。
func assign(slots []Slot, crew []CrewMember, ctx evalCtx) ([]Assignment, []Slot) {
	// 先排专职岗位,再按职务从高到低,让约束最强的岗位先被满足。
	order := make([]int, len(slots))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		sa, sb := slots[order[a]], slots[order[b]]
		if sa.Dedicated != sb.Dedicated {
			return sa.Dedicated
		}
		return sa.Rank > sb.Rank
	})

	capPerPerson := 1
	if ctx.dualRole {
		capPerPerson = 2
	}

	used := make(map[int][]int) // crewIndex -> 已分到的 slot 下标(原下标)
	var best, cur []Assignment

	var dfs func(i int)
	dfs = func(i int) {
		// 剪枝:剩余岗位全部分出去也无法超过当前最优
		if len(cur)+(len(order)-i) <= len(best) {
			return
		}
		if i == len(order) {
			best = append([]Assignment(nil), cur...)
			return
		}
		si := order[i]
		s := slots[si]
		for ci := range crew {
			if !canFill(crew[ci], s, ctx) {
				continue
			}
			held := used[ci]
			if len(held) >= capPerPerson {
				continue
			}
			if len(held) == 1 && !pairOK(slots[held[0]], s) {
				continue
			}
			used[ci] = append(used[ci], si)
			cur = append(cur, Assignment{SlotIndex: si, CrewIndex: ci})
			dfs(i + 1)
			cur = cur[:len(cur)-1]
			used[ci] = used[ci][:len(used[ci])-1]
			if len(best) == len(slots) {
				return // 已全部满足,不可能更优
			}
		}
		// 该岗位无人可任,留空继续
		dfs(i + 1)
	}
	dfs(0)

	filled := make(map[int]bool, len(best))
	for _, a := range best {
		filled[a.SlotIndex] = true
	}
	var unfilled []Slot
	for i, s := range slots {
		if !filled[i] {
			unfilled = append(unfilled, s)
		}
	}
	return best, unfilled
}
