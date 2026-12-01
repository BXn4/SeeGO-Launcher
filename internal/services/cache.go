package services

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"seegolauncher/internal/endpoints"
	"seegolauncher/internal/locales"
	"seegolauncher/internal/net"
	"seegolauncher/internal/paths"
	"seegolauncher/internal/utils"
	"sync"
	"time"

	"github.com/charmbracelet/log"
)

// lowercase func for backend (internal only), and uppercase func is exported to frontend

type CacheService struct{}

type NewsItem struct {
	Title     string
	Date      string
	Content   string
	Image     string
	ImageName string
}

const (
	TermsFileName = "terms.chc"
	NewsFileName  = "news.chc"
)

func writeCache(dir, filename, v string) error {
	cacheDir, err := paths.GetCachePath()
	if err != nil {
		log.Errorf("Error getting cache path: %v", err)
		return err
	}

	file := filepath.Join(cacheDir, dir, filename)
	if err := os.WriteFile(file, []byte(v), 0644); err != nil {
		log.Errorf("Failed to write %s: %v", file, err)
		return err
	}

	log.Debug("Cache was written!")
	return nil
}

func (s *CacheService) GetAllNews() ([]*NewsItem, error) {
	return getAllNews()
}

func (s *CacheService) GetNewsImage(name string) []byte {
	image, err := getNewsImage(name)
	if err != nil {
		return nil
	}

	return image
}

func getNewsImage(name string) ([]byte, error) {
	dir, err := paths.GetCachePath()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(dir, "news", name)

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	log.Debugf("Loaded image %s", path)

	return data, nil
}

func getAllNews() ([]*NewsItem, error) {
	newsPath, err := paths.GetCachedFilePath("news", NewsFileName)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(newsPath)
	if err != nil {
		return nil, fmt.Errorf("Failed to read %s: %w", NewsFileName, err)
	}

	var items []json.RawMessage
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("Failed to parse %s: %w", NewsFileName, err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("No news found")
	}

	allNews := make([]*NewsItem, 0, len(items))

	for _, item := range items {
		var entry []string
		if err := json.Unmarshal(item, &entry); err != nil {
			return nil, fmt.Errorf("Failed to parse news entry: %w", err)
		}
		if len(entry) < 5 {
			return nil, fmt.Errorf("Corrupted news")
		}
		news := &NewsItem{
			Title:     entry[0],
			Date:      entry[1],
			Content:   entry[2],
			ImageName: entry[3],
		}
		if news.ImageName != "" {
			_, err := paths.GetCachedFilePath("news", news.ImageName)
			if err != nil {
				return nil, err
			}
		}
		allNews = append(allNews, news)
	}
	return allNews, nil
}

func (s *CacheService) GetCachedTerms() (string, error) {
	dir, err := paths.GetCachePath()
	termsFile := filepath.Join(dir, TermsFileName)
	termsData, err := os.ReadFile(termsFile)

	if err != nil {
		log.Error(err)
		return err.Error(), err
	}

	log.Debug("Returned cached terms")

	return string(termsData), nil
}

func LoadCache() error {
	if err := paths.CheckDirs(); err != nil {
		return err
	}

	locale := localization.Get(locales.SplashLoading, ConfigService().GetLanguage())
	bar := utils.CreateProgressBar(1, locale)
	bar.Set(0)
	utils.CurrentLoadingProgress = bar.GetRender()

	if !isSeeFilesUpToDate() {
		bar.Finish()
		err := refreshSeeFiles()
		if err != nil {
			log.Errorf("Failed to refresh seeFiles, reason: %v", err.Error())
			return err
		}
	}

	if !isTermsUpToDate() {
		bar.Finish()
		err := refreshTerms()
		if err != nil {
			log.Errorf("Failed to refresh terms, reason: %v", err.Error())
			return err
		}
	}

	if !isNewsUpToDate() {
		bar.Finish()
		err := refreshNews()
		if err != nil {
			log.Errorf("Failed to refresh news, reason: %v", err.Error())
			return err
		}
	}

	bar.Finish()

	return nil
}

func isSeeFilesUpToDate() bool {
	seeFilesListRemote, err := net.Request(endpoints.FilesList)
	if err != nil {
		return false
	}

	if !(net.IsJSONResponseOK(string(seeFilesListRemote))) {
		log.Errorf("SeeFiles response is not OK!")
		return false
	}

	seeFilesList, err := utils.ParseSeeFiles(string(seeFilesListRemote))
	if err != nil {
		return false
	}

	for _, file := range seeFilesList {
		localFile, err := paths.GetCachedSeeFilePath(file.Name)
		if err != nil {
			return false
		}

		matches := utils.CompareFileHash(localFile, file.Hash)
		if !matches {
			return false
		}
	}

	return true
}

func refreshSeeFiles() error {
	log.Debug("Refreshing seeFiles...")
	seeFilesListRemote, err := net.Request(endpoints.FilesList)
	if err != nil {
		return err
	}

	if !(net.IsJSONResponseOK(string(seeFilesListRemote))) {
		log.Errorf("SeeFiles response is not OK!")
		return err
	}

	seeFilesList, err := utils.ParseSeeFiles(string(seeFilesListRemote))
	if err != nil {
		return err
	}

	locale := localization.Get(locales.SplashDownloading, ConfigService().GetLanguage())
	bar := utils.CreateProgressBar(len(seeFilesList), locale)
	bar.Set(0)
	utils.CurrentLoadingProgress = bar.GetRender()

	for _, file := range seeFilesList {
		localPath, err := paths.GetCachedSeeFilePath(file.Name)

		_, statErr := os.Stat(localPath)
		fileMissing := statErr != nil || !utils.CompareFileHash(localPath, file.Hash)

		if err != nil {
			return fmt.Errorf("Failed to read %s: %w", file.Name, err)
		}

		if fileMissing {
			bar.Describe(fmt.Sprintf(locale, file.Name, file.Source))
			utils.CurrentLoadingProgress = bar.GetRender()

			time.Sleep(150 * time.Millisecond)

			data, err := net.RequestSeeFile(file.Source)
			if err != nil {
				bar.Finish()
				return fmt.Errorf("Failed to download %s: %v", file.Name, err.Error())
			}

			err = os.MkdirAll(filepath.Dir(localPath), 0o755)
			if err != nil {
				bar.Finish()
				return fmt.Errorf("Failed to create directory for %s: %v", file.Name, err.Error())
			}

			zip := localPath + ".zip"
			err = os.WriteFile(zip, data, 0o644)
			if err != nil {
				bar.Finish()
				return fmt.Errorf("Failed to write %s: %v", file.Name, err.Error())
			}

			err = utils.Unzip(zip, filepath.Dir(localPath))
			os.Remove(zip)
			if err != nil {
				bar.Finish()
				return fmt.Errorf("Failed to unzip %s: %v", file.Name, err.Error())
			}

			if !utils.CompareFileHash(localPath, file.Hash) {
				os.Remove(localPath)
				bar.Finish()
				return fmt.Errorf("Hash mismatch for %s", file.Name)
			}

			bar.Add(1)
		}
	}

	bar.Finish()

	return nil
}

func isTermsUpToDate() bool {
	termsRemote, err := net.Request(endpoints.Terms)
	if err != nil {
		return false
	}

	termsLocalPath, err := paths.GetCachedFilePath("", TermsFileName)
	if err != nil {
		return false
	}

	termsLocal, err := os.ReadFile(termsLocalPath)
	if err != nil {
		return false
	}

	if !utils.CompareStringHashes(string(termsRemote), string(termsLocal)) {
		return false
	}

	return true
}

func refreshTerms() error {
	log.Debug("Refreshing terms...")
	termsPath, err := paths.GetCachedFilePath("", TermsFileName)
	if err != nil {
		return err
	}

	_, err = os.ReadFile(termsPath)
	termsMissing := os.IsNotExist(err)
	if err != nil && !termsMissing {
		return fmt.Errorf("Failed to read %s: %w", TermsFileName, err)
	}

	locale := localization.Get(locales.SplashDownloadingTerms, ConfigService().GetLanguage())
	bar := utils.CreateProgressBar(1, locale)
	bar.Set(0)
	utils.CurrentLoadingProgress = bar.GetRender()
	terms, err := net.Request(endpoints.Terms)
	if err != nil {
		bar.Finish()
		return fmt.Errorf("Failed to fetch terms content: %w", err)
	}

	if err := writeCache("", TermsFileName, string(terms)); err != nil {
		bar.Finish()
		return fmt.Errorf("Failed to write terms: %w", err)
	}

	bar.Set(1)
	bar.Finish()

	return nil
}

func isNewsUpToDate() bool {
	latestNewsRemote, err := net.RequestNewsFeed("feed", 1, 0)
	if err != nil {
		return false
	}

	var remoteNews []json.RawMessage
	if err := json.Unmarshal([]byte(latestNewsRemote), &remoteNews); err != nil {
		log.Errorf("Failed to parse remote news: %w", err.Error())
		return false
	}

	if len(remoteNews) == 0 {
		log.Errorf("No remote news found")
		return false
	}

	var news []string
	if err := json.Unmarshal(remoteNews[0], &news); err != nil {
		log.Errorf("Failed to parse remote news: %v", err.Error())
		return false
	}

	if len(news) < 2 {
		log.Errorf("Corrupted remote news")
		return false
	}
	remoteDate := news[1]

	latestNew, err := getLatestNew()
	if err != nil {
		return false
	}

	if remoteDate != latestNew.Date {
		log.Info("The news date is different!")
		return false
	}

	return true
}

func getLatestNew() (*NewsItem, error) {
	newsPath, err := paths.GetCachedFilePath("news", NewsFileName)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(newsPath)
	if err != nil {
		return nil, fmt.Errorf("Failed to read %s: %w", NewsFileName, err)
	}

	var items []json.RawMessage
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("Failed to parse %s: %w", NewsFileName, err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("No news found")
	}

	var entry []string
	if err := json.Unmarshal(items[0], &entry); err != nil {
		return nil, fmt.Errorf("Failed to parse latest news entry: %w", err)
	}
	if len(entry) < 5 {
		return nil, fmt.Errorf("Corrupted news")
	}

	news := &NewsItem{
		Title:     entry[0],
		Date:      entry[1],
		Content:   entry[2],
		ImageName: entry[3],
	}

	if news.ImageName != "" {
		_, err := paths.GetCachedFilePath("news", news.ImageName)
		if err != nil {
			return nil, err
		}
	}

	return news, nil
}

func refreshNews() error {
	// 1/0 latest <- 0 always latest
	// each news have ["next"]
	// fetch until theres no ["next"] in it.
	// 1/i until no ["next"]

	log.Debug("Refreshing news...")
	page := 0
	count := 1

	var allNews []json.RawMessage
	var imageNames []string

	locale := localization.Get(locales.SplashDownloadingNews, ConfigService().GetLanguage())
	bar := utils.CreateProgressBar(-1, locale)

	for {
		body, err := net.RequestNewsFeed("feed", count, page)
		if err != nil {
			bar.Finish()
			return fmt.Errorf("Failed to fetch news content: %w", err)
		}
		var items []json.RawMessage
		if err := json.Unmarshal([]byte(body), &items); err != nil {
			bar.Finish()
			return fmt.Errorf("Failed to parse news content: %w", err)
		}
		continueFetch := false
		for _, raw := range items {
			var marker []string
			if err := json.Unmarshal(raw, &marker); err == nil && len(marker) == 1 && marker[0] == "next" {
				continueFetch = true
				continue
			}

			var entry []string
			if err := json.Unmarshal(raw, &entry); err == nil && len(entry) >= 4 && entry[3] != "" {
				imageNames = append(imageNames, entry[3])
			}
			allNews = append(allNews, raw)
		}
		page++
		bar.Set(page)
		utils.CurrentLoadingProgress = bar.GetRender()
		if !continueFetch {
			log.Debug("All news was downloaded!")
			break
		}
		log.Debugf("Page: %d Count: %d", page, count)
		time.Sleep(250 * time.Millisecond)
	}

	bar.Finish()

	if len(imageNames) > 0 {
		if err := downloadNewsImages(imageNames); err != nil {
			return fmt.Errorf("Failed to download news images: %w", err)
		}
	}

	joined, err := json.Marshal(allNews)
	if err != nil {
		return fmt.Errorf("Failed to marshal news content: %w", err)
	}
	if err := writeCache("news", NewsFileName, string(joined)); err != nil {
		return fmt.Errorf("Failed to write news: %w", err)
	}

	return nil
}

func RefreshNews() (bool, error) {
	localLatestNew, err := getLatestNew()
	if err != nil {
		return false, err
	}

	body, err := net.RequestNewsFeed("simplefeed", 1, 0)
	if err != nil {
		return false, fmt.Errorf("Failed to fetch news content: %w", err)
	}

	var items []json.RawMessage
	if err := json.Unmarshal([]byte(body), &items); err != nil {
		return false, fmt.Errorf("Failed to parse remote news: %w", err)
	}

	var remoteLatestNew *NewsItem
	for _, raw := range items {
		var entry []string
		if err := json.Unmarshal(raw, &entry); err != nil {
			continue
		}
		if len(entry) == 1 {
			continue
		}
		if len(entry) < 2 {
			return false, fmt.Errorf("Corrupted remote news entry")
		}
		remoteLatestNew = &NewsItem{
			Title: entry[0],
			Date:  entry[1],
		}
		break
	}

	if remoteLatestNew == nil {
		return false, fmt.Errorf("No valid remote news entry found")
	}

	if localLatestNew.Date != remoteLatestNew.Date {
		log.Info("News was updated! Refreshing cache...")
		if err := refreshNews(); err != nil {
			return false, fmt.Errorf("Failed to refresh news: %w", err)
		}
	} else {
		log.Debug("Latest new")
		return false, nil
	}

	return true, nil
}

func downloadNewsImages(names []string) error {
	log.Debugf("Downloading news images")
	if len(names) == 0 {
		return nil
	}

	var wg sync.WaitGroup
	errChan := make(chan error, len(names))

	sem := make(chan struct{}, 4)
	locale := localization.Get(locales.SplashDownloadingImages, ConfigService().GetLanguage())

	bar := utils.CreateProgressBar(len(names), locale)
	for _, name := range names {
		wg.Add(1)
		go func(imgName string) {
			defer wg.Done()
			defer func() {
				bar.Add(1)
				utils.CurrentLoadingProgress = bar.GetRender()
			}()

			sem <- struct{}{}
			defer func() { <-sem }()

			imagesPath, err := paths.GetCachedFilePath("news", imgName)
			if err != nil {
				bar.Finish()
				errChan <- err
				return
			}

			if _, err := os.Stat(imagesPath); err == nil {
				bar.Finish()
				return
			}

			image, err := net.Request(endpoints.NewsImage + imgName)
			if err != nil {
				bar.Finish()
				errChan <- fmt.Errorf("Failed to download %s: %w", imgName, err)
				return
			}

			if err := os.WriteFile(imagesPath, []byte(image), 0644); err != nil {
				bar.Finish()
				errChan <- fmt.Errorf("Failed to save %s: %w", imgName, err)
				return
			}
		}(name)

		log.Debugf("Image was downloaed: %s", name)

		time.Sleep(250 * time.Millisecond)
	}

	wg.Wait()
	close(errChan)

	if len(errChan) > 0 {
		bar.Finish()
		return <-errChan
	}

	bar.Finish()

	return nil
}
