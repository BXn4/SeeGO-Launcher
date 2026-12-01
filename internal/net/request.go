package net

import (
	"fmt"
	"io"
	"net/http"
	"seegolauncher/internal/endpoints"

	"github.com/charmbracelet/log"
)

func Request(url string) ([]byte, error) {
	response, err := http.Get(url)
	if err != nil {
		log.Error(err.Error())
		return nil, err
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP status is: %s", response.Status)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	if len(body) == 0 {
		return nil, fmt.Errorf("The body is empty!")
	}

	return body, nil
}

func RequestTermsVersion() (string, error) {
	response, err := Request(endpoints.TermsDate)
	if err != nil {
		return err.Error(), err
	}
	return string(response), err
}

func RequestCategories(account string) (string, error) {
	url := fmt.Sprintf("%s/%s/categories/", endpoints.Store, account)
	response, err := Request(url)
	if err != nil {
		return err.Error(), err
	}
	return string(response), err
}

func RequestItems(account string, categoryID int) (string, error) {
	url := fmt.Sprintf("%s/%s/categories/%d?includePackages=1", endpoints.Store, account, categoryID)
	response, err := Request(url)
	if err != nil {
		return err.Error(), err
	}
	return string(response), err
}

func RequestSeeFileList() (string, error) {
	url := endpoints.FilesList
	response, err := Request(url)
	if err != nil {
		return err.Error(), err
	}
	return string(response), err
}

func RequestSeeFile(name string) ([]byte, error) {
	url := fmt.Sprintf("%s/%s.zip", endpoints.Files, name)
	return Request(url)
}

func RequestNewsFeed(feed string, count, page int) (string, error) {
	// "simplefeed" to the titles comment, and "feed" to the content
	// im not going to use the simplefeed
	url := fmt.Sprintf("%s/%s/launcher_rpg/%d/%d", endpoints.News, feed, count, page)
	// log.Debugf("REQUEST NEWS FEED URL: %s", url)

	response, err := Request(url)
	if err != nil {
		return err.Error(), err
	}

	return string(response), err
}

func RequestNewsImage(name string) (string, error) {
	url := fmt.Sprintf("%s/%s", endpoints.NewsImage, name)

	response, err := Request(url)
	if err != nil {
		return err.Error(), err
	}

	return string(response), err
}
