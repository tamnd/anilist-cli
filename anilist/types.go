package anilist

// Media is one anime or manga record emitted by every CLI command.
type Media struct {
	Rank         int      `json:"rank"`
	ID           int      `json:"id"           kit:"id"`
	TitleRomaji  string   `json:"title_romaji"`
	TitleEnglish string   `json:"title_english"`
	Type         string   `json:"type"`     // "ANIME" or "MANGA"
	Episodes     int      `json:"episodes"` // anime only; 0 for manga
	Chapters     int      `json:"chapters"` // manga only; 0 for anime
	Status       string   `json:"status"`   // "FINISHED", "RELEASING", etc.
	Score        int      `json:"score"`    // averageScore 0-100
	Genres       []string `json:"genres"`
	Description  string   `json:"description"` // HTML stripped, 200 char limit
	SiteURL      string   `json:"site_url"`    // e.g. https://anilist.co/anime/16498
}

// Character is a single character record returned by the character command.
type Character struct {
	ID     int    `json:"id"     kit:"id"`
	Name   string `json:"name"`
	Gender string `json:"gender"`
	Birth  string `json:"birth,omitempty"` // formatted date of birth
}

// unexported wire types used only for JSON decode inside anilist.go

type rawTitle struct {
	Romaji  string `json:"romaji"`
	English string `json:"english"`
}

type rawMedia struct {
	ID           int      `json:"id"`
	Title        rawTitle `json:"title"`
	Type         string   `json:"type"`
	Episodes     int      `json:"episodes"`
	Chapters     int      `json:"chapters"`
	Status       string   `json:"status"`
	AverageScore int      `json:"averageScore"`
	Genres       []string `json:"genres"`
	Description  string   `json:"description"`
	SiteURL      string   `json:"siteUrl"`
}

type rawPage struct {
	Media []rawMedia `json:"media"`
}

type rawPageData struct {
	Page rawPage `json:"Page"`
}

type pageResponse struct {
	Data rawPageData `json:"data"`
}

type rawMediaData struct {
	Media rawMedia `json:"Media"`
}

type mediaResponse struct {
	Data rawMediaData `json:"data"`
}

// Character wire types

type rawDateOfBirth struct {
	Year  int `json:"year"`
	Month int `json:"month"`
	Day   int `json:"day"`
}

type rawCharacterName struct {
	Full string `json:"full"`
}

type rawCharacter struct {
	ID          int              `json:"id"`
	Name        rawCharacterName `json:"name"`
	Gender      string           `json:"gender"`
	DateOfBirth rawDateOfBirth   `json:"dateOfBirth"`
}

type rawCharacterData struct {
	Character rawCharacter `json:"Character"`
}

type characterResponse struct {
	Data rawCharacterData `json:"data"`
}
