package constants

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

var ForbiddenKeywords = []string{
	"account",
	"AEO/GEO",
	"AEO",
	"ai",
	"architect",
	"artificial intelligence",
	"automotive",
	"bi",
	"brand",
	"business analyst",
	"business development",
	"business intelligence",
	"chemical",
	"commercial",
	"compliance",
	"content",
	"corporate",
	"customer support",
	"deal",
	"devops",
	"designer",
	"director",
	"economist",
	"editor",
	"electrical",
	"electronics",
	"embedded",
	"entry level",
	"executive",
	"field",
	"finance",
	"financial",
	"founder",
	"front end",
	"front-end",
	"frontend",
	// "full stack",
	// "full-stack",
	// "fullstack",
	"graphics",
	"growth",
	"gtm",
	"hardware",
	"head",
	"human resources",
	"hydraulics",
	"intern",
	"laborer",
	"latam",
	"lead",
	"machine learning",
	"ml",
	"manager",
	"market",
	"marketing",
	"mecatronics",
	"mechanical",
	"nuclear",
	"operation",
	"operator",
	"plasma",
	"principal",
	"product",
	"propulsion",
	"qa",
	"quality",
	"quality assurance",
	"recruiter",
	"rf",
	"robotics",
	"rocket",
	"sale",
	"sales",
	"sap",
	"science",
	"scientist",
	"sdet",
	"search",
	"seo",
	"simulation",
	"solutions",
	"strateg",
	"supply",
	"system",
	"talent",
	"tax",
	"technician",
	"technisian",
	"test",
	"thermal",
	"veterinarian",
	//"analytics",
	//"analyst",
}

var SearchKeywords = []string{
	"scraping",
	"crawling",
	"data%20aquisition",
	"scraper",
	"crawler",
	"anti-bot",
	"antibot",
	"anti%20bot",
	"data%20extraction",
	"reverse%20engineering",
	"security20%researcher",
}

var ForbiddenCompanies = []string{
	"infatica.io",
	"mindrift",
	"duckduckgo",
	"searchapi",
	"apify",
}

var ForbiddenCountries = []string{
	"india", "philippines", "brazil", "argentina", "mexico", "panama", "korea",
}

var JsonTypes = []string{"application/json", "application/ld+json"}

var ImpersonateList = []string{

	"chrome-latest",
	"chrome-latest-windows",
	"chrome-latest-linux",
	"chrome-latest-macos",
	"chrome-latest-android",
	"chrome-latest-ios",

	"firefox-latest",
}

var (
	BaseDir string
	LogDir  string
	EnvFile string
)

func InitPaths() error {
	workingDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting working directory: %w", err)
	}

	currentDir, err := filepath.Abs(workingDir)
	if err != nil {
		return fmt.Errorf("getting absolute path: %w", err)
	}

	for {
		if _, err := os.Stat(filepath.Join(currentDir, "go.mod")); err == nil {
			BaseDir = currentDir
			break
		}

		parent := filepath.Dir(currentDir)

		if parent == currentDir {
			return fmt.Errorf("could not find go.mod starting from %s", workingDir)
		}

		currentDir = parent
	}

	LogDir = filepath.Join(BaseDir, "logs")
	EnvFile = filepath.Join(BaseDir, ".env")

	return nil
}

var KeywordPattern = regexp.MustCompile(
	`(?i)\b(scraping|crawling|selenium|playwright|puppeteer|fingerprint(?:ing)|captchas?|scrapers?|crawlers?|anti[-\s]bot|browser\s+automation|web\s+automation|web\s+scraping|web\s+crawling)\b`,
)
