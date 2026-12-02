package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type authToken struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	TokenType   string `json:"token_type"`
}

var authorization string
var clientID string

var baseURL = "https://api.igdb.com/v4/"

func getAuth(clientID, clientSecret string) authToken {
	authString := "https://id.twitch.tv/oauth2/token?client_id=" + clientID +
		"&client_secret=" + clientSecret +
		"&grant_type=client_credentials"
	res, err := http.Post(authString, "", nil)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatal(err)
	}
	if res.StatusCode != 200 {
		log.Fatalf("auth request failed: status code %v, status: %v", res.StatusCode, res.Status)
	}

	var token authToken
	if err := json.Unmarshal(body, &token); err != nil {
		log.Fatal(err)
	}

	return token
}

func sendRequest(client *http.Client, endpoint string, body *strings.Reader) ([]byte, error) {
	req, err := http.NewRequest(http.MethodPost, baseURL+endpoint, body)
	if err != nil {
		return []byte{}, err
	}

	req.Header.Set("Client-ID", clientID)
	req.Header.Set("Authorization", "Bearer "+authorization)
	req.Header.Set("Accept", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return []byte{}, err
	}
	defer res.Body.Close()
	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		return []byte{}, err
	}
	if !(res.StatusCode >= 200 && res.StatusCode < 300) {
		return []byte{}, errors.New(string(resBody))
	}
	return resBody, nil

}

func interactive(client *http.Client) {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("endpoint: ")
		inputEndpoint, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Input error: ", err)
			continue
		}
		inputEndpoint = strings.TrimSpace(inputEndpoint)

		fmt.Print("body: ")
		inputBody, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Input error: ", err)
		}
		inputBody = strings.TrimSpace(inputBody)
		res, err := sendRequest(client, inputEndpoint, strings.NewReader(inputBody)) // fields name, rating; limit 10;
		if err != nil {
			log.Print(err)
			continue
		}
		var resJson bytes.Buffer
		err = json.Indent(&resJson, res, "", "	")
		fmt.Println(resJson.String())
	}
}

func bulkFetch(client *http.Client, endpoint, body string, num int) (string, error) {
	var resConcat strings.Builder
	var offset int
	for offset < num {
		limit := min(500, num-offset)

		page := fmt.Sprintf(" limit %d; offset %d;", limit, offset)
		res, err := sendRequest(client, endpoint, strings.NewReader(body+page))
		if err != nil {
			return "", err
		}
		if offset == 0 {
			resConcat.Write(res[:len(res)-1])
		} else {
			resConcat.WriteRune(',')
			resConcat.Write(res[1 : len(res)-1])
		}
		time.Sleep(250 * time.Millisecond)

		offset += limit
	}
	resConcat.WriteRune(']')

	return resConcat.String(), nil
}

func bulkFetchCached(client *http.Client, endpoint, body string, num int) (string, error) {
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s@@%s@@%d", endpoint, body, num))))
	cachePath := "./cache/requests/" + hash + ".json"
	cacheData, err := os.ReadFile(cachePath)
	if err == nil {
		return string(cacheData), nil
	}

	requestData, err := bulkFetch(client, endpoint, body, num)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll("./cache/requests", 0775); err != nil {
		return "", fmt.Errorf("failed to create cache directory: %v", err)
	}

	if err := os.WriteFile(cachePath, []byte(requestData), 0644); err != nil {
		return "", fmt.Errorf("failed to create cache file: %v", err)
	}
	return requestData, nil
}

func bulkFetchIDs(client *http.Client, endpoint, fields string, ids []int64) (string, error) {
	var resConcat strings.Builder
	start := 0
	for start < len(ids) {
		end := min(start+500, len(ids))

		requestIDs := strings.Builder{}
		requestIDs.WriteString(strconv.FormatInt(ids[start], 10))
		for _, id := range ids[start+1 : end] {
			requestIDs.WriteRune(',')
			requestIDs.WriteString(strconv.FormatInt(id, 10))
		}

		res, err := sendRequest(client, endpoint, strings.NewReader("fields "+fields+"; where id = ("+requestIDs.String()+"); limit "+strconv.FormatInt(int64(end-start), 10)+";"))
		if err != nil {
			return "", err
		}
		if start == 0 {
			resConcat.Write(res[:len(res)-1])
		} else {
			resConcat.WriteRune(',')
			resConcat.Write(res[1 : len(res)-1])
		}
		time.Sleep(250 * time.Millisecond)

		start = end
	}
	resConcat.WriteRune(']')

	return resConcat.String(), nil
}

func bulkFetchIDsCached(client *http.Client, endpoint, fields string, ids []int64) (string, error) {
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s@@%s@@%v", endpoint, fields, ids))))
	cachePath := "./cache/requests/" + hash + ".json"
	cacheData, err := os.ReadFile(cachePath)
	if err == nil {
		return string(cacheData), nil
	}

	requestData, err := bulkFetchIDs(client, endpoint, fields, ids)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll("./cache/requests", 0775); err != nil {
		return "", fmt.Errorf("failed to create cache directory: %v", err)
	}

	if err := os.WriteFile(cachePath, []byte(requestData), 0644); err != nil {
		return "", fmt.Errorf("failed to create cache file: %v", err)
	}
	return requestData, nil
}

func mergeInvolvedCompanies(list []InvolvedCompany) []InvolvedCompany {
	type Key struct {
		game    int64
		company int64
	}
	index := make(map[Key]int, len(list))
	merged := make([]InvolvedCompany, 0, len(list))

	for _, ic := range list {
		key := Key{game: ic.Game, company: ic.Company}
		if i, ok := index[key]; ok {
			merged[i].Developer = merged[i].Developer || ic.Developer
			merged[i].Publisher = merged[i].Publisher || ic.Publisher
			merged[i].Porting = merged[i].Porting || ic.Porting
			continue
		}
		index[key] = len(merged)
		merged = append(merged, ic)
	}
	return merged
}

func CollectData() error {
	client := &http.Client{Timeout: 10 * time.Second}

	fmt.Println("CollectData: fetching games")
	gameListString, err := bulkFetchCached(client, "games", "fields id, name, slug, cover, artworks, screenshots, genres, involved_companies, rating, first_release_date; where version_parent = null & parent_game = null & rating_count > 0; sort rating_count desc;", 10000)
	if err != nil {
		return err
	}
	gameList := []Game{}
	err = json.Unmarshal([]byte(gameListString), &gameList)
	if err != nil {
		return err
	}

	fmt.Println("CollectData: fetching genres")
	genreIDSet := make(map[int64]struct{})
	genreIDs := []int64{}
	for _, game := range gameList {
		for _, genreID := range game.Genres {
			if _, ok := genreIDSet[genreID]; !ok {
				genreIDSet[genreID] = struct{}{}
				genreIDs = append(genreIDs, genreID)
			}
		}
	}

	genreListString, err := bulkFetchIDsCached(client, "genres", "id, name, slug", genreIDs)
	if err != nil {
		return err
	}
	genreList := []Genre{}
	if err := json.Unmarshal([]byte(genreListString), &genreList); err != nil {
		return err
	}

	fmt.Println("CollectData: fetching involved_companies")
	InvolvedCompanyIDSet := make(map[int64]struct{})
	involvedCompanyIDs := []int64{}
	for _, game := range gameList {
		for _, InvolvedCompanyID := range game.InvolvedCompanies {
			if _, ok := InvolvedCompanyIDSet[InvolvedCompanyID]; !ok {
				InvolvedCompanyIDSet[InvolvedCompanyID] = struct{}{}
				involvedCompanyIDs = append(involvedCompanyIDs, InvolvedCompanyID)
			}
		}
	}

	InvolvedCompaniesString, err := bulkFetchIDsCached(client, "involved_companies", "*", involvedCompanyIDs)
	if err != nil {
		return err
	}

	involvedCompanyList := []InvolvedCompany{}
	if err := json.Unmarshal([]byte(InvolvedCompaniesString), &involvedCompanyList); err != nil {
		return err
	}
	involvedCompanyList = mergeInvolvedCompanies(involvedCompanyList)

	fmt.Println("CollectData: fetching companies")
	CompaniesIDSet := make(map[int64]struct{})
	CompaniesIDs := []int64{}
	for _, ic := range involvedCompanyList {
		if _, ok := CompaniesIDSet[ic.Company]; !ok {
			CompaniesIDSet[ic.Company] = struct{}{}
			CompaniesIDs = append(CompaniesIDs, ic.Company)
		}
	}

	CompanyListString, err := bulkFetchIDsCached(client, "companies", "id, name, slug", CompaniesIDs)
	if err != nil {
		return err
	}
	companiyList := []Company{}
	if err := json.Unmarshal([]byte(CompanyListString), &companiyList); err != nil {
		return err
	}

	fmt.Println("CollectData: fetching artworks")
	ArtworksIDSet := make(map[int64]struct{})
	ArtworksIDs := []int64{}
	for _, game := range gameList {
		for _, artID := range game.Artworks {
			if _, ok := ArtworksIDSet[artID]; !ok {
				ArtworksIDSet[artID] = struct{}{}
				ArtworksIDs = append(ArtworksIDs, artID)
			}
		}
	}

	ArtworksListString, err := bulkFetchIDsCached(client, "artworks", "*", ArtworksIDs)
	if err != nil {
		return err
	}

	ArtworksList := []GameArt{}
	if err := json.Unmarshal([]byte(ArtworksListString), &ArtworksList); err != nil {
		return err
	}

	known := make(map[int64]struct{}, len(ArtworksList))
	for _, a := range ArtworksList {
		known[a.ID] = struct{}{}
	}

	missing := 0
	for i := range gameList {
		kept := gameList[i].Artworks[:0]
		for _, id := range gameList[i].Artworks {
			if _, ok := known[id]; ok {
				kept = append(kept, id)
			} else {
				missing++
				fmt.Printf("game %d references unknown artwork %d", gameList[i].ID, id)
			}
		}
		gameList[i].Artworks = kept
	}
	fmt.Printf("CollectData: dropped %d artwork references\n", missing)

	data, err := CreateStore()
	if err != nil {
		return err
	}
	defer data.Close()

	if err := data.AddGames(gameList); err != nil {
		return err
	}

	if err := data.AddGenres(genreList); err != nil {
		return err
	}

	if err := data.AddGameGenre(gameList); err != nil {
		return err
	}

	if err := data.AddCompanies(companiyList); err != nil {
		return err
	}

	if err := data.AddInvolvedCompanies(involvedCompanyList); err != nil {
		return err
	}

	if err := data.AddArtworks(ArtworksList); err != nil {
		return err
	}

	if err := data.AddGameArtwork(gameList); err != nil {
		return err
	}

	return nil
}

func main() {

	clientID = os.Getenv("IGDB_CLIENT_ID")
	token := getAuth(clientID, os.Getenv("IGDB_SECRET"))
	authorization = token.AccessToken

	err := CollectData()
	if err != nil {
		log.Fatal(err)
	}

	// client := &http.Client{Timeout: 10 * time.Second}
	// interactive(client)

	// time.Sleep(250 * time.Millisecond)
	// gameList, err := bulkFetch(client, "games", "fields id, name, slug, cover, artworks, screenshots, genres, involved_companies, rating, first_release_date; where version_parent = null & parent_game = null & rating_count > 0; sort rating_count desc;", 10000)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// os.WriteFile("./games.json", []byte(gameList), 0644)
}
