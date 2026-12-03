package ashby

import "time"

type AshbyJob struct {
	ID                                     string    `json:"id"`
	Title                                  string    `json:"title"`
	Department                             string    `json:"department"`
	Team                                   string    `json:"team"`
	EmploymentType                         string    `json:"employmentType"`
	Location                               string    `json:"location"`
	ShouldDisplayCompensationOnJobPostings bool      `json:"shouldDisplayCompensationOnJobPostings"`
	SecondaryLocations                     []any     `json:"secondaryLocations"`
	PublishedAt                            time.Time `json:"publishedAt"`
	IsListed                               bool      `json:"isListed"`
	IsRemote                               *bool     `json:"isRemote"`
	WorkplaceType                          string    `json:"workplaceType"`
	Address                                struct {
		PostalAddress struct {
			AddressRegion   string `json:"addressRegion"`
			StreetAddress   string `json:"streetAddress"`
			AddressCountry  string `json:"addressCountry"`
			AddressLocality string `json:"addressLocality"`
		} `json:"postalAddress"`
	} `json:"address"`
	JobURL           string `json:"jobUrl"`
	ApplyURL         string `json:"applyUrl"`
	DescriptionHTML  string `json:"descriptionHtml"`
	DescriptionPlain string `json:"descriptionPlain"`
	Compensation     struct {
		CompensationTierSummary             any   `json:"compensationTierSummary"`
		ScrapeableCompensationSalarySummary any   `json:"scrapeableCompensationSalarySummary"`
		CompensationTiers                   []any `json:"compensationTiers"`
		SummaryComponents                   []any `json:"summaryComponents"`
	} `json:"compensation"`
}

type AshbyJobsList struct {
	Jobs       []AshbyJob `json:"jobs"`
	APIVersion string     `json:"apiVersion"`
}
