package seed

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"table-asset-coverage/src/models"
)

func RunSeed(db *sql.DB) error {
	log.Println("Starting seed data...")

	if err := seedTableAssets(db); err != nil {
		return fmt.Errorf("failed to seed table assets: %w", err)
	}

	if err := seedOwnerShifts(db); err != nil {
		return fmt.Errorf("failed to seed owner shifts: %w", err)
	}

	if err := seedLeaveRecords(db); err != nil {
		return fmt.Errorf("failed to seed leave records: %w", err)
	}

	if err := seedImpactSubscribers(db); err != nil {
		return fmt.Errorf("failed to seed impact subscribers: %w", err)
	}

	log.Println("Seed data completed successfully")
	return nil
}

func seedTableAssets(db *sql.DB) error {
	assets := []struct {
		FullName               string
		Domain                 string
		Tier                   int
		SLAHour                int
		OwnerGroup             string
		DownstreamReports      string
		ActivePartitionPattern string
	}{
		{"ods_user_behavior_log", "ods", 5, 4, "data_team_a", "dws_user_summary,dws_user_profile", "yyyyMMdd"},
		{"dws_user_summary", "dws", 5, 8, "data_team_a", "ads_user_dashboard", "yyyyMMdd"},
		{"dws_user_profile", "dws", 4, 12, "data_team_a", "ads_user_dashboard,ads_marketing_target", "yyyyMMdd"},
		{"ads_user_dashboard", "ads", 5, 4, "data_team_a", "bi_user_metrics", "yyyyMMdd"},
		{"ads_marketing_target", "ads", 4, 8, "data_team_b", "bi_marketing_report", "yyyyMMdd"},
		{"ods_order_detail", "ods", 5, 2, "data_team_b", "dws_order_summary,dws_revenue_report", "yyyyMMdd"},
		{"dws_order_summary", "dws", 5, 6, "data_team_b", "ads_order_dashboard", "yyyyMMdd"},
		{"dws_revenue_report", "dws", 4, 8, "data_team_b", "ads_revenue_dashboard", "yyyyMMdd"},
		{"ads_order_dashboard", "ads", 5, 4, "data_team_b", "bi_order_metrics", "yyyyMMdd"},
		{"ads_revenue_dashboard", "ads", 4, 6, "data_team_b", "bi_revenue_report", "yyyyMMdd"},
		{"ods_product_catalog", "ods", 3, 24, "data_team_c", "dws_product_analysis", "yyyyMMdd"},
		{"dws_product_analysis", "dws", 3, 24, "data_team_c", "ads_product_recommendation", "yyyyMMdd"},
		{"ads_product_recommendation", "ads", 3, 12, "data_team_c", "bi_product_insights", "yyyyMMdd"},
		{"dim_user_info", "dim", 4, 24, "data_team_a", "dws_user_summary,dws_user_profile", "yyyyMMdd"},
		{"dim_product_info", "dim", 3, 24, "data_team_c", "dws_product_analysis", "yyyyMMdd"},
		{"ods_payment_record", "ods", 5, 2, "data_team_b", "dws_payment_summary", "yyyyMMdd"},
		{"dws_payment_summary", "dws", 4, 6, "data_team_b", "ads_payment_dashboard", "yyyyMMdd"},
		{"ads_payment_dashboard", "ads", 4, 4, "data_team_b", "bi_payment_report", "yyyyMMdd"},
		{"ods_inventory_snapshot", "ods", 2, 48, "data_team_c", "dws_inventory_analysis", "yyyyMMdd"},
		{"dws_inventory_analysis", "dws", 2, 48, "data_team_c", "ads_inventory_alert", "yyyyMMdd"},
	}

	query := `INSERT INTO table_assets (full_name, domain, tier, sla_hour, owner_group, downstream_reports, active_partition_pattern)
	          VALUES (?, ?, ?, ?, ?, ?, ?)`

	for _, asset := range assets {
		_, err := db.Exec(query, asset.FullName, asset.Domain, asset.Tier, asset.SLAHour, asset.OwnerGroup, asset.DownstreamReports, asset.ActivePartitionPattern)
		if err != nil {
			log.Printf("Warning: failed to insert asset %s: %v", asset.FullName, err)
		}
	}

	log.Printf("Seeded %d table assets", len(assets))
	return nil
}

func seedOwnerShifts(db *sql.DB) error {
	shifts := []struct {
		AssetFullName     string
		WeekNo            string
		PrimaryEmployeeNo string
		BackupEmployeeNo  string
		Status            models.ShiftStatus
	}{
		{"ods_user_behavior_log", "2025-W21", "EMP001", "EMP002", models.ShiftStatusConfirmed},
		{"dws_user_summary", "2025-W21", "EMP001", "EMP003", models.ShiftStatusConfirmed},
		{"dws_user_profile", "2025-W21", "EMP002", "", models.ShiftStatusConfirmed},
		{"ads_user_dashboard", "2025-W21", "EMP003", "EMP001", models.ShiftStatusConfirmed},
		{"ads_marketing_target", "2025-W21", "EMP004", "EMP005", models.ShiftStatusConfirmed},
		{"ods_order_detail", "2025-W21", "EMP004", "EMP006", models.ShiftStatusConfirmed},
		{"dws_order_summary", "2025-W21", "EMP005", "EMP004", models.ShiftStatusConfirmed},
		{"dws_revenue_report", "2025-W21", "EMP006", "", models.ShiftStatusConfirmed},
		{"ads_order_dashboard", "2025-W21", "EMP007", "EMP008", models.ShiftStatusConfirmed},
		{"ads_revenue_dashboard", "2025-W21", "EMP008", "EMP007", models.ShiftStatusConfirmed},
		{"ods_product_catalog", "2025-W21", "EMP009", "EMP010", models.ShiftStatusConfirmed},
		{"dws_product_analysis", "2025-W21", "EMP010", "", models.ShiftStatusConfirmed},
		{"ads_product_recommendation", "2025-W21", "EMP011", "EMP009", models.ShiftStatusConfirmed},
		{"dim_user_info", "2025-W21", "EMP001", "EMP002", models.ShiftStatusConfirmed},
		{"dim_product_info", "2025-W21", "EMP010", "EMP011", models.ShiftStatusConfirmed},
		{"ods_payment_record", "2025-W21", "EMP004", "EMP006", models.ShiftStatusPending},
		{"dws_payment_summary", "2025-W21", "EMP005", "", models.ShiftStatusPending},
		{"ads_payment_dashboard", "2025-W21", "EMP006", "EMP004", models.ShiftStatusPending},
		{"ods_inventory_snapshot", "2025-W21", "EMP011", "", models.ShiftStatusCancelled},
		{"dws_inventory_analysis", "2025-W21", "EMP012", "EMP011", models.ShiftStatusConfirmed},

		{"ods_user_behavior_log", "2025-W22", "EMP002", "EMP001", models.ShiftStatusConfirmed},
		{"dws_user_summary", "2025-W22", "EMP002", "EMP003", models.ShiftStatusConfirmed},
		{"dws_user_profile", "2025-W22", "EMP003", "", models.ShiftStatusConfirmed},
		{"ads_user_dashboard", "2025-W22", "EMP001", "EMP002", models.ShiftStatusConfirmed},
		{"ods_order_detail", "2025-W22", "EMP005", "EMP004", models.ShiftStatusConfirmed},
		{"dws_order_summary", "2025-W22", "EMP004", "EMP005", models.ShiftStatusConfirmed},
		{"dws_revenue_report", "2025-W22", "EMP006", "EMP007", models.ShiftStatusConfirmed},
		{"ads_order_dashboard", "2025-W22", "EMP008", "", models.ShiftStatusConfirmed},
		{"ads_revenue_dashboard", "2025-W22", "EMP007", "EMP008", models.ShiftStatusConfirmed},
	}

	query := `INSERT INTO owner_shifts (asset_full_name, week_no, primary_employee_no, backup_employee_no, status)
	          VALUES (?, ?, ?, ?, ?)`

	for _, shift := range shifts {
		_, err := db.Exec(query, shift.AssetFullName, shift.WeekNo, shift.PrimaryEmployeeNo, shift.BackupEmployeeNo, shift.Status)
		if err != nil {
			log.Printf("Warning: failed to insert shift %s-%s: %v", shift.AssetFullName, shift.WeekNo, err)
		}
	}

	log.Printf("Seeded %d owner shifts", len(shifts))
	return nil
}

func seedLeaveRecords(db *sql.DB) error {
	now := time.Now()
	leaves := []struct {
		EmployeeNo     string
		LeaveType      models.LeaveType
		FromAt         time.Time
		ToAt           time.Time
		ApprovalTicket string
		Status         models.LeaveStatus
	}{
		{"EMP001", models.LeaveTypeAnnual, now.AddDate(0, 0, 5), now.AddDate(0, 0, 9), "LEAVE-2025-001", models.LeaveStatusApproved},
		{"EMP002", models.LeaveTypeSick, now.AddDate(0, 0, 3), now.AddDate(0, 0, 4), "LEAVE-2025-002", models.LeaveStatusApproved},
		{"EMP003", models.LeaveTypePersonal, now.AddDate(0, 0, 10), now.AddDate(0, 0, 12), "LEAVE-2025-003", models.LeaveStatusPending},
		{"EMP004", models.LeaveTypeAnnual, now.AddDate(0, 0, 15), now.AddDate(0, 0, 20), "LEAVE-2025-004", models.LeaveStatusApproved},
		{"EMP005", models.LeaveTypeSick, now.AddDate(0, 0, -2), now.AddDate(0, 0, -1), "LEAVE-2025-005", models.LeaveStatusApproved},
		{"EMP006", models.LeaveTypeAnnual, now.AddDate(0, 0, 7), now.AddDate(0, 0, 14), "LEAVE-2025-006", models.LeaveStatusRejected},
		{"EMP007", models.LeaveTypePersonal, now.AddDate(0, 0, 20), now.AddDate(0, 0, 22), "LEAVE-2025-007", models.LeaveStatusPending},
		{"EMP008", models.LeaveTypeAnnual, now.AddDate(0, 0, 25), now.AddDate(0, 0, 30), "LEAVE-2025-008", models.LeaveStatusApproved},
		{"EMP009", models.LeaveTypeSick, now.AddDate(0, 0, 1), now.AddDate(0, 0, 2), "LEAVE-2025-009", models.LeaveStatusApproved},
		{"EMP010", models.LeaveTypeAnnual, now.AddDate(0, 0, -5), now.AddDate(0, 0, -3), "LEAVE-2025-010", models.LeaveStatusCancelled},
	}

	query := `INSERT INTO leave_records (employee_no, leave_type, from_at, to_at, approval_ticket, status)
	          VALUES (?, ?, ?, ?, ?, ?)`

	for _, leave := range leaves {
		_, err := db.Exec(query, leave.EmployeeNo, leave.LeaveType, leave.FromAt, leave.ToAt, leave.ApprovalTicket, leave.Status)
		if err != nil {
			log.Printf("Warning: failed to insert leave for %s: %v", leave.EmployeeNo, err)
		}
	}

	log.Printf("Seeded %d leave records", len(leaves))
	return nil
}

func seedImpactSubscribers(db *sql.DB) error {
	subscribers := []struct {
		AssetFullName    string
		SubscriberTeam   string
		ReportSlug       string
		BusinessContact  string
		NotifyPreference models.NotifyPreference
	}{
		{"ods_user_behavior_log", "growth_team", "growth_daily_report", "growth_lead@company.com", models.NotifyPreferenceEmail},
		{"dws_user_summary", "growth_team", "growth_daily_report", "growth_lead@company.com", models.NotifyPreferenceBoth},
		{"ads_user_dashboard", "bi_team", "user_metrics_dashboard", "bi_manager@company.com", models.NotifyPreferenceSlack},
		{"ads_marketing_target", "marketing_team", "marketing_campaign_report", "marketing_lead@company.com", models.NotifyPreferenceEmail},
		{"ods_order_detail", "ops_team", "ops_daily_brief", "ops_manager@company.com", models.NotifyPreferenceBoth},
		{"dws_order_summary", "ops_team", "ops_daily_brief", "ops_manager@company.com", models.NotifyPreferenceEmail},
		{"ads_order_dashboard", "bi_team", "order_metrics_dashboard", "bi_manager@company.com", models.NotifyPreferenceSlack},
		{"ads_revenue_dashboard", "finance_team", "revenue_report", "finance_lead@company.com", models.NotifyPreferenceBoth},
		{"ods_product_catalog", "product_team", "product_catalog_sync", "product_manager@company.com", models.NotifyPreferenceEmail},
		{"ads_product_recommendation", "product_team", "recommendation_report", "product_manager@company.com", models.NotifyPreferenceBoth},
		{"ods_payment_record", "finance_team", "payment_reconciliation", "finance_lead@company.com", models.NotifyPreferenceEmail},
		{"ads_payment_dashboard", "finance_team", "payment_reconciliation", "finance_lead@company.com", models.NotifyPreferenceBoth},
	}

	query := `INSERT INTO impact_subscribers (asset_full_name, subscriber_team, report_slug, business_contact, notify_preference)
	          VALUES (?, ?, ?, ?, ?)`

	for _, sub := range subscribers {
		_, err := db.Exec(query, sub.AssetFullName, sub.SubscriberTeam, sub.ReportSlug, sub.BusinessContact, sub.NotifyPreference)
		if err != nil {
			log.Printf("Warning: failed to insert subscriber for %s: %v", sub.AssetFullName, err)
		}
	}

	log.Printf("Seeded %d impact subscribers", len(subscribers))
	return nil
}
