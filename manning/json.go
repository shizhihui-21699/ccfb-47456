package manning

import (
	"encoding/json"
	"fmt"
)

func (r Rank) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

func (r *Rank) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	rank, ok := ParseRank(s)
	if !ok {
		return fmt.Errorf("unknown rank %q", s)
	}
	*r = rank
	return nil
}

func (a VoyageArea) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.String())
}

func (a *VoyageArea) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	area, ok := ParseVoyageArea(s)
	if !ok {
		return fmt.Errorf("unknown voyage area %q", s)
	}
	*a = area
	return nil
}

func (l AutomationLevel) MarshalJSON() ([]byte, error) {
	return json.Marshal(l.String())
}

func (l *AutomationLevel) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	level, ok := ParseAutomationLevel(s)
	if !ok {
		return fmt.Errorf("unknown automation level %q", s)
	}
	*l = level
	return nil
}
