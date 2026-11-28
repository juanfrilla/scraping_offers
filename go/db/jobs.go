package db

import (
	"database/sql"
	"fmt"
	"scraping_offers/go/models"
	"strings"
	"time"
)

func SaveJobs(database *sql.DB, jobs []models.ScrapedJob) error {
	if len(jobs) == 0 {
		return nil
	}

	query := `
		INSERT INTO public.jobs (
			title, company, location, url, date_posted,
			modality, platform, keyword_appeared, logo_url, external_id,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
		ON CONFLICT (platform, external_id) DO UPDATE SET
			title            = EXCLUDED.title,
			company          = EXCLUDED.company,
			location         = EXCLUDED.location,
			url              = EXCLUDED.url,
			date_posted      = EXCLUDED.date_posted,
			modality         = EXCLUDED.modality,
			keyword_appeared = EXCLUDED.keyword_appeared,
			logo_url         = EXCLUDED.logo_url,
			updated_at       = NOW();
	`

	tx, err := database.Begin()
	if err != nil {
		return fmt.Errorf("starting transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(query)
	if err != nil {
		return fmt.Errorf("preparing statement: %w", err)
	}
	defer stmt.Close()

	for i, job := range jobs {
		if strings.TrimSpace(job.URL) == "" {
			return fmt.Errorf("job at index %d has an empty URL", i)
		}

		if strings.TrimSpace(job.Platform) == "" {
			return fmt.Errorf("job at index %d has an empty platform", i)
		}

		if strings.TrimSpace(job.ExternalID) == "" {
			return fmt.Errorf("job at index %d has an empty external ID", i)
		}

		var datePosted any

		if !job.DatePosted.IsZero() {
			datePosted = job.DatePosted.UTC()
		}

		_, err := stmt.Exec(
			job.Title,
			job.Company,
			job.Location,
			job.URL,
			datePosted,
			job.Modality,
			job.Platform,
			job.KeywordAppeared,
			job.LogoURL,
			job.ExternalID,
		)

		if err != nil {
			return fmt.Errorf("saving job %s: %w", job.URL, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil
}

func DeleteJobsNotUpdatedToday(
	database *sql.DB,
	now time.Time,
	loc *time.Location,
) (int64, error) {
	if loc == nil {
		return 0, fmt.Errorf("location cannot be nil")
	}

	now = now.In(loc)

	startOfDay := time.Date(
		now.Year(), now.Month(), now.Day(),
		0, 0, 0, 0, loc,
	)

	startOfNextDay := startOfDay.AddDate(0, 0, 1)

	const query = `
		DELETE FROM public.jobs
		WHERE updated_at < $1
		   OR updated_at >= $2;
	`

	res, err := database.Exec(
		query,
		startOfDay.UTC(),
		startOfNextDay.UTC(),
	)
	if err != nil {
		return 0, fmt.Errorf("deleting outdated jobs: %w", err)
	}

	return res.RowsAffected()
}

func GetJobsCount(database *sql.DB) (int, error) {
	var count int

	err := database.QueryRow(`
		SELECT COUNT(*)
		FROM public.jobs;
	`).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("getting jobs count: %w", err)
	}

	return count, nil
}
