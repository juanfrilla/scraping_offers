package remoterocketship

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"scraping_offers/go/constants"
	"scraping_offers/go/models"
	"scraping_offers/go/utils"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/sardanioss/httpcloak/client"
)

type RemoteRocketshipScraper struct {
	Session     *client.Client
	ScraperName string
	Logger      *log.Logger
	impersonate string
}

func NewRemoteRocketshipScraper() *RemoteRocketshipScraper {
	impersonate := utils.RandomImpersonation()
	c := client.NewClient(impersonate)
	scraperName := "RemoteRocketship"
	return &RemoteRocketshipScraper{
		Session:     c,
		ScraperName: scraperName,
		Logger:      log.New(os.Stdout, fmt.Sprintf("[%s] ", scraperName), log.LstdFlags),
		impersonate: impersonate,
	}
}
func (rrs *RemoteRocketshipScraper) Name() string {
	return rrs.ScraperName
}
func (rrs *RemoteRocketshipScraper) getJobsRequest() (*client.Response, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	url := "https://www.remoterocketship.com/remote-jobs/?page=1&sort=DateAdded&jobTitle=scraping%2Ccrawling%2Cscraper%2Ccrawler%2Canti-bot%2Ccaptcha&locations=Europe%2CSpain"
	return rrs.Session.Get(ctx, url, nil)

}

func (rrs *RemoteRocketshipScraper) jobInformationRequest(jobURL string) (*client.Response, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return rrs.Session.Get(ctx, jobURL, nil)

}

func (rrs *RemoteRocketshipScraper) parse(responseJSON *RemoteRockJobList) ([]models.ScrapedJob, error) {
	var records []models.ScrapedJob
	//var singleJob RemoteRockJob
	props := responseJSON.Props
	pageProps := props.PageProps
	jobs := pageProps.InitialJobOpenings

	for jobID, job := range jobs {

		rrs.Logger.Printf("[%s] Parsing job posting %d/%d", rrs.ScraperName, jobID+1, len(jobs))
		companyInfo := job.Company
		companyName := strings.ReplaceAll(companyInfo.Name, " ", "-")
		company := utils.NormalizeString(companyName)
		companyImageURL := companyInfo.ProfilePicURL
		slug := job.Slug

		jobURL := fmt.Sprintf("https://www.remoterocketship.com/company/%s/jobs/%s/", companyName, slug)

		if utils.IsForbidden(company, constants.ForbiddenCompanies) {
			rrs.Logger.Printf("Discarding company %s", company)
			continue
		}

		var description string
		var keyword string

		if utils.IsLocal() {
			resp, err := rrs.jobInformationRequest(jobURL)
			if err != nil {
				return nil, fmt.Errorf("error fetching job info: %v", err)
			}
			defer resp.Body.Close()

			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				return nil, fmt.Errorf("error reading body: %v", err)
			}

			doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(bodyBytes)))
			if err != nil {
				return nil, fmt.Errorf("error parsing job HTML: %v", err)
			}

			singleJob, err := utils.GetJSONFromHTML[RemoteRockJob](doc)

			p := singleJob.Props
			jobInfoProps := p.PageProps
			jobOpening := jobInfoProps.JobOpening

			description = strings.Join([]string{
				jobOpening.RoleDescription,
				jobOpening.RoleRequirements,
				jobOpening.Benefits,
			}, "\n")
			keyword = utils.FindKeywordInDescription(description)
		} else {
			description = ""
			keyword = ""
		}
		title := job.RoleTitle
		location := job.Location
		datePosted := job.CreatedAt

		record := models.ScrapedJob{
			Title:           title,
			Company:         company,
			Location:        location,
			URL:             job.URL,
			DatePosted:      datePosted,
			Modality:        "Remote",
			Platform:        rrs.ScraperName,
			KeywordAppeared: keyword,
			LogoURL:         companyImageURL,
			ExternalID:      utils.Slugify(company + ":" + strconv.Itoa(job.ID)),
		}

		records = append(records, record)
	}

	return records, nil
}

func (rrs *RemoteRocketshipScraper) Scrape() ([]models.ScrapedJob, error) {
	resp, err := rrs.getJobsRequest()
	if err != nil {
		return nil, fmt.Errorf("error getJobsRequest: %w", err)
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error parsing HTML: %w", err)
	}

	rJSON, err := utils.GetJSONFromHTML[RemoteRockJobList](doc)
	if err != nil {
		return nil, fmt.Errorf("error GetJSONFromHTML: %w", err)
	}

	return rrs.parse(rJSON)
}

func normalizeString(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
