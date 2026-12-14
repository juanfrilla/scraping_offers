package main

import (
	"fmt"
	"os"
	"scraping_offers/go/db"
	"scraping_offers/go/models"
	"scraping_offers/go/scrapers/ashby"
	"scraping_offers/go/scrapers/empleate"
	"scraping_offers/go/scrapers/infojobs"
	"scraping_offers/go/scrapers/linkedin"
	"scraping_offers/go/scrapers/remoterocketship"
	"scraping_offers/go/scrapers/simplyhired"
	"scraping_offers/go/utils"
	"time"

	"sync"
)

type Scraper interface {
	Name() string
	Scrape() ([]models.ScrapedJob, error)
}

func main() {
	if err := utils.InitConfig(); err != nil {
		fmt.Println("Error init config: %v", err)
		os.Exit(1)
	}

	// 👇 carga la zona horaria una sola vez
	canaryLoc, err := time.LoadLocation("Atlantic/Canary")
	if err != nil {
		fmt.Println("Error loading timezone Atlantic/Canary:", err)
		os.Exit(1)
	}

	database, err := db.InitDB()
	if err != nil {
		fmt.Println("Error initializing database:", err)
		os.Exit(1)
	}
	defer database.Close()

	os.MkdirAll("data", 0755)
	os.MkdirAll("debug", 0755)
	scrapers := []Scraper{
		linkedin.NewLinkedinScraper(),
		infojobs.NewInfojobsScraper(),
		ashby.NewAshbyScraper(),
		remoterocketship.NewRemoteRocketshipScraper(),
		//remoteok.NewRemoteOKScraper(),
		empleate.NewEmpleateScraper(),
	}

	if utils.IsLocal() {
		scrapers = append(scrapers, simplyhired.NewSimplyHiredScraper())
	}

	resultsChan := make(chan []models.ScrapedJob, len(scrapers))
	errorsChan := make(chan error, len(scrapers))
	var wg sync.WaitGroup
	for _, scraper := range scrapers {
		wg.Add(1)
		go func(s Scraper) {
			defer wg.Done()
			fmt.Println("Starting Scraping", s.Name())

			data, err := s.Scrape()

			if err != nil {
				fmt.Println("❌ Scraping failed", s.Name(), err)
				errorsChan <- fmt.Errorf("%s: %w", s.Name(), err)
			}

			fmt.Println("Finished Scraping", s.Name())

			resultsChan <- data
		}(scraper)
	}

	go func() {
		wg.Wait()
		close(resultsChan)
		close(errorsChan)
	}()
	var allJobs []models.ScrapedJob

	for res := range resultsChan {
		if err := db.SaveJobs(database, res); err != nil {
			fmt.Println("Error saving jobs to database:", err)
			os.Exit(1)
		}
		allJobs = append(allJobs, res...)
	}

	for err := range errorsChan {
		fmt.Println("❌ Error in scraper:", err)
	}

	if err := os.MkdirAll("data", 0755); err != nil {
		fmt.Println("Error creating data directory:", err)
		return
	}

	if allJobs == nil {
		allJobs = []models.ScrapedJob{}
	}

	var count int
	var deleted int64
	count, err = db.GetJobsCount(database)
	if err != nil {
		fmt.Println("Error checking jobs count:", err)
		os.Exit(1)
	}

	fmt.Println("Jobs count:", count)

	if deleted, err = db.DeleteJobsNotUpdatedToday(database, time.Now(), canaryLoc); err != nil {
		fmt.Println("Error deleting jobs:", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Saved %d jobs to SQLite\n", len(allJobs))
	fmt.Printf("X Jobs deleted: %d\n", deleted)
	fmt.Printf("📊 Jobs actually in database: %d\n", count)
}
