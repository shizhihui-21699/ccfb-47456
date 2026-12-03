// Package manning 实现海船最低安全配员校验的核心规则引擎。
//
// 规则参照《中华人民共和国海船船员适任考试和发证规则》与
// 《船舶最低安全配员规则》做了简化,简化点见 README.md。
package manning

import "time"

// Department 船员部门。
type Department string

const (
	DeptDeck   Department = "deck"   // 甲板部
	DeptEngine Department = "engine" // 轮机部
)

// Rank 职务。甲板部与轮机部各自内部按等级递增,
// 高职务适任证书可以顶替同部门低职务岗位(专职岗位除外)。
type Rank int

const (
	RankNone Rank = iota
	// 甲板部(由低到高)
	RankAB            // 值班水手(普通船员)
	RankThirdOfficer  // 三副
	RankSecondOfficer // 二副
	RankChiefOfficer  // 大副
	RankMaster        // 船长
	// 轮机部(由低到高)
	RankOiler          // 值班机工(普通船员)
	RankFourthEngineer // 三管轮
	RankThirdEngineer  // 二管轮
	RankSecondEngineer // 大管轮
	RankChiefEngineer  // 轮机长
)

// Department 返回职务所属部门。
func (r Rank) Department() Department {
	if r >= RankOiler {
		return DeptEngine
	}
	return DeptDeck
}

// IsOfficer 区分高级船员与普通船员(水手/机工)。
// 高级船员证书不能顶普通船员岗位,反之亦然。
func (r Rank) IsOfficer() bool {
	return r != RankAB && r != RankOiler && r != RankNone
}

func (r Rank) String() string {
	switch r {
	case RankAB:
		return "ab"
	case RankThirdOfficer:
		return "third_officer"
	case RankSecondOfficer:
		return "second_officer"
	case RankChiefOfficer:
		return "chief_officer"
	case RankMaster:
		return "master"
	case RankOiler:
		return "oiler"
	case RankFourthEngineer:
		return "fourth_engineer"
	case RankThirdEngineer:
		return "third_engineer"
	case RankSecondEngineer:
		return "second_engineer"
	case RankChiefEngineer:
		return "chief_engineer"
	}
	return "none"
}

// ParseRank 从字符串解析职务。
func ParseRank(s string) (Rank, bool) {
	switch s {
	case "ab":
		return RankAB, true
	case "third_officer":
		return RankThirdOfficer, true
	case "second_officer":
		return RankSecondOfficer, true
	case "chief_officer":
		return RankChiefOfficer, true
	case "master":
		return RankMaster, true
	case "oiler":
		return RankOiler, true
	case "fourth_engineer":
		return RankFourthEngineer, true
	case "third_engineer":
		return RankThirdEngineer, true
	case "second_engineer":
		return RankSecondEngineer, true
	case "chief_engineer":
		return RankChiefEngineer, true
	}
	return RankNone, false
}

// CertLevel 适任证书等级:1=一等(最高),2=二等,3=三等。
// 高等级证书可在低等级船舶上任职,反之不行。
type CertLevel int

const (
	Level1 CertLevel = 1 // 一等:3000总吨及以上 / 3000kW及以上
	Level2 CertLevel = 2 // 二等:500~3000总吨 / 750~3000kW
	Level3 CertLevel = 3 // 三等:500总吨以下 / 750kW以下
)

// VoyageArea 航区,数值越大航区越广,高航区证书覆盖低航区。
type VoyageArea int

const (
	AreaNearshore VoyageArea = iota + 1 // 近岸航区
	AreaCoastal                         // 沿海航区
	AreaNearOcean                       // 近洋航区
	AreaUnlimited                       // 无限航区
)

func (a VoyageArea) String() string {
	switch a {
	case AreaNearshore:
		return "nearshore"
	case AreaCoastal:
		return "coastal"
	case AreaNearOcean:
		return "near_ocean"
	case AreaUnlimited:
		return "unlimited"
	}
	return "unknown"
}

// ParseVoyageArea 从字符串解析航区。
func ParseVoyageArea(s string) (VoyageArea, bool) {
	switch s {
	case "nearshore":
		return AreaNearshore, true
	case "coastal":
		return AreaCoastal, true
	case "near_ocean":
		return AreaNearOcean, true
	case "unlimited":
		return AreaUnlimited, true
	}
	return 0, false
}

// AutomationLevel 机舱自动化程度。
type AutomationLevel int

const (
	AutomationNone AutomationLevel = iota
	// AutomationPeriodicUnattended 周期性无人值班机舱,可减免一名值班机工。
	AutomationPeriodicUnattended
)

func (a AutomationLevel) String() string {
	if a == AutomationPeriodicUnattended {
		return "periodic_unattended"
	}
	return "none"
}

// ParseAutomationLevel 从字符串解析自动化等级。
func ParseAutomationLevel(s string) (AutomationLevel, bool) {
	switch s {
	case "none", "":
		return AutomationNone, true
	case "periodic_unattended":
		return AutomationPeriodicUnattended, true
	}
	return 0, false
}

// Certificate 海船船员适任证书。
type Certificate struct {
	Rank      Rank       `json:"rank"`
	Level     CertLevel  `json:"level"` // 1/2/3 等
	Area      VoyageArea `json:"area"`
	ExpiresAt time.Time  `json:"expires_at"`
}

// Covers 判断证书在时刻 at 是否覆盖要求的等级与航区(且未过期)。
func (c Certificate) Covers(reqLevel CertLevel, reqArea VoyageArea, at time.Time) bool {
	return c.Level <= reqLevel && c.Area >= reqArea && at.Before(c.ExpiresAt)
}

// CrewMember 船员。
type CrewMember struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Certs 持有的适任证书,可多本(如同持甲板部不同职务证书)。
	Certs []Certificate `json:"certs"`
	// HealthCertExpiresAt 健康证明到期时刻。
	HealthCertExpiresAt time.Time `json:"health_cert_expires_at"`
}

// HealthValidAt 健康证在 at 时刻是否有效。
func (m CrewMember) HealthValidAt(at time.Time) bool {
	return at.Before(m.HealthCertExpiresAt)
}

// Ship 船舶参数,决定最低安全配员表与所需证书等级。
type Ship struct {
	Name          string          `json:"name"`
	GrossTonnage  int             `json:"gross_tonnage"`
	EnginePowerKW int             `json:"engine_power_kw"`
	Automation    AutomationLevel `json:"automation"`
}

// DeckCertLevel 甲板部职务要求的证书等级(按总吨)。
func (s Ship) DeckCertLevel() CertLevel {
	switch {
	case s.GrossTonnage >= 3000:
		return Level1
	case s.GrossTonnage >= 500:
		return Level2
	default:
		return Level3
	}
}

// EngineCertLevel 轮机部职务要求的证书等级(按主机功率)。
func (s Ship) EngineCertLevel() CertLevel {
	switch {
	case s.EnginePowerKW >= 3000:
		return Level1
	case s.EnginePowerKW >= 750:
		return Level2
	default:
		return Level3
	}
}

// DualRoleAllowed 一人兼两职仅在小船上有限允许:
// 500总吨以下且主机功率750kW以下。
func (s Ship) DualRoleAllowed() bool {
	return s.GrossTonnage < 500 && s.EnginePowerKW < 750
}
