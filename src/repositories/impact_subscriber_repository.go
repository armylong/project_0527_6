package repositories

import (
	"database/sql"
	"table-asset-coverage/src/models"
)

type ImpactSubscriberRepository struct {
	db *sql.DB
}

func NewImpactSubscriberRepository(db *sql.DB) *ImpactSubscriberRepository {
	return &ImpactSubscriberRepository{db: db}
}

func (r *ImpactSubscriberRepository) Create(subscriber *models.ImpactSubscriber) error {
	query := `INSERT INTO impact_subscribers (asset_full_name, subscriber_team, report_slug, business_contact, notify_preference)
	          VALUES (?, ?, ?, ?, ?)`
	result, err := r.db.Exec(query, subscriber.AssetFullName, subscriber.SubscriberTeam, subscriber.ReportSlug, subscriber.BusinessContact, subscriber.NotifyPreference)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	subscriber.ID = id
	return nil
}

func (r *ImpactSubscriberRepository) GetByID(id int64) (*models.ImpactSubscriber, error) {
	query := `SELECT id, asset_full_name, subscriber_team, report_slug, business_contact, notify_preference, created_at, updated_at
	          FROM impact_subscribers WHERE id = ?`
	subscriber := &models.ImpactSubscriber{}
	err := r.db.QueryRow(query, id).Scan(&subscriber.ID, &subscriber.AssetFullName, &subscriber.SubscriberTeam, &subscriber.ReportSlug, &subscriber.BusinessContact, &subscriber.NotifyPreference, &subscriber.CreatedAt, &subscriber.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return subscriber, nil
}

func (r *ImpactSubscriberRepository) GetByAsset(assetFullName string) ([]models.ImpactSubscriber, error) {
	query := `SELECT id, asset_full_name, subscriber_team, report_slug, business_contact, notify_preference, created_at, updated_at
	          FROM impact_subscribers WHERE asset_full_name = ?`
	rows, err := r.db.Query(query, assetFullName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subscribers []models.ImpactSubscriber
	for rows.Next() {
		var subscriber models.ImpactSubscriber
		err := rows.Scan(&subscriber.ID, &subscriber.AssetFullName, &subscriber.SubscriberTeam, &subscriber.ReportSlug, &subscriber.BusinessContact, &subscriber.NotifyPreference, &subscriber.CreatedAt, &subscriber.UpdatedAt)
		if err != nil {
			return nil, err
		}
		subscribers = append(subscribers, subscriber)
	}
	return subscribers, nil
}

func (r *ImpactSubscriberRepository) Update(subscriber *models.ImpactSubscriber) error {
	query := `UPDATE impact_subscribers SET subscriber_team = ?, report_slug = ?, business_contact = ?, notify_preference = ?, updated_at = CURRENT_TIMESTAMP
	          WHERE id = ?`
	_, err := r.db.Exec(query, subscriber.SubscriberTeam, subscriber.ReportSlug, subscriber.BusinessContact, subscriber.NotifyPreference, subscriber.ID)
	return err
}

func (r *ImpactSubscriberRepository) Delete(id int64) error {
	query := "DELETE FROM impact_subscribers WHERE id = ?"
	_, err := r.db.Exec(query, id)
	return err
}

func (r *ImpactSubscriberRepository) List(filter map[string]interface{}, page, perPage int) ([]models.ImpactSubscriber, int64, error) {
	baseQuery := "FROM impact_subscribers WHERE 1=1"
	var args []interface{}

	if assetFullName, ok := filter["assetFullName"].(string); ok && assetFullName != "" {
		baseQuery += " AND asset_full_name = ?"
		args = append(args, assetFullName)
	}
	if subscriberTeam, ok := filter["subscriberTeam"].(string); ok && subscriberTeam != "" {
		baseQuery += " AND subscriber_team = ?"
		args = append(args, subscriberTeam)
	}

	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int64
	err := r.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	selectQuery := "SELECT id, asset_full_name, subscriber_team, report_slug, business_contact, notify_preference, created_at, updated_at " + baseQuery + " ORDER BY asset_full_name, subscriber_team LIMIT ? OFFSET ?"
	offset := (page - 1) * perPage
	args = append(args, perPage, offset)

	rows, err := r.db.Query(selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var subscribers []models.ImpactSubscriber
	for rows.Next() {
		var subscriber models.ImpactSubscriber
		err := rows.Scan(&subscriber.ID, &subscriber.AssetFullName, &subscriber.SubscriberTeam, &subscriber.ReportSlug, &subscriber.BusinessContact, &subscriber.NotifyPreference, &subscriber.CreatedAt, &subscriber.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		subscribers = append(subscribers, subscriber)
	}
	return subscribers, total, nil
}

func (r *ImpactSubscriberRepository) GetSubscribersByAssets(assetNames []string) ([]models.ImpactSubscriber, error) {
	if len(assetNames) == 0 {
		return nil, nil
	}
	query := `SELECT id, asset_full_name, subscriber_team, report_slug, business_contact, notify_preference, created_at, updated_at
	          FROM impact_subscribers WHERE asset_full_name IN (` + placeholders(len(assetNames)) + `)`
	args := make([]interface{}, len(assetNames))
	for i, name := range assetNames {
		args[i] = name
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subscribers []models.ImpactSubscriber
	for rows.Next() {
		var subscriber models.ImpactSubscriber
		err := rows.Scan(&subscriber.ID, &subscriber.AssetFullName, &subscriber.SubscriberTeam, &subscriber.ReportSlug, &subscriber.BusinessContact, &subscriber.NotifyPreference, &subscriber.CreatedAt, &subscriber.UpdatedAt)
		if err != nil {
			return nil, err
		}
		subscribers = append(subscribers, subscriber)
	}
	return subscribers, nil
}
