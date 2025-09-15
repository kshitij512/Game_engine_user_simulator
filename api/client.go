package api

import (
	"GameSimulator/user"
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

type APIClient struct {
	baseURL    string
	timeout    time.Duration
	httpClient *http.Client
	workerPool chan struct{}
	simulate   bool
}

func NewAPIClient(baseURL string, timeout time.Duration, maxConcurrent int, simulate bool) *APIClient {
	return &APIClient{
		baseURL: baseURL,
		timeout: timeout,
		httpClient: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				MaxIdleConns:        maxConcurrent,
				MaxIdleConnsPerHost: maxConcurrent,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		workerPool: make(chan struct{}, maxConcurrent),
		simulate:   simulate,
	}
}

func (a *APIClient) SubmitAction(action *user.UserAction) error {
	if a.simulate {
		time.Sleep(time.Duration(rand.Intn(50)) * time.Millisecond)
		return nil
	}

	a.workerPool <- struct{}{}
	defer func() { <-a.workerPool }()

	jsonData, err := json.Marshal(action)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", a.baseURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status code: %d", resp.StatusCode)
	}

	return nil
}
