package manning

import (
	"testing"
	"time"
)

var (
	t0 = time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	t1 = time.Date(2026, 1, 11, 8, 0, 0, 0, time.UTC) // 航次 1.1 ~ 1.11
)

func day(n int) time.Time { return t0.AddDate(0, 0, n) }

// mkCrew 造一个持单本适任证书的船员,证书与健康证默认航次全程有效。
func mkCrew(id string, rank Rank, level CertLevel, area VoyageArea) CrewMember {
	return CrewMember{
		ID:   id,
		Name: id,
		Certs: []Certificate{
			{Rank: rank, Level: level, Area: area, ExpiresAt: t1.AddDate(0, 1, 0)},
		},
		HealthCertExpiresAt: t1.AddDate(0, 1, 0),
	}
}

// bigShip 3000总吨以上 / 3000kW 以上,非自动化机舱:
// 需 船长 大副 二副 三副 水手x3 轮机长 大管轮 二管轮 三管轮 机工x3,共13人。
var bigShip = Ship{Name: "BIG", GrossTonnage: 5000, EnginePowerKW: 4000}

func bigShipCrew(area VoyageArea) []CrewMember {
	return []CrewMember{
		mkCrew("master", RankMaster, Level1, area),
		mkCrew("co", RankChiefOfficer, Level1, area),
		mkCrew("2o", RankSecondOfficer, Level1, area),
		mkCrew("3o", RankThirdOfficer, Level1, area),
		mkCrew("ab1", RankAB, Level1, area),
		mkCrew("ab2", RankAB, Level1, area),
		mkCrew("ab3", RankAB, Level1, area),
		mkCrew("ce", RankChiefEngineer, Level1, area),
		mkCrew("2e", RankSecondEngineer, Level1, area),
		mkCrew("3e", RankThirdEngineer, Level1, area),
		mkCrew("4e", RankFourthEngineer, Level1, area),
		mkCrew("ol1", RankOiler, Level1, area),
		mkCrew("ol2", RankOiler, Level1, area),
		mkCrew("ol3", RankOiler, Level1, area),
	}
}

func evalOne(t *testing.T, v Voyage) Report {
	t.Helper()
	rep, err := Evaluate(v)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if len(rep.Intervals) == 0 {
		t.Fatal("no intervals")
	}
	return rep
}

func TestFullyMannedCompliant(t *testing.T) {
	rep := evalOne(t, Voyage{
		ID: "V1", Ship: bigShip, Area: AreaCoastal,
		Start: t0, End: t1, InitialCrew: bigShipCrew(AreaUnlimited),
	})
	if !rep.Compliant {
		t.Fatalf("want compliant, got %+v", rep.Intervals[0])
	}
}

func TestMissingOneRating(t *testing.T) {
	crew := bigShipCrew(AreaCoastal)
	crew = crew[:len(crew)-1] // 去掉一名机工
	rep := evalOne(t, Voyage{
		ID: "V2", Ship: bigShip, Area: AreaCoastal,
		Start: t0, End: t1, InitialCrew: crew,
	})
	if rep.Compliant {
		t.Fatal("want non-compliant")
	}
	if got := rep.Intervals[0].Unfilled; len(got) != 1 || got[0] != "oiler" {
		t.Fatalf("want one unfilled oiler, got %v", got)
	}
}

// 高职务证书可顶低职务岗位:三名大副分别任大副、二副、三副。
func TestHigherRankCoversLower(t *testing.T) {
	crew := bigShipCrew(AreaCoastal)
	for i, m := range crew {
		if m.ID == "2o" || m.ID == "3o" {
			crew[i] = mkCrew(m.ID, RankChiefOfficer, Level1, AreaCoastal)
		}
	}
	rep := evalOne(t, Voyage{
		ID: "V3", Ship: bigShip, Area: AreaCoastal,
		Start: t0, End: t1, InitialCrew: crew,
	})
	if !rep.Compliant {
		t.Fatalf("higher rank should cover lower, got %v", rep.Intervals[0].Unfilled)
	}
}

// 反过来不行:二副不能顶大副岗位。
func TestLowerRankCannotCoverHigher(t *testing.T) {
	crew := bigShipCrew(AreaCoastal)
	for i, m := range crew {
		if m.ID == "co" {
			crew[i] = mkCrew("co", RankSecondOfficer, Level1, AreaCoastal)
		}
	}
	rep := evalOne(t, Voyage{
		ID: "V4", Ship: bigShip, Area: AreaCoastal,
		Start: t0, End: t1, InitialCrew: crew,
	})
	if rep.Compliant {
		t.Fatal("second officer must not fill chief officer slot")
	}
}

// 船长岗位任何人不能顶替:多一名大副也补不上船长空缺。
func TestMasterNotSubstitutable(t *testing.T) {
	crew := bigShipCrew(AreaCoastal)
	for i, m := range crew {
		if m.ID == "master" {
			crew[i] = mkCrew("co2", RankChiefOfficer, Level1, AreaCoastal)
		}
	}
	rep := evalOne(t, Voyage{
		ID: "V5", Ship: bigShip, Area: AreaCoastal,
		Start: t0, End: t1, InitialCrew: crew,
	})
	if rep.Compliant {
		t.Fatal("master slot must require a master certificate")
	}
	found := false
	for _, u := range rep.Intervals[0].Unfilled {
		if u == "master" {
			found = true
		}
	}
	if !found {
		t.Fatalf("want master unfilled, got %v", rep.Intervals[0].Unfilled)
	}
}

// 证书等级:大船(一等)上持二等证书无效。
func TestCertLevelTooLow(t *testing.T) {
	crew := bigShipCrew(AreaCoastal)
	for i, m := range crew {
		if m.ID == "3o" {
			crew[i] = mkCrew("3o", RankThirdOfficer, Level2, AreaCoastal)
		}
	}
	rep := evalOne(t, Voyage{
		ID: "V6", Ship: bigShip, Area: AreaCoastal,
		Start: t0, End: t1, InitialCrew: crew,
	})
	if rep.Compliant {
		t.Fatal("level-2 cert must not satisfy level-1 ship")
	}
}

// 高等级证书可以在低等级船舶上使用。
func TestHighLevelCertOnSmallShip(t *testing.T) {
	ship := Ship{Name: "SMALL", GrossTonnage: 600, EnginePowerKW: 1000}
	crew := []CrewMember{
		mkCrew("master", RankMaster, Level1, AreaCoastal),
		mkCrew("co", RankChiefOfficer, Level1, AreaCoastal),
		mkCrew("2o", RankSecondOfficer, Level1, AreaCoastal),
		mkCrew("ab1", RankAB, Level1, AreaCoastal),
		mkCrew("ab2", RankAB, Level1, AreaCoastal),
		mkCrew("ce", RankChiefEngineer, Level1, AreaCoastal),
		mkCrew("2e", RankSecondEngineer, Level1, AreaCoastal),
		mkCrew("3e", RankThirdEngineer, Level1, AreaCoastal),
		mkCrew("ol1", RankOiler, Level1, AreaCoastal),
		mkCrew("ol2", RankOiler, Level1, AreaCoastal),
	}
	rep := evalOne(t, Voyage{
		ID: "V7", Ship: ship, Area: AreaCoastal,
		Start: t0, End: t1, InitialCrew: crew,
	})
	if !rep.Compliant {
		t.Fatalf("level-1 certs should cover level-2 ship, got %v", rep.Intervals[0].Unfilled)
	}
}

// 航区限制:沿海证书不能跑无限航区。
func TestAreaRestriction(t *testing.T) {
	rep := evalOne(t, Voyage{
		ID: "V8", Ship: bigShip, Area: AreaUnlimited,
		Start: t0, End: t1, InitialCrew: bigShipCrew(AreaCoastal),
	})
	if rep.Compliant {
		t.Fatal("coastal certs must not cover unlimited voyage")
	}
}

// 适任证书航次中途到期:到期时刻起该员不再能任职。
func TestCertExpiresMidVoyage(t *testing.T) {
	crew := bigShipCrew(AreaCoastal)
	for i, m := range crew {
		if m.ID == "3o" {
			crew[i].Certs[0].ExpiresAt = day(5) // 1月6日 08:00 到期
		}
	}
	rep := evalOne(t, Voyage{
		ID: "V9", Ship: bigShip, Area: AreaCoastal,
		Start: t0, End: t1, InitialCrew: crew,
	})
	if rep.Compliant {
		t.Fatal("want non-compliant after cert expiry")
	}
	if len(rep.Intervals) != 2 {
		t.Fatalf("want 2 intervals, got %d", len(rep.Intervals))
	}
	if !rep.Intervals[0].Compliant {
		t.Fatal("first interval should be compliant")
	}
	if rep.Intervals[1].Compliant {
		t.Fatal("second interval should be non-compliant")
	}
	if rep.Intervals[1].From != day(5) {
		t.Fatalf("expiry cut at %s, want %s", rep.Intervals[1].From, day(5))
	}
}

// 健康证中途到期同样使船员失效。
func TestHealthCertExpiresMidVoyage(t *testing.T) {
	crew := bigShipCrew(AreaCoastal)
	for i, m := range crew {
		if m.ID == "ab1" {
			crew[i].HealthCertExpiresAt = day(3)
		}
	}
	rep := evalOne(t, Voyage{
		ID: "V10", Ship: bigShip, Area: AreaCoastal,
		Start: t0, End: t1, InitialCrew: crew,
	})
	if rep.Compliant {
		t.Fatal("want non-compliant after health cert expiry")
	}
	if !rep.Intervals[0].Compliant || rep.Intervals[1].Compliant {
		t.Fatalf("unexpected interval results: %+v", rep.Intervals)
	}
}

// 换班先下后上:中间空档配员跌破下限。
func TestCrewChangeGap(t *testing.T) {
	replacement := mkCrew("3o-new", RankThirdOfficer, Level1, AreaCoastal)
	rep := evalOne(t, Voyage{
		ID: "V11", Ship: bigShip, Area: AreaCoastal,
		Start: t0, End: t1, InitialCrew: bigShipCrew(AreaCoastal),
		Events: []CrewEvent{
			{At: day(3), Type: EventSignOff, Port: "Shanghai", CrewID: "3o"},
			{At: day(4), Type: EventSignOn, Port: "Shanghai", Crew: &replacement},
		},
	})
	if rep.Compliant {
		t.Fatal("want non-compliant during crew change gap")
	}
	if len(rep.Intervals) != 3 {
		t.Fatalf("want 3 intervals, got %d", len(rep.Intervals))
	}
	if !rep.Intervals[0].Compliant || rep.Intervals[1].Compliant || !rep.Intervals[2].Compliant {
		t.Fatalf("unexpected compliance pattern: %v %v %v",
			rep.Intervals[0].Compliant, rep.Intervals[1].Compliant, rep.Intervals[2].Compliant)
	}
	if rep.Intervals[1].From != day(3) || rep.Intervals[1].To != day(4) {
		t.Fatalf("gap interval = [%s, %s)", rep.Intervals[1].From, rep.Intervals[1].To)
	}
}

// 同一时刻先下后上:不出现空档,航次合规。
func TestCrewChangeSameInstant(t *testing.T) {
	replacement := mkCrew("3o-new", RankThirdOfficer, Level1, AreaCoastal)
	rep := evalOne(t, Voyage{
		ID: "V12", Ship: bigShip, Area: AreaCoastal,
		Start: t0, End: t1, InitialCrew: bigShipCrew(AreaCoastal),
		Events: []CrewEvent{
			{At: day(3), Type: EventSignOff, Port: "Shanghai", CrewID: "3o"},
			{At: day(3), Type: EventSignOn, Port: "Shanghai", Crew: &replacement},
		},
	})
	if !rep.Compliant {
		t.Fatalf("simultaneous change should stay compliant: %+v", rep.Intervals)
	}
}

// 小船允许一人兼两职:300总吨/500kW 船,需 船长 大副 水手 轮机长 大管轮 机工 共6岗,
// 大副兼水手、大管轮兼机工,4人即可满足。
func TestDualRoleOnSmallShip(t *testing.T) {
	ship := Ship{Name: "TINY", GrossTonnage: 300, EnginePowerKW: 500}
	mkDual := func(id string, officer, rating Rank) CrewMember {
		return CrewMember{
			ID:   id,
			Name: id,
			Certs: []Certificate{
				{Rank: officer, Level: Level3, Area: AreaCoastal, ExpiresAt: t1.AddDate(0, 1, 0)},
				{Rank: rating, Level: Level3, Area: AreaCoastal, ExpiresAt: t1.AddDate(0, 1, 0)},
			},
			HealthCertExpiresAt: t1.AddDate(0, 1, 0),
		}
	}
	crew := []CrewMember{
		mkCrew("master", RankMaster, Level3, AreaCoastal),
		mkCrew("ce", RankChiefEngineer, Level3, AreaCoastal),
		mkDual("co+ab", RankChiefOfficer, RankAB),
		mkDual("2e+ol", RankSecondEngineer, RankOiler),
	}
	rep := evalOne(t, Voyage{
		ID: "V13", Ship: ship, Area: AreaCoastal,
		Start: t0, End: t1, InitialCrew: crew,
	})
	if !rep.Compliant {
		t.Fatalf("dual role should be allowed on small ship, unfilled: %v", rep.Intervals[0].Unfilled)
	}
}

// 同样的兼岗在大船上不允许。
func TestDualRoleNotAllowedOnBigShip(t *testing.T) {
	ship := Ship{Name: "MID", GrossTonnage: 600, EnginePowerKW: 1000}
	mkDual := func(id string, officer, rating Rank) CrewMember {
		return CrewMember{
			ID:   id,
			Name: id,
			Certs: []Certificate{
				{Rank: officer, Level: Level2, Area: AreaCoastal, ExpiresAt: t1.AddDate(0, 1, 0)},
				{Rank: rating, Level: Level2, Area: AreaCoastal, ExpiresAt: t1.AddDate(0, 1, 0)},
			},
			HealthCertExpiresAt: t1.AddDate(0, 1, 0),
		}
	}
	crew := []CrewMember{
		mkCrew("master", RankMaster, Level2, AreaCoastal),
		mkCrew("ce", RankChiefEngineer, Level2, AreaCoastal),
		mkDual("co+ab", RankChiefOfficer, RankAB),
		mkDual("2e+ol", RankSecondEngineer, RankOiler),
		mkCrew("3e", RankThirdEngineer, Level2, AreaCoastal),
		mkCrew("ab2", RankAB, Level2, AreaCoastal),
	}
	rep := evalOne(t, Voyage{
		ID: "V14", Ship: ship, Area: AreaCoastal,
		Start: t0, End: t1, InitialCrew: crew,
	})
	if rep.Compliant {
		t.Fatal("dual role must not be allowed on this ship")
	}
}

// 周期性无人值班机舱减免一名值班机工。
func TestAutomationReducesOilers(t *testing.T) {
	ship := bigShip
	ship.Automation = AutomationPeriodicUnattended
	crew := bigShipCrew(AreaCoastal)
	crew = crew[:len(crew)-1] // 只带2名机工
	rep := evalOne(t, Voyage{
		ID: "V15", Ship: ship, Area: AreaCoastal,
		Start: t0, End: t1, InitialCrew: crew,
	})
	if !rep.Compliant {
		t.Fatalf("automation should reduce oiler requirement, unfilled: %v", rep.Intervals[0].Unfilled)
	}
}

// 配员表档位检查。
func TestRequiredSlotsTable(t *testing.T) {
	cases := []struct {
		name string
		ship Ship
		want map[Rank]int
	}{
		{"level1", bigShip, map[Rank]int{
			RankMaster: 1, RankChiefOfficer: 1, RankSecondOfficer: 1, RankThirdOfficer: 1, RankAB: 3,
			RankChiefEngineer: 1, RankSecondEngineer: 1, RankThirdEngineer: 1, RankFourthEngineer: 1, RankOiler: 3,
		}},
		{"level2", Ship{GrossTonnage: 1500, EnginePowerKW: 1500}, map[Rank]int{
			RankMaster: 1, RankChiefOfficer: 1, RankSecondOfficer: 1, RankAB: 2,
			RankChiefEngineer: 1, RankSecondEngineer: 1, RankThirdEngineer: 1, RankOiler: 2,
		}},
		{"level3", Ship{GrossTonnage: 300, EnginePowerKW: 500}, map[Rank]int{
			RankMaster: 1, RankChiefOfficer: 1, RankAB: 1,
			RankChiefEngineer: 1, RankSecondEngineer: 1, RankOiler: 1,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := map[Rank]int{}
			for _, s := range RequiredSlots(tc.ship, AreaCoastal) {
				got[s.Rank]++
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for r, n := range tc.want {
				if got[r] != n {
					t.Fatalf("rank %v: got %d, want %d (all: %v)", r, got[r], n, got)
				}
			}
		})
	}
}

// 输入校验:航次结束必须晚于开始;未知船员下船报错。
func TestInputValidation(t *testing.T) {
	if _, err := Evaluate(Voyage{ID: "X", Ship: bigShip, Area: AreaCoastal, Start: t1, End: t0}); err == nil {
		t.Fatal("want error for end <= start")
	}
	_, err := Evaluate(Voyage{
		ID: "X", Ship: bigShip, Area: AreaCoastal, Start: t0, End: t1,
		Events: []CrewEvent{{At: day(2), Type: EventSignOff, CrewID: "ghost"}},
	})
	if err == nil {
		t.Fatal("want error for unknown sign-off")
	}
}
