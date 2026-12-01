package remoterocketship

import (
	"fmt"
	"os"
	"scraping_offers/go/db"
	"scraping_offers/go/utils"
	"testing"
)

func TestScrape(t *testing.T) {
	if err := utils.InitConfig(); err != nil {
		t.Fatalf("Error init config: %v", err)
		os.Exit(1)
	}

	database, err := db.InitDB()
	if err != nil {
		t.Fatalf("Error initializing database: %v", err)
		os.Exit(1)
	}
	defer database.Close()
	scraper := NewRemoteRocketshipScraper()

	if scraper == nil {
		t.Fatal("Error creating scraper")
	}

	jobs, err := scraper.Scrape()
	if err != nil {
		t.Fatal(err)
	}

	fmt.Printf("Scraped %d jobs\n", len(jobs))

	if err := db.SaveJobs(database, jobs); err != nil {
		fmt.Println("Error saving jobs to database:", err)
		os.Exit(1)
	}

	var count int
	count, err = db.GetJobsCount(database)
	if err != nil {
		fmt.Println("Error checking jobs count:", err)
		os.Exit(1)
	}
	fmt.Printf("📊 Jobs actually in database: %d\n", count)
}
