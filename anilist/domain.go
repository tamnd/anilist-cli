package anilist

import (
	"context"
	"strings"
	"time"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes anilist as a kit Domain driver.
//
// A multi-domain host (ant) enables it with a single blank import:
//
//	import _ "github.com/tamnd/anilist-cli/anilist"
//
// The same Domain also builds the standalone anilist binary (see cli.NewApp).
func init() { kit.Register(Domain{}) }

// Domain is the anilist driver.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against,
// and the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "anilist",
		Hosts:  []string{"graphql.anilist.co", "anilist.co"},
		Identity: kit.Identity{
			Binary: "anilist",
			Short:  "AniList anime and manga search",
			Long: `anilist fetches anime and manga data from the AniList GraphQL API.
No API key required.`,
			Site: "anilist.co",
			Repo: "https://github.com/tamnd/anilist-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	// anime: search anime by keyword
	kit.Handle(app, kit.OpMeta{
		Name:    "anime",
		Group:   "read",
		List:    true,
		Summary: "Search for an anime by name",
		Args:    []kit.Arg{{Name: "query", Help: "anime title to search"}},
	}, animeOp)

	// manga: search manga by keyword
	kit.Handle(app, kit.OpMeta{
		Name:    "manga",
		Group:   "read",
		List:    true,
		Summary: "Search for a manga by name",
		Args:    []kit.Arg{{Name: "query", Help: "manga title to search"}},
	}, mangaOp)

	// top: list top anime or manga by popularity
	kit.Handle(app, kit.OpMeta{
		Name:    "top",
		Group:   "read",
		List:    true,
		Summary: "List top anime or manga by popularity",
	}, topOp)

	// character: search for a character by name
	kit.Handle(app, kit.OpMeta{
		Name:    "character",
		Group:   "read",
		Single:  true,
		Summary: "Search for a character by name",
		Args:    []kit.Arg{{Name: "query", Help: "character name to search"}},
	}, characterOp)

	// search: query anime and manga by keyword (generic)
	kit.Handle(app, kit.OpMeta{
		Name:    "search",
		Group:   "read",
		List:    true,
		Summary: "Search anime and manga by keyword",
		Args:    []kit.Arg{{Name: "query", Help: "search keyword"}},
	}, searchOp)

	// media: fetch a single media entry by AniList ID
	kit.Handle(app, kit.OpMeta{
		Name:    "media",
		Group:   "read",
		Single:  true,
		Summary: "Fetch a single anime or manga by AniList ID",
		Args:    []kit.Arg{{Name: "id", Help: "AniList media ID"}},
	}, mediaOp)
}

// newClient builds the client from host-resolved config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- inputs ---

type animeInput struct {
	Query  string        `kit:"arg"          help:"anime title to search"`
	Limit  int           `kit:"flag,inherit" help:"max results"`
	Delay  time.Duration `kit:"flag,inherit" help:"minimum spacing between requests"`
	Client *Client       `kit:"inject"`
}

type mangaInput struct {
	Query  string        `kit:"arg"          help:"manga title to search"`
	Limit  int           `kit:"flag,inherit" help:"max results"`
	Delay  time.Duration `kit:"flag,inherit" help:"minimum spacing between requests"`
	Client *Client       `kit:"inject"`
}

type topInput struct {
	Type   string        `kit:"flag"         help:"media type: anime or manga (default: anime)"`
	Limit  int           `kit:"flag,inherit" help:"max results (default: 10)"`
	Delay  time.Duration `kit:"flag,inherit" help:"minimum spacing between requests"`
	Client *Client       `kit:"inject"`
}

type characterInput struct {
	Query  string  `kit:"arg"    help:"character name to search"`
	Client *Client `kit:"inject"`
}

type searchInput struct {
	Query  string        `kit:"arg"          help:"search keyword"`
	Type   string        `kit:"flag"         help:"media type: anime or manga"`
	Limit  int           `kit:"flag,inherit" help:"max results"`
	Delay  time.Duration `kit:"flag,inherit" help:"minimum spacing between requests"`
	Client *Client       `kit:"inject"`
}

type mediaInput struct {
	ID     int     `kit:"arg"    help:"AniList media ID"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func animeOp(ctx context.Context, in animeInput, emit func(Media) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	items, err := in.Client.Search(ctx, in.Query, "ANIME", limit)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

func mangaOp(ctx context.Context, in mangaInput, emit func(Media) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	items, err := in.Client.Search(ctx, in.Query, "MANGA", limit)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

func topOp(ctx context.Context, in topInput, emit func(Media) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 10
	}
	mediaType := strings.ToUpper(in.Type)
	if mediaType == "" {
		mediaType = "ANIME"
	}
	items, err := in.Client.Top(ctx, mediaType, limit)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

func characterOp(ctx context.Context, in characterInput, emit func(Character) error) error {
	ch, err := in.Client.Character(ctx, in.Query)
	if err != nil {
		return mapErr(err)
	}
	return emit(ch)
}

func searchOp(ctx context.Context, in searchInput, emit func(Media) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	mediaType := strings.ToUpper(in.Type)
	items, err := in.Client.Search(ctx, in.Query, mediaType, limit)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

func mediaOp(ctx context.Context, in mediaInput, emit func(Media) error) error {
	item, err := in.Client.Media(ctx, in.ID)
	if err != nil {
		return mapErr(err)
	}
	return emit(item)
}

// --- Resolver ---

// Classify turns an input into the canonical (type, id).
func (Domain) Classify(input string) (uriType, id string, err error) {
	if input == "" {
		return "", "", errs.Usage("empty anilist reference")
	}
	return "media", input, nil
}

// Locate returns the live https URL for a (type, id).
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "media":
		return "https://anilist.co/anime/" + id, nil
	default:
		return "", errs.Usage("anilist has no resource type %q", uriType)
	}
}

// mapErr converts a library error into the kit error kind.
func mapErr(err error) error {
	return err
}
