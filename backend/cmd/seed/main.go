package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func interactive(client *IGDBClient) {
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
		res, err := client.SendRequest(inputEndpoint, inputBody)
		if err != nil {
			log.Print(err)
			continue
		}
		var resJson bytes.Buffer
		err = json.Indent(&resJson, res, "", "	")
		fmt.Println(resJson.String())
	}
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

func CollectData(igdb *IGDBClient, kaggle *KaggleClient) error {
	fmt.Println("CollectData: fetching games")
	gameList, err := igdb.BulkFetch[Game]("games", "fields id, name, slug, cover, artworks, screenshots, genres, involved_companies, platforms,rating, first_release_date; where version_parent = null & parent_game = null & rating_count > 0; sort rating_count desc;", 10000)
	if err != nil {
		return err
	}

	fmt.Println("CollectData: fetching genres")
	genreIDs := collectIDs(gameList, func(g Game) []int64 { return g.Genres })
	genreList, err := igdb.FetchIds[Genre]("genres", "id, name, slug", genreIDs)
	if err != nil {
		return err
	}

	fmt.Println("CollectData: fetching involved_companies")
	involvedCompanyIDs := collectIDs(gameList, func(g Game) []int64 { return g.InvolvedCompanies })
	involvedCompanyList, err := igdb.FetchIds[InvolvedCompany]("involved_companies", "*", involvedCompanyIDs)
	if err != nil {
		return err
	}
	involvedCompanyList = mergeInvolvedCompanies(involvedCompanyList)

	fmt.Println("CollectData: fetching companies")
	companiesIDs := collectIDs(involvedCompanyList, func(ic InvolvedCompany) []int64 { return []int64{ic.Company} })
	companiyList, err := igdb.FetchIds[Company]("companies", "id, name, slug", companiesIDs)
	if err != nil {
		return err
	}

	fmt.Println("CollectData: fetching platforms")
	platformIDs := collectIDs(gameList, func(g Game) []int64 { return g.Platforms })
	platformList, err := igdb.FetchIds[Platform]("platforms", "id, name, slug", platformIDs)
	if err != nil {
		return err
	}

	fmt.Println("CollectData: fetching artworks")
	artworksIDs := collectIDs(gameList, func(g Game) []int64 { return g.Artworks })
	artworksList, err := igdb.FetchIds[ImageData]("artworks", "*", artworksIDs)
	if err != nil {
		return err
	}

	// check that all artworks in Games actually exist
	known := make(map[int64]struct{}, len(artworksList))
	for _, a := range artworksList {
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
				fmt.Printf("game %d references unknown artwork %d\n", gameList[i].ID, id)
			}
		}
		gameList[i].Artworks = kept
	}
	fmt.Printf("CollectData: dropped %d artwork references\n", missing)

	fmt.Println("CollectData: Adding Game completion data")
	AddCompletionData(kaggle, gameList)

	fmt.Println("CollectData: Adding data to database")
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

	if err := data.AddPlatforms(platformList); err != nil {
		return err
	}

	if err := data.AddGamePlatform(gameList); err != nil {
		return err
	}

	if err := data.AddArtworks(artworksList); err != nil {
		return err
	}

	if err := data.AddGameArtwork(gameList); err != nil {
		return err
	}

	return nil
}

func main() {
	IGDBClient := IGDBClient{http: &http.Client{Timeout: 10 * time.Second}}
	IGDBClient.getAuth(os.Getenv("IGDB_CLIENT_ID"), os.Getenv("IGDB_SECRET"))

	KaggleClient := KaggleClient{token: os.Getenv("KAGGLE_API_TOKEN")}
	err := CollectData(&IGDBClient, &KaggleClient)
	if err != nil {
		log.Fatal(err)
	}

	//interactive(&IGDBClient)

}
