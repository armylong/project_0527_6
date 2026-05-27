-- TableAsset: 表资产
CREATE TABLE IF NOT EXISTS table_assets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    full_name TEXT NOT NULL UNIQUE,
    domain TEXT NOT NULL,
    tier INTEGER NOT NULL DEFAULT 1,
    sla_hour INTEGER NOT NULL DEFAULT 24,
    owner_group TEXT NOT NULL,
    downstream_reports TEXT,
    active_partition_pattern TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- OwnerShift: 轮值记录
CREATE TABLE IF NOT EXISTS owner_shifts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    asset_full_name TEXT NOT NULL,
    week_no TEXT NOT NULL,
    primary_employee_no TEXT NOT NULL,
    backup_employee_no TEXT,
    leave_calendar_ref TEXT,
    handover_start_at DATETIME,
    handover_end_at DATETIME,
    status TEXT DEFAULT 'pending',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (asset_full_name) REFERENCES table_assets(full_name),
    UNIQUE(asset_full_name, week_no)
);

-- LeaveRecord: 请假记录
CREATE TABLE IF NOT EXISTS leave_records (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    employee_no TEXT NOT NULL,
    leave_type TEXT NOT NULL,
    from_at DATETIME NOT NULL,
    to_at DATETIME NOT NULL,
    approval_ticket TEXT,
    status TEXT DEFAULT 'pending',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- ImpactSubscriber: 订阅人
CREATE TABLE IF NOT EXISTS impact_subscribers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    asset_full_name TEXT NOT NULL,
    subscriber_team TEXT NOT NULL,
    report_slug TEXT NOT NULL,
    business_contact TEXT NOT NULL,
    notify_preference TEXT DEFAULT 'email',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (asset_full_name) REFERENCES table_assets(full_name)
);

-- CoverageSnapshot: 覆盖率快照
CREATE TABLE IF NOT EXISTS coverage_snapshots (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    week_no TEXT NOT NULL,
    asset_count INTEGER NOT NULL DEFAULT 0,
    covered_critical_count INTEGER NOT NULL DEFAULT 0,
    gap_asset_names TEXT,
    coverage_rate REAL NOT NULL DEFAULT 0,
    calculated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(week_no)
);

-- ShiftAuditLog: 换班审计日志
CREATE TABLE IF NOT EXISTS shift_audit_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    shift_id INTEGER NOT NULL,
    action TEXT NOT NULL,
    old_primary_employee_no TEXT,
    new_primary_employee_no TEXT,
    old_backup_employee_no TEXT,
    new_backup_employee_no TEXT,
    operator TEXT NOT NULL,
    reason TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (shift_id) REFERENCES owner_shifts(id)
);

-- WeeklyReport: 周报
CREATE TABLE IF NOT EXISTS weekly_reports (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    week_no TEXT NOT NULL UNIQUE,
    total_assets INTEGER NOT NULL DEFAULT 0,
    covered_assets INTEGER NOT NULL DEFAULT 0,
    critical_gaps TEXT,
    overload_employees TEXT,
    leave_impacts TEXT,
    generated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- EmployeeLoad: 员工负载统计
CREATE TABLE IF NOT EXISTS employee_loads (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    employee_no TEXT NOT NULL,
    week_no TEXT NOT NULL,
    primary_asset_count INTEGER NOT NULL DEFAULT 0,
    backup_asset_count INTEGER NOT NULL DEFAULT 0,
    is_overloaded BOOLEAN DEFAULT FALSE,
    calculated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(employee_no, week_no)
);

-- 索引
CREATE INDEX IF NOT EXISTS idx_table_assets_tier ON table_assets(tier);
CREATE INDEX IF NOT EXISTS idx_table_assets_domain ON table_assets(domain);
CREATE INDEX IF NOT EXISTS idx_owner_shifts_week ON owner_shifts(week_no);
CREATE INDEX IF NOT EXISTS idx_owner_shifts_primary ON owner_shifts(primary_employee_no);
CREATE INDEX IF NOT EXISTS idx_leave_records_employee ON leave_records(employee_no);
CREATE INDEX IF NOT EXISTS idx_leave_records_status ON leave_records(status);
CREATE INDEX IF NOT EXISTS idx_impact_subscribers_asset ON impact_subscribers(asset_full_name);
CREATE INDEX IF NOT EXISTS idx_coverage_snapshots_week ON coverage_snapshots(week_no);
CREATE INDEX IF NOT EXISTS idx_shift_audit_logs_shift ON shift_audit_logs(shift_id);
CREATE INDEX IF NOT EXISTS idx_employee_loads_week ON employee_loads(week_no);
