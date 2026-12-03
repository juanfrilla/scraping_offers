package github

import (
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
	scraper := NewGithubScraper()

	if scraper == nil {
		t.Fatal("Error creating scraper")
	}
	url := "https://github.com/george-kozlitin/ats-jobs-directory/blob/main/directory-ashby.json"
	_, err = scraper.ScrapeGithub(url)
	if err != nil {
		t.Fatal(err)
	}

	//fmt.Printf("📊 Jobs actually in database: %d\n", count)
}
