package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

var validTrainingTypes = map[string]bool{
	"有氧慢跑": true,
	"节奏跑":   true,
	"间歇跑":   true,
	"长距离":   true,
	"恢复跑":   true,
}

var validTargetRaces = map[string]bool{
	"5K":   true,
	"10K":  true,
	"半马": true,
	"全马": true,
}

var validCamperStatuses = map[string]bool{
	"训练中": true,
	"休息":   true,
	"退营":   true,
}

func validateTrainingType(t string) error {
	if !validTrainingTypes[t] {
		return fmt.Errorf("无效的训练类型: %s，可选值: 有氧慢跑、节奏跑、间歇跑、长距离、恢复跑", t)
	}
	return nil
}

func validateTargetRace(r string) error {
	if !validTargetRaces[r] {
		return fmt.Errorf("无效的目标赛事: %s，可选值: 5K、10K、半马、全马", r)
	}
	return nil
}

func validateCamperStatus(s string) error {
	if !validCamperStatuses[s] {
		return fmt.Errorf("无效的营员状态: %s，可选值: 训练中、休息、退营", s)
	}
	return nil
}

func validatePositiveInt(v int, fieldName string) error {
	if v <= 0 {
		return fmt.Errorf("%s必须为正整数", fieldName)
	}
	return nil
}

type Camper struct {
	ID            int    `json:"id"`
	Nickname      string `json:"nickname"`
	Phone         string `json:"phone"`
	TargetRace    string `json:"target_race"`
	BestTimeSec   int    `json:"best_time_sec"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
}

type TrainingPlan struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Type         string `json:"type"`
	DistanceKm   int    `json:"distance_km"`
	PlanDate     string `json:"plan_date"`
	CreatedAt    string `json:"created_at"`
}

type CompletionRecord struct {
	ID             int `json:"id"`
	CamperID       int `json:"camper_id"`
	PlanID         int `json:"plan_id"`
	ActualDistance int `json:"actual_distance"`
	TimeSec        int `json:"time_sec"`
	HeartRate      int `json:"heart_rate"`
	CreatedAt      string `json:"created_at"`
}

type CamperMonthlyStats struct {
	CamperID      int    `json:"camper_id"`
	Nickname      string `json:"nickname"`
	TrainingCount int    `json:"training_count"`
	TotalDistance int    `json:"total_distance"`
}

type TypeMonthlyStats struct {
	Type          string  `json:"type"`
	Count         int     `json:"count"`
	AvgPaceSecPerKm float64 `json:"avg_pace_sec_per_km"`
}

type PlanStats struct {
	PlanID        int     `json:"plan_id"`
	PlanName      string  `json:"plan_name"`
	CompleteCount int     `json:"complete_count"`
	AvgTimeSec    float64 `json:"avg_time_sec"`
}

func InitDB() error {
	var err error
	db, err = sql.Open("sqlite3", "./marathon_camp.db")
	if err != nil {
		return err
	}

	createTablesSQL := `
	CREATE TABLE IF NOT EXISTS campers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nickname TEXT NOT NULL,
		phone TEXT NOT NULL,
		target_race TEXT NOT NULL,
		best_time_sec INTEGER NOT NULL,
		status TEXT NOT NULL DEFAULT '训练中',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS training_plans (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		distance_km INTEGER NOT NULL,
		plan_date DATE NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS completion_records (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		camper_id INTEGER NOT NULL,
		plan_id INTEGER NOT NULL,
		actual_distance INTEGER NOT NULL,
		time_sec INTEGER NOT NULL,
		heart_rate INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(camper_id, plan_id),
		FOREIGN KEY (camper_id) REFERENCES campers(id),
		FOREIGN KEY (plan_id) REFERENCES training_plans(id)
	);
	`

	_, err = db.Exec(createTablesSQL)
	return err
}

func GetCampers() ([]Camper, error) {
	rows, err := db.Query("SELECT id, nickname, phone, target_race, best_time_sec, status, created_at FROM campers ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var campers []Camper
	for rows.Next() {
		var c Camper
		err := rows.Scan(&c.ID, &c.Nickname, &c.Phone, &c.TargetRace, &c.BestTimeSec, &c.Status, &c.CreatedAt)
		if err != nil {
			return nil, err
		}
		campers = append(campers, c)
	}
	return campers, nil
}

func CreateCamper(c *Camper) error {
	if err := validateTargetRace(c.TargetRace); err != nil {
		return err
	}
	if err := validateCamperStatus(c.Status); err != nil {
		return err
	}
	if err := validatePositiveInt(c.BestTimeSec, "最佳成绩"); err != nil {
		return err
	}
	res, err := db.Exec(
		"INSERT INTO campers (nickname, phone, target_race, best_time_sec, status) VALUES (?, ?, ?, ?, ?)",
		c.Nickname, c.Phone, c.TargetRace, c.BestTimeSec, c.Status,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	c.ID = int(id)
	return nil
}

func UpdateCamper(c *Camper) error {
	if err := validateTargetRace(c.TargetRace); err != nil {
		return err
	}
	if err := validateCamperStatus(c.Status); err != nil {
		return err
	}
	if err := validatePositiveInt(c.BestTimeSec, "最佳成绩"); err != nil {
		return err
	}
	_, err := db.Exec(
		"UPDATE campers SET nickname=?, phone=?, target_race=?, best_time_sec=?, status=? WHERE id=?",
		c.Nickname, c.Phone, c.TargetRace, c.BestTimeSec, c.Status, c.ID,
	)
	return err
}

func DeleteCamper(id int) error {
	_, err := db.Exec("DELETE FROM campers WHERE id=?", id)
	return err
}

func GetCamperStatus(id int) (string, error) {
	var status string
	err := db.QueryRow("SELECT status FROM campers WHERE id=?", id).Scan(&status)
	return status, err
}

func GetTrainingPlans() ([]TrainingPlan, error) {
	rows, err := db.Query("SELECT id, name, type, distance_km, plan_date, created_at FROM training_plans ORDER BY plan_date DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plans []TrainingPlan
	for rows.Next() {
		var p TrainingPlan
		err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.DistanceKm, &p.PlanDate, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		plans = append(plans, p)
	}
	return plans, nil
}

func CreateTrainingPlan(p *TrainingPlan) error {
	if err := validateTrainingType(p.Type); err != nil {
		return err
	}
	if err := validatePositiveInt(p.DistanceKm, "目标距离"); err != nil {
		return err
	}
	res, err := db.Exec(
		"INSERT INTO training_plans (name, type, distance_km, plan_date) VALUES (?, ?, ?, ?)",
		p.Name, p.Type, p.DistanceKm, p.PlanDate,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	p.ID = int(id)
	return nil
}

func UpdateTrainingPlan(p *TrainingPlan) error {
	if err := validateTrainingType(p.Type); err != nil {
		return err
	}
	if err := validatePositiveInt(p.DistanceKm, "目标距离"); err != nil {
		return err
	}
	_, err := db.Exec(
		"UPDATE training_plans SET name=?, type=?, distance_km=?, plan_date=? WHERE id=?",
		p.Name, p.Type, p.DistanceKm, p.PlanDate, p.ID,
	)
	return err
}

func DeleteTrainingPlan(id int) error {
	_, err := db.Exec("DELETE FROM training_plans WHERE id=?", id)
	return err
}

func GetCompletionRecords() ([]CompletionRecord, error) {
	rows, err := db.Query("SELECT id, camper_id, plan_id, actual_distance, time_sec, heart_rate, created_at FROM completion_records ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []CompletionRecord
	for rows.Next() {
		var r CompletionRecord
		err := rows.Scan(&r.ID, &r.CamperID, &r.PlanID, &r.ActualDistance, &r.TimeSec, &r.HeartRate, &r.CreatedAt)
		if err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	return records, nil
}

func HasCompletionRecord(camperID, planID int) (bool, error) {
	var count int
	err := db.QueryRow(
		"SELECT COUNT(*) FROM completion_records WHERE camper_id=? AND plan_id=?",
		camperID, planID,
	).Scan(&count)
	return count > 0, err
}

func CreateCompletionRecord(r *CompletionRecord) error {
	if err := validatePositiveInt(r.ActualDistance, "实际距离"); err != nil {
		return err
	}
	if err := validatePositiveInt(r.TimeSec, "用时"); err != nil {
		return err
	}
	if err := validatePositiveInt(r.HeartRate, "心率"); err != nil {
		return err
	}

	status, err := GetCamperStatus(r.CamperID)
	if err != nil {
		return fmt.Errorf("获取营员状态失败: %v", err)
	}
	if status != "训练中" {
		return fmt.Errorf("只有训练中状态的营员才能提交完成记录")
	}

	exists, err := HasCompletionRecord(r.CamperID, r.PlanID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("该营员已提交过此计划的完成记录")
	}

	res, err := db.Exec(
		"INSERT INTO completion_records (camper_id, plan_id, actual_distance, time_sec, heart_rate) VALUES (?, ?, ?, ?, ?)",
		r.CamperID, r.PlanID, r.ActualDistance, r.TimeSec, r.HeartRate,
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	r.ID = int(id)
	return nil
}

func GetCamperMonthlyStats(camperID int) (*CamperMonthlyStats, error) {
	now := time.Now()
	year, month, _ := now.Date()
	startDate := fmt.Sprintf("%04d-%02d-01", year, month)
	endDate := fmt.Sprintf("%04d-%02d-01", year, month+1)

	var stats CamperMonthlyStats
	stats.CamperID = camperID

	err := db.QueryRow("SELECT nickname FROM campers WHERE id=?", camperID).Scan(&stats.Nickname)
	if err != nil {
		return nil, fmt.Errorf("营员不存在: %v", err)
	}

	err = db.QueryRow(`
		SELECT COUNT(*), COALESCE(SUM(actual_distance), 0)
		FROM completion_records
		WHERE camper_id=? AND created_at >= ? AND created_at < ?
	`, camperID, startDate, endDate).Scan(&stats.TrainingCount, &stats.TotalDistance)
	if err != nil {
		return nil, err
	}

	return &stats, nil
}

func GetTypeMonthlyStats() ([]TypeMonthlyStats, error) {
	now := time.Now()
	year, month, _ := now.Date()
	startDate := fmt.Sprintf("%04d-%02d-01", year, month)
	endDate := fmt.Sprintf("%04d-%02d-01", year, month+1)

	rows, err := db.Query(`
		SELECT tp.type, COUNT(*) as count, 
		       CASE WHEN SUM(cr.actual_distance) > 0 
		            THEN CAST(SUM(cr.time_sec) AS FLOAT) / SUM(cr.actual_distance)
		            ELSE 0 
		       END as avg_pace
		FROM completion_records cr
		JOIN training_plans tp ON cr.plan_id = tp.id
		WHERE cr.created_at >= ? AND cr.created_at < ?
		GROUP BY tp.type
		ORDER BY count DESC
	`, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []TypeMonthlyStats
	for rows.Next() {
		var s TypeMonthlyStats
		err := rows.Scan(&s.Type, &s.Count, &s.AvgPaceSecPerKm)
		if err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, nil
}

func GetPlanStats(planID int) (*PlanStats, error) {
	var stats PlanStats
	stats.PlanID = planID

	err := db.QueryRow("SELECT name FROM training_plans WHERE id=?", planID).Scan(&stats.PlanName)
	if err != nil {
		return nil, fmt.Errorf("训练计划不存在: %v", err)
	}

	err = db.QueryRow(`
		SELECT COUNT(*), COALESCE(AVG(time_sec), 0)
		FROM completion_records
		WHERE plan_id=?
	`, planID).Scan(&stats.CompleteCount, &stats.AvgTimeSec)
	if err != nil {
		return nil, err
	}

	return &stats, nil
}
