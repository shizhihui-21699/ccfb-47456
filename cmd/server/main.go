// 最低安全配员校验服务 HTTP 入口。
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"

	"crewmanning/manning"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/voyages/validate", handleValidate)
	mux.HandleFunc("GET /api/v1/manning-table", handleManningTable)

	addr := ":" + getenv("PORT", "8080")
	log.Printf("manning check service listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

// handleValidate 校验一个航次的最低安全配员。
// 请求体即 manning.Voyage 的 JSON 表示,响应为 manning.Report。
func handleValidate(w http.ResponseWriter, r *http.Request) {
	var v manning.Voyage
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}
	rep, err := manning.Evaluate(v)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	status := http.StatusOK
	if !rep.Compliant {
		status = http.StatusConflict // 409: 航次存在配员不足的时段
	}
	writeJSON(w, status, rep)
}

// handleManningTable 按船舶参数返回最低安全配员表。
// 例: /api/v1/manning-table?gt=5000&kw=4000&automation=periodic_unattended&area=coastal
func handleManningTable(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	gt, err := strconv.Atoi(q.Get("gt"))
	if err != nil || gt <= 0 {
		writeError(w, http.StatusBadRequest, "query param gt (gross tonnage) must be a positive integer")
		return
	}
	kw, err := strconv.Atoi(q.Get("kw"))
	if err != nil || kw <= 0 {
		writeError(w, http.StatusBadRequest, "query param kw (engine power) must be a positive integer")
		return
	}
	auto, ok := manning.ParseAutomationLevel(q.Get("automation"))
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown automation level")
		return
	}
	area, ok := manning.ParseVoyageArea(q.Get("area"))
	if !ok {
		writeError(w, http.StatusBadRequest, "unknown voyage area")
		return
	}
	ship := manning.Ship{GrossTonnage: gt, EnginePowerKW: kw, Automation: auto}
	writeJSON(w, http.StatusOK, map[string]any{
		"ship":            ship,
		"area":            area,
		"dual_role_allow": ship.DualRoleAllowed(),
		"required":        manning.RequiredSlots(ship, area),
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
