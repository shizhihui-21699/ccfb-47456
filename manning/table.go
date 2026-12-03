package manning

// Slot 最低安全配员要求的一个岗位。
type Slot struct {
	Rank Rank `json:"rank"`
	// Dedicated 为 true 的岗位(船长、轮机长)必须由该职务适任证书
	// 持有者本人担任,不得由他人顶替,也不得参与一人兼两职。
	Dedicated bool `json:"dedicated"`
}

// RequiredSlots 按船舶参数与航区生成最低安全配员岗位表。
// 简化自《船舶最低安全配员规则》附表(海船),见 README。
func RequiredSlots(s Ship, area VoyageArea) []Slot {
	var slots []Slot
	add := func(r Rank, n int) {
		for i := 0; i < n; i++ {
			slots = append(slots, Slot{
				Rank:      r,
				Dedicated: r == RankMaster || r == RankChiefEngineer,
			})
		}
	}

	// 甲板部
	add(RankMaster, 1)
	switch s.DeckCertLevel() {
	case Level1: // 3000总吨及以上
		add(RankChiefOfficer, 1)
		add(RankSecondOfficer, 1)
		add(RankThirdOfficer, 1)
		add(RankAB, 3)
	case Level2: // 500~3000总吨
		add(RankChiefOfficer, 1)
		add(RankSecondOfficer, 1)
		add(RankAB, 2)
	default: // 500总吨以下
		add(RankChiefOfficer, 1)
		add(RankAB, 1)
	}

	// 轮机部
	add(RankChiefEngineer, 1)
	switch s.EngineCertLevel() {
	case Level1: // 3000kW及以上
		add(RankSecondEngineer, 1)
		add(RankThirdEngineer, 1)
		add(RankFourthEngineer, 1)
		add(RankOiler, 3)
	case Level2: // 750~3000kW
		add(RankSecondEngineer, 1)
		add(RankThirdEngineer, 1)
		add(RankOiler, 2)
	default: // 750kW以下
		add(RankSecondEngineer, 1)
		add(RankOiler, 1)
	}

	// 周期性无人值班机舱:减免一名值班机工
	if s.Automation >= AutomationPeriodicUnattended {
		for i := len(slots) - 1; i >= 0; i-- {
			if slots[i].Rank == RankOiler {
				slots = append(slots[:i], slots[i+1:]...)
				break
			}
		}
	}

	return slots
}
