package main

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const Kaggle_BaseURL = "https://www.kaggle.com/api/v1/datasets/download/"

type KaggleClient struct {
	token string
}

func (c *KaggleClient) Download(dataset, downloadPath string) error {
	url := Kaggle_BaseURL + dataset
	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("failed to download: status code %d, status: %v", res.StatusCode, res.Status)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	zipReader, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return err

	}

	if err := os.MkdirAll(downloadPath, 0775); err != nil {
		return err
	}

	for _, f := range zipReader.File {
		if !strings.HasSuffix(f.Name, ".csv") {
			continue
		}
		dest := filepath.Join(downloadPath, filepath.Base(f.Name))
		readCloser, err := f.Open()
		if err != nil {
			return err
		}
		defer readCloser.Close()
		out, err := os.Create(dest)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, readCloser)
		if err != nil {
			return err
		}
		fmt.Printf("extracted: %s\n", f.Name)
	}

	return nil
}

type CompletionTime struct {
	MainStorySec     int
	CompletionistSec int
}

const minPolled = 40

func LoadCompletionTimeCSV(path string) (map[string]CompletionTime, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	r.LazyQuotes = true

	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("error reading header: %w", err)
	}
	index := make(map[string]int, len(header))
	for i, h := range header {
		index[strings.TrimPrefix(strings.TrimSpace(h), "\ufeff")] = i
	}

	cols := []string{"name", "main_story", "completionist", "main_story_polled", "completionist_polled"}
	for _, c := range cols {
		if _, ok := index[c]; !ok {
			return nil, fmt.Errorf("column %q not found; header is %v", c, header)
		}
	}

	result := make(map[string]CompletionTime)
	polls := make(map[string]float64)

	for line := 2; ; line++ {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error on csv line %d: %v", line, err)
		}

		name := field(rec, index["name"])
		if name == "" {
			continue
		}
		mainPoll := num(field(rec, index["main_story_polled"]))
		compPoll := num(field(rec, index["completionist_polled"]))
		if mainPoll <= minPolled || compPoll <= minPolled {
			continue
		}

		// keep the entry with more polls if there are any collisions
		total := mainPoll + compPoll
		if _, exists := result[name]; exists && polls[name] >= total {
			fmt.Printf("collision found for %s\n", name)
			continue
		}

		result[name] = CompletionTime{
			MainStorySec:     hoursToSec(num(field(rec, index["main_story"]))),
			CompletionistSec: hoursToSec(num(field(rec, index["completionist"]))),
		}
		polls[name] = total
	}
	return result, nil
}

func hoursToSec(h float64) int {
	return int(math.Round(h * 3600))
}

func field(rec []string, i int) string {
	if i < len(rec) {
		return strings.TrimSpace(rec[i])
	}
	return ""
}

func num(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return v
}

func nilIfNotPositive(v int) *int {
	if v <= 0 {
		return nil
	}
	return &v
}

func AddCompletionData(client *KaggleClient, games []Game) error {
	var completionData map[string]CompletionTime
	path := "./cache/dataset"
	if data, err := LoadCompletionTimeCSV(filepath.Join(path, "hltb_dataset_normalized.csv")); err == nil {
		completionData = data
	} else {
		err := client.Download("b4n4n4p0wer/how-long-to-beat-video-game-playtime-dataset", path)
		if err != nil {
			return fmt.Errorf("cannot download completion time data: %v", err)
		}
		completionData, err = LoadCompletionTimeCSV(filepath.Join(path, "hltb_dataset_normalized.csv"))
		if err != nil {
			return fmt.Errorf("cannot save completion time data: %v", err)
		}
	}

	for i := range games {
		data, ok := completionData[games[i].Name]
		if !ok {
			continue
		}
		games[i].TimeToBeat = nilIfNotPositive(data.MainStorySec)
		games[i].TimeTo100Percent = nilIfNotPositive(data.CompletionistSec)
	}

	return nil
}
