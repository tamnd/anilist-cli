package anilist_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/anilist-cli/anilist"
)

const fakeSearchJSON = `{"data":{"Page":{"media":[
  {"id":16498,"title":{"romaji":"Shingeki no Kyojin","english":"Attack on Titan"},"type":"ANIME","episodes":25,"chapters":0,"status":"FINISHED","averageScore":85,"genres":["Action","Adventure","Drama"],"description":"Centuries ago, mankind was slaughtered to near extinction.","siteUrl":"https://anilist.co/anime/16498"},
  {"id":110277,"title":{"romaji":"Shingeki no Kyojin: The Final Season","english":"Attack on Titan Final Season"},"type":"ANIME","episodes":16,"chapters":0,"status":"FINISHED","averageScore":87,"genres":["Action","Drama"],"description":"The war for Paradis zeroes in.","siteUrl":"https://anilist.co/anime/110277"}
]}}}`

const fakeMediaJSON = `{"data":{"Media":{"id":1,"title":{"romaji":"Cowboy Bebop","english":"Cowboy Bebop"},"type":"ANIME","episodes":26,"chapters":0,"status":"FINISHED","averageScore":86,"genres":["Action","Adventure","Drama","Sci-Fi"],"description":"Follow interstellar bounty hunters.","siteUrl":"https://anilist.co/anime/1"}}}`

func newTestClient(ts *httptest.Server) *anilist.Client {
	cfg := anilist.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 3
	return anilist.NewClient(cfg)
}

func TestSearchSendsContentTypeJSON(t *testing.T) {
	var gotContentType string
	var gotBody map[string]any

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		_, _ = fmt.Fprint(w, fakeSearchJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Search(context.Background(), "attack on titan", "ANIME", 5)
	if err != nil {
		t.Fatal(err)
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", gotContentType)
	}
	if _, ok := gotBody["query"]; !ok {
		t.Error("POST body missing 'query' field")
	}
}

func TestSearchParsesItems(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeSearchJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	items, err := c.Search(context.Background(), "attack on titan", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(items))
	}
	if items[0].Rank != 1 {
		t.Errorf("items[0].Rank = %d, want 1", items[0].Rank)
	}
	if items[0].TitleRomaji != "Shingeki no Kyojin" {
		t.Errorf("items[0].TitleRomaji = %q, want Shingeki no Kyojin", items[0].TitleRomaji)
	}
	if items[0].TitleEnglish != "Attack on Titan" {
		t.Errorf("items[0].TitleEnglish = %q, want Attack on Titan", items[0].TitleEnglish)
	}
	if items[0].Score != 85 {
		t.Errorf("items[0].Score = %d, want 85", items[0].Score)
	}
	if items[0].SiteURL != "https://anilist.co/anime/16498" {
		t.Errorf("items[0].SiteURL = %q, want https://anilist.co/anime/16498", items[0].SiteURL)
	}
}

func TestSearchLimitRespected(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeSearchJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	items, err := c.Search(context.Background(), "attack on titan", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Errorf("len(items) = %d, want 1", len(items))
	}
}

func TestSearchRetriesOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = fmt.Fprint(w, fakeSearchJSON)
	}))
	defer ts.Close()

	cfg := anilist.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 3
	c := anilist.NewClient(cfg)

	_, err := c.Search(context.Background(), "test", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
}

func TestMediaParsesItem(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeMediaJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	item, err := c.Media(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if item.ID != 1 {
		t.Errorf("item.ID = %d, want 1", item.ID)
	}
	if item.TitleRomaji != "Cowboy Bebop" {
		t.Errorf("item.TitleRomaji = %q, want Cowboy Bebop", item.TitleRomaji)
	}
	if item.Episodes != 26 {
		t.Errorf("item.Episodes = %d, want 26", item.Episodes)
	}
	if item.Status != "FINISHED" {
		t.Errorf("item.Status = %q, want FINISHED", item.Status)
	}
	if item.Score != 86 {
		t.Errorf("item.Score = %d, want 86", item.Score)
	}
}

const fakeTopJSON = `{"data":{"Page":{"media":[
  {"id":5114,"title":{"romaji":"Fullmetal Alchemist: Brotherhood","english":"Fullmetal Alchemist: Brotherhood"},"type":"ANIME","episodes":64,"chapters":0,"status":"FINISHED","averageScore":92,"genres":["Action","Adventure","Drama","Fantasy"],"description":"Two brothers search for a Philosopher's Stone.","siteUrl":"https://anilist.co/anime/5114"},
  {"id":9253,"title":{"romaji":"Steins;Gate","english":"Steins;Gate"},"type":"ANIME","episodes":24,"chapters":0,"status":"FINISHED","averageScore":93,"genres":["Drama","Sci-Fi","Thriller"],"description":"A self-proclaimed mad scientist discovers time travel.","siteUrl":"https://anilist.co/anime/9253"}
]}}}`

const fakeCharacterJSON = `{"data":{"Character":{"id":17,"name":{"full":"Naruto Uzumaki"},"gender":"Male","dateOfBirth":{"year":null,"month":10,"day":10}}}}`

func TestTopParsesItems(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeTopJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	items, err := c.Top(context.Background(), "ANIME", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(items))
	}
	if items[0].Rank != 1 {
		t.Errorf("items[0].Rank = %d, want 1", items[0].Rank)
	}
	if items[0].TitleRomaji != "Fullmetal Alchemist: Brotherhood" {
		t.Errorf("items[0].TitleRomaji = %q, want Fullmetal Alchemist: Brotherhood", items[0].TitleRomaji)
	}
	if items[0].Score != 92 {
		t.Errorf("items[0].Score = %d, want 92", items[0].Score)
	}
}

func TestTopLimitRespected(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeTopJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	items, err := c.Top(context.Background(), "ANIME", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Errorf("len(items) = %d, want 1", len(items))
	}
}

func TestCharacterParsesItem(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeCharacterJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	ch, err := c.Character(context.Background(), "Naruto Uzumaki")
	if err != nil {
		t.Fatal(err)
	}
	if ch.ID != 17 {
		t.Errorf("ch.ID = %d, want 17", ch.ID)
	}
	if ch.Name != "Naruto Uzumaki" {
		t.Errorf("ch.Name = %q, want Naruto Uzumaki", ch.Name)
	}
	if ch.Gender != "Male" {
		t.Errorf("ch.Gender = %q, want Male", ch.Gender)
	}
}

func TestCharacterSendsContentTypeJSON(t *testing.T) {
	var gotContentType string
	var gotBody map[string]any

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		_, _ = fmt.Fprint(w, fakeCharacterJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Character(context.Background(), "Naruto")
	if err != nil {
		t.Fatal(err)
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", gotContentType)
	}
	if _, ok := gotBody["query"]; !ok {
		t.Error("POST body missing 'query' field")
	}
}
