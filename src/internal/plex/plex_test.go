package plex

import (
	"encoding/json"
	"testing"
)

// Real Plex responses carry both "guid" (string) and "Guid" (list); both must decode.
func TestItemDecodesBothGuidForms(t *testing.T) {
	body := `{"MediaContainer":{"Metadata":[
		{"ratingKey":"10","title":"Heat","year":1995,"type":"movie","guid":"plex://movie/5d776825880197001ec967c8",
		 "Guid":[{"id":"imdb://tt0113277"},{"id":"tmdb://949"},{"id":"tvdb://1043"}]},
		{"ratingKey":"11","title":"Old Agent Item","type":"movie","guid":"com.plexapp.agents.imdb://tt0113277?lang=en"}
	]}}`
	var c struct {
		MediaContainer struct {
			Metadata []Item `json:"Metadata"`
		} `json:"MediaContainer"`
	}
	if err := json.Unmarshal([]byte(body), &c); err != nil {
		t.Fatal(err)
	}
	items := c.MediaContainer.Metadata
	if len(items) != 2 || items[0].TMDBID() != 949 || items[0].PlexGUID != "plex://movie/5d776825880197001ec967c8" {
		t.Fatalf("got %+v", items)
	}
	if items[1].TMDBID() != 0 {
		t.Fatalf("item without external ids should have no TMDB id: %+v", items[1])
	}
}
