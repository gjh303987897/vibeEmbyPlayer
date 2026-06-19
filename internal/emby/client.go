package emby

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const clientName = "vibeEmbyPlayer"

type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

type ProxyConfig struct {
	Enabled bool
	URL     string
}

type AuthContext struct {
	Endpoint    string
	UserID      string
	AccessToken string
	Proxy       ProxyConfig
}

type LoginRequest struct {
	Endpoint string
	Username string
	Password string
}

type LoginResult struct {
	AccessToken string `json:"accessToken"`
	UserID      string `json:"userId"`
	Username    string `json:"username"`
	ServerName  string `json:"serverName"`
}

type Library struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	CollectionType string `json:"collectionType"`
	Type           string `json:"type"`
}

type ItemSummary struct {
	ID                    string  `json:"id"`
	Name                  string  `json:"name"`
	Type                  string  `json:"type"`
	Overview              string  `json:"overview,omitempty"`
	ProductionYear        int     `json:"productionYear,omitempty"`
	RunTimeTicks          int64   `json:"runTimeTicks,omitempty"`
	CommunityRating       float64 `json:"communityRating,omitempty"`
	SeriesID              string  `json:"seriesId,omitempty"`
	SeriesName            string  `json:"seriesName,omitempty"`
	SeasonID              string  `json:"seasonId,omitempty"`
	SeasonName            string  `json:"seasonName,omitempty"`
	ParentIndexNumber     int     `json:"parentIndexNumber,omitempty"`
	IndexNumber           int     `json:"indexNumber,omitempty"`
	ImageURL              string  `json:"imageUrl,omitempty"`
	BackdropURL           string  `json:"backdropUrl,omitempty"`
	MediaType             string  `json:"mediaType,omitempty"`
	Played                bool    `json:"played"`
	PlaybackPositionTicks int64   `json:"playbackPositionTicks,omitempty"`
}

type PagedItems struct {
	Items            []ItemSummary `json:"items"`
	TotalRecordCount int           `json:"totalRecordCount"`
}

type MediaSource struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Container       string `json:"container,omitempty"`
	Size            int64  `json:"size,omitempty"`
	Bitrate         int    `json:"bitrate,omitempty"`
	Path            string `json:"path,omitempty"`
	DirectStreamURL string `json:"directStreamUrl,omitempty"`
	Width           int    `json:"width,omitempty"`
	Height          int    `json:"height,omitempty"`
}

type ItemDetail struct {
	ItemSummary
	Genres       []string      `json:"genres"`
	Tags         []string      `json:"tags"`
	MediaSources []MediaSource `json:"mediaSources"`
	People       []Person      `json:"people,omitempty"`
	Seasons      []ItemSummary `json:"seasons,omitempty"`
	Episodes     []ItemSummary `json:"episodes,omitempty"`
	SimilarItems []ItemSummary `json:"similarItems,omitempty"`
}

type Person struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Role     string `json:"role,omitempty"`
	Type     string `json:"type,omitempty"`
	ImageURL string `json:"imageUrl,omitempty"`
}

type ItemsQuery struct {
	ParentID   string `json:"parentId"`
	StartIndex int    `json:"startIndex"`
	Limit      int    `json:"limit"`
	SortBy     string `json:"sortBy"`
	SortOrder  string `json:"sortOrder"`
	Filter     string `json:"filter"`
	SearchTerm string `json:"searchTerm"`
}

type PlaybackStartRequest struct {
	ItemID        string `json:"itemId"`
	PositionTicks int64  `json:"positionTicks"`
}

type PlaybackProgressRequest struct {
	ItemID        string `json:"itemId"`
	PositionTicks int64  `json:"positionTicks"`
	IsPaused      bool   `json:"isPaused"`
}

type PlaybackStopRequest struct {
	ItemID        string `json:"itemId"`
	PositionTicks int64  `json:"positionTicks"`
}

type authenticateResponse struct {
	AccessToken string `json:"AccessToken"`
	User        struct {
		ID   string `json:"Id"`
		Name string `json:"Name"`
	} `json:"User"`
	SessionInfo struct {
		ServerName string `json:"ServerName"`
	} `json:"SessionInfo"`
}

type userViewsResponse struct {
	Items []struct {
		ID             string `json:"Id"`
		Name           string `json:"Name"`
		CollectionType string `json:"CollectionType"`
		Type           string `json:"Type"`
	} `json:"Items"`
}

type itemsResponse struct {
	Items            []embyItem `json:"Items"`
	TotalRecordCount int        `json:"TotalRecordCount"`
}

type embyItem struct {
	ID                string                `json:"Id"`
	Name              string                `json:"Name"`
	Type              string                `json:"Type"`
	Overview          string                `json:"Overview"`
	ProductionYear    int                   `json:"ProductionYear"`
	RunTimeTicks      int64                 `json:"RunTimeTicks"`
	CommunityRating   float64               `json:"CommunityRating"`
	SeriesID          string                `json:"SeriesId"`
	SeriesName        string                `json:"SeriesName"`
	SeasonID          string                `json:"SeasonId"`
	SeasonName        string                `json:"SeasonName"`
	ParentIndexNumber int                   `json:"ParentIndexNumber"`
	IndexNumber       int                   `json:"IndexNumber"`
	MediaType         string                `json:"MediaType"`
	Genres            []string              `json:"Genres"`
	Tags              []string              `json:"Tags"`
	ImageTags         map[string]string     `json:"ImageTags"`
	BackdropImageTags []string              `json:"BackdropImageTags"`
	UserData          itemUserData          `json:"UserData"`
	MediaSources      []mediaSourceResponse `json:"MediaSources"`
	People            []personResponse      `json:"People"`
}

type itemUserData struct {
	Played                bool  `json:"Played"`
	PlaybackPositionTicks int64 `json:"PlaybackPositionTicks"`
}

type mediaSourceResponse struct {
	ID              string `json:"Id"`
	Name            string `json:"Name"`
	Container       string `json:"Container"`
	Size            int64  `json:"Size"`
	Bitrate         int    `json:"Bitrate"`
	Path            string `json:"Path"`
	DirectStreamURL string `json:"DirectStreamUrl"`
	Width           int    `json:"Width"`
	Height          int    `json:"Height"`
}

type personResponse struct {
	ID              string `json:"Id"`
	Name            string `json:"Name"`
	Role            string `json:"Role"`
	Type            string `json:"Type"`
	PrimaryImageTag string `json:"PrimaryImageTag"`
}

func NormalizeEndpoint(endpoint string) (string, error) {
	value := strings.TrimSpace(endpoint)
	if value == "" {
		return "", fmt.Errorf("endpoint is required")
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return "", fmt.Errorf("endpoint is not a valid URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("endpoint must start with http:// or https://")
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("endpoint host is required")
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return strings.TrimRight(parsed.String(), "/"), nil
}

func (c *Client) AuthenticateByName(ctx context.Context, request LoginRequest) (*LoginResult, error) {
	endpoint, err := NormalizeEndpoint(request.Endpoint)
	if err != nil {
		return nil, err
	}
	username := strings.TrimSpace(request.Username)
	if username == "" {
		return nil, fmt.Errorf("username is required")
	}
	if request.Password == "" {
		return nil, fmt.Errorf("password is required")
	}

	payload, err := json.Marshal(map[string]string{
		"Username": username,
		"Pw":       request.Password,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal authenticate payload: %w", err)
	}

	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/Users/AuthenticateByName", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create authenticate request: %w", err)
	}
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("Accept", "application/json")
	httpRequest.Header.Set("X-Emby-Authorization", embyAuthorizationHeader())

	var response authenticateResponse
	if err := c.doJSONWithClient(c.httpClient, httpRequest, &response); err != nil {
		return nil, err
	}
	if response.AccessToken == "" || response.User.ID == "" {
		return nil, fmt.Errorf("emby authentication response missing token or user id")
	}
	serverName := response.SessionInfo.ServerName
	if serverName == "" {
		serverName = endpoint
	}
	return &LoginResult{
		AccessToken: response.AccessToken,
		UserID:      response.User.ID,
		Username:    response.User.Name,
		ServerName:  serverName,
	}, nil
}

func (c *Client) GetUserViews(ctx context.Context, endpoint string, userID string, accessToken string) ([]Library, error) {
	normalized, err := NormalizeEndpoint(endpoint)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(userID) == "" {
		return nil, fmt.Errorf("user id is required")
	}
	if strings.TrimSpace(accessToken) == "" {
		return nil, fmt.Errorf("access token is required")
	}
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, normalized+"/Users/"+url.PathEscape(userID)+"/Views", nil)
	if err != nil {
		return nil, fmt.Errorf("create user views request: %w", err)
	}
	httpRequest.Header.Set("Accept", "application/json")
	httpRequest.Header.Set("X-Emby-Token", accessToken)

	var response userViewsResponse
	if err := c.doJSONWithClient(c.httpClient, httpRequest, &response); err != nil {
		return nil, err
	}
	libraries := make([]Library, 0, len(response.Items))
	for _, item := range response.Items {
		libraries = append(libraries, Library{
			ID:             item.ID,
			Name:           item.Name,
			CollectionType: item.CollectionType,
			Type:           item.Type,
		})
	}
	return libraries, nil
}

func (c *Client) GetContinueWatching(ctx context.Context, auth AuthContext, limit int) ([]ItemSummary, error) {
	if limit <= 0 {
		limit = 12
	}
	values := url.Values{}
	values.Set("Recursive", "true")
	values.Set("IncludeItemTypes", "Movie,Episode,Video")
	values.Set("Filters", "IsResumable")
	values.Set("SortBy", "DatePlayed")
	values.Set("SortOrder", "Descending")
	values.Set("Limit", fmt.Sprintf("%d", limit))
	values.Set("Fields", itemFields())

	var response itemsResponse
	if err := c.get(ctx, auth, "/Users/"+url.PathEscape(auth.UserID)+"/Items", values, &response); err != nil {
		return nil, err
	}
	return c.mapItems(auth, response.Items), nil
}

func (c *Client) GetLibraryItems(ctx context.Context, auth AuthContext, query ItemsQuery) (*PagedItems, error) {
	if query.Limit <= 0 {
		query.Limit = 24
	}
	values := url.Values{}
	values.Set("Recursive", "true")
	values.Set("ParentId", query.ParentID)
	values.Set("IncludeItemTypes", "Movie,Video,Series")
	values.Set("StartIndex", fmt.Sprintf("%d", query.StartIndex))
	values.Set("Limit", fmt.Sprintf("%d", query.Limit))
	values.Set("Fields", itemFields())
	if query.SortBy != "" {
		values.Set("SortBy", query.SortBy)
	}
	if query.SortOrder != "" {
		values.Set("SortOrder", query.SortOrder)
	}
	if query.Filter != "" {
		values.Set("Filters", query.Filter)
	}
	if query.SearchTerm != "" {
		values.Set("SearchTerm", query.SearchTerm)
	}

	var response itemsResponse
	if err := c.get(ctx, auth, "/Users/"+url.PathEscape(auth.UserID)+"/Items", values, &response); err != nil {
		return nil, err
	}
	return &PagedItems{
		Items:            c.dedupeLibraryItems(c.mapItems(auth, response.Items)),
		TotalRecordCount: response.TotalRecordCount,
	}, nil
}

func (c *Client) GetItemDetail(ctx context.Context, auth AuthContext, itemID string) (*ItemDetail, error) {
	values := url.Values{}
	values.Set("Fields", itemFields())
	var item embyItem
	if err := c.get(ctx, auth, "/Users/"+url.PathEscape(auth.UserID)+"/Items/"+url.PathEscape(itemID), values, &item); err != nil {
		return nil, err
	}
	detail := &ItemDetail{
		ItemSummary:  c.mapItem(auth, item),
		Genres:       item.Genres,
		Tags:         item.Tags,
		MediaSources: mapMediaSources(item.MediaSources),
		People:       c.mapPeople(auth, item.People),
	}

	seriesID := ""
	if item.Type == "Series" {
		seriesID = item.ID
	} else if item.SeriesID != "" {
		seriesID = item.SeriesID
	}
	if seriesID != "" {
		seasons, _ := c.GetSeriesSeasons(ctx, auth, seriesID)
		detail.Seasons = seasons
		for _, season := range seasons {
			episodes, _ := c.GetSeasonEpisodes(ctx, auth, seriesID, season.ID)
			detail.Episodes = append(detail.Episodes, episodes...)
		}
	}
	if similar, err := c.GetSimilarItems(ctx, auth, item.ID, 12); err == nil {
		detail.SimilarItems = similar
	}
	return detail, nil
}

func (c *Client) GetSimilarItems(ctx context.Context, auth AuthContext, itemID string, limit int) ([]ItemSummary, error) {
	if limit <= 0 {
		limit = 12
	}
	values := url.Values{}
	values.Set("UserId", auth.UserID)
	values.Set("Limit", fmt.Sprintf("%d", limit))
	values.Set("Fields", itemFields())
	var response itemsResponse
	if err := c.get(ctx, auth, "/Items/"+url.PathEscape(itemID)+"/Similar", values, &response); err != nil {
		return nil, err
	}
	return c.mapItems(auth, response.Items), nil
}

func (c *Client) GetSeriesSeasons(ctx context.Context, auth AuthContext, seriesID string) ([]ItemSummary, error) {
	values := url.Values{}
	values.Set("UserId", auth.UserID)
	values.Set("Fields", itemFields())
	var response itemsResponse
	if err := c.get(ctx, auth, "/Shows/"+url.PathEscape(seriesID)+"/Seasons", values, &response); err != nil {
		return nil, err
	}
	return c.mapItems(auth, response.Items), nil
}

func (c *Client) GetSeasonEpisodes(ctx context.Context, auth AuthContext, seriesID string, seasonID string) ([]ItemSummary, error) {
	values := url.Values{}
	values.Set("UserId", auth.UserID)
	values.Set("SeasonId", seasonID)
	values.Set("Fields", itemFields())
	var response itemsResponse
	if err := c.get(ctx, auth, "/Shows/"+url.PathEscape(seriesID)+"/Episodes", values, &response); err != nil {
		return nil, err
	}
	return c.mapItems(auth, response.Items), nil
}

func (c *Client) DirectPlayURL(auth AuthContext, itemID string, mediaSourceID string) (string, http.Header, error) {
	endpoint, err := NormalizeEndpoint(auth.Endpoint)
	if err != nil {
		return "", nil, err
	}
	values := url.Values{}
	values.Set("Static", "true")
	values.Set("api_key", auth.AccessToken)
	if mediaSourceID != "" {
		values.Set("MediaSourceId", mediaSourceID)
	}
	streamURL := endpoint + "/Videos/" + url.PathEscape(itemID) + "/stream?" + values.Encode()
	headers := http.Header{}
	headers.Set("X-Emby-Token", auth.AccessToken)
	return streamURL, headers, nil
}

func (c *Client) ReportPlaybackStart(ctx context.Context, auth AuthContext, request PlaybackStartRequest) error {
	return c.postJSON(ctx, auth, "/Sessions/Playing", map[string]any{
		"ItemId":        request.ItemID,
		"PositionTicks": request.PositionTicks,
		"CanSeek":       true,
	}, nil)
}

func (c *Client) ReportPlaybackProgress(ctx context.Context, auth AuthContext, request PlaybackProgressRequest) error {
	return c.postJSON(ctx, auth, "/Sessions/Playing/Progress", map[string]any{
		"ItemId":        request.ItemID,
		"PositionTicks": request.PositionTicks,
		"IsPaused":      request.IsPaused,
		"CanSeek":       true,
	}, nil)
}

func (c *Client) ReportPlaybackStopped(ctx context.Context, auth AuthContext, request PlaybackStopRequest) error {
	return c.postJSON(ctx, auth, "/Sessions/Playing/Stopped", map[string]any{
		"ItemId":        request.ItemID,
		"PositionTicks": request.PositionTicks,
	}, nil)
}

func (c *Client) get(ctx context.Context, auth AuthContext, apiPath string, query url.Values, target any) error {
	endpoint, err := NormalizeEndpoint(auth.Endpoint)
	if err != nil {
		return err
	}
	requestURL := endpoint + apiPath
	if len(query) > 0 {
		requestURL += "?" + query.Encode()
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return fmt.Errorf("create emby request: %w", err)
	}
	applyAuthHeaders(request, auth.AccessToken)
	return c.doJSONWithClient(c.httpClientForProxy(auth.Proxy), request, target)
}

func (c *Client) postJSON(ctx context.Context, auth AuthContext, apiPath string, payload any, target any) error {
	endpoint, err := NormalizeEndpoint(auth.Endpoint)
	if err != nil {
		return err
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal emby payload: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+apiPath, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create emby request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	applyAuthHeaders(request, auth.AccessToken)
	return c.doJSONWithClient(c.httpClientForProxy(auth.Proxy), request, target)
}

func (c *Client) doJSONWithClient(client *http.Client, request *http.Request, target any) error {
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("emby request failed: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("read emby response: %w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		message := strings.TrimSpace(string(body))
		if message == "" {
			message = response.Status
		}
		return fmt.Errorf("emby returned %s: %s", response.Status, message)
	}
	if len(body) == 0 || target == nil {
		return nil
	}
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("parse emby response: %w", err)
	}
	return nil
}

func (c *Client) httpClientForProxy(proxy ProxyConfig) *http.Client {
	if !proxy.Enabled || strings.TrimSpace(proxy.URL) == "" {
		return c.httpClient
	}
	parsed, err := url.Parse(proxy.URL)
	if err != nil {
		return c.httpClient
	}
	return &http.Client{
		Timeout: 15 * time.Second,
		Transport: &http.Transport{
			Proxy: http.ProxyURL(parsed),
		},
	}
}

func applyAuthHeaders(request *http.Request, accessToken string) {
	request.Header.Set("Accept", "application/json")
	request.Header.Set("X-Emby-Token", accessToken)
}

func (c *Client) mapItems(auth AuthContext, items []embyItem) []ItemSummary {
	result := make([]ItemSummary, 0, len(items))
	for _, item := range items {
		result = append(result, c.mapItem(auth, item))
	}
	return result
}

func (c *Client) dedupeLibraryItems(items []ItemSummary) []ItemSummary {
	seen := make(map[string]struct{}, len(items))
	result := make([]ItemSummary, 0, len(items))
	for _, item := range items {
		key := item.ID
		if item.SeriesID != "" {
			key = "series:" + item.SeriesID
			item.ID = item.SeriesID
			if item.SeriesName != "" {
				item.Name = item.SeriesName
			}
			item.Type = "Series"
			item.SeriesID = ""
			item.SeriesName = ""
			item.SeasonID = ""
			item.SeasonName = ""
			item.ParentIndexNumber = 0
			item.IndexNumber = 0
		}
		if key == "" {
			key = strings.ToLower(strings.TrimSpace(item.Name))
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, item)
	}
	return result
}

func (c *Client) mapItem(auth AuthContext, item embyItem) ItemSummary {
	imageItemID := item.ID
	if item.Type == "Episode" && item.SeriesID != "" {
		imageItemID = item.SeriesID
	}
	return ItemSummary{
		ID:                    item.ID,
		Name:                  item.Name,
		Type:                  item.Type,
		Overview:              item.Overview,
		ProductionYear:        item.ProductionYear,
		RunTimeTicks:          item.RunTimeTicks,
		CommunityRating:       item.CommunityRating,
		SeriesID:              item.SeriesID,
		SeriesName:            item.SeriesName,
		SeasonID:              item.SeasonID,
		SeasonName:            item.SeasonName,
		ParentIndexNumber:     item.ParentIndexNumber,
		IndexNumber:           item.IndexNumber,
		ImageURL:              c.imageURL(auth, imageItemID, "Primary"),
		BackdropURL:           c.backdropURL(auth, item.ID, item.BackdropImageTags),
		MediaType:             item.MediaType,
		Played:                item.UserData.Played,
		PlaybackPositionTicks: item.UserData.PlaybackPositionTicks,
	}
}

func (c *Client) mapPeople(auth AuthContext, people []personResponse) []Person {
	result := make([]Person, 0, len(people))
	for _, person := range people {
		result = append(result, Person{
			ID:       person.ID,
			Name:     person.Name,
			Role:     person.Role,
			Type:     person.Type,
			ImageURL: c.imageURL(auth, person.ID, "Primary"),
		})
	}
	return result
}

func (c *Client) imageURL(auth AuthContext, itemID string, imageType string) string {
	endpoint, err := NormalizeEndpoint(auth.Endpoint)
	if err != nil || itemID == "" {
		return ""
	}
	values := url.Values{}
	values.Set("api_key", auth.AccessToken)
	values.Set("quality", "90")
	return endpoint + "/Items/" + url.PathEscape(itemID) + "/Images/" + imageType + "?" + values.Encode()
}

func (c *Client) backdropURL(auth AuthContext, itemID string, tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	endpoint, err := NormalizeEndpoint(auth.Endpoint)
	if err != nil || itemID == "" {
		return ""
	}
	values := url.Values{}
	values.Set("api_key", auth.AccessToken)
	values.Set("tag", tags[0])
	values.Set("quality", "90")
	return endpoint + "/Items/" + url.PathEscape(itemID) + "/Images/Backdrop/0?" + values.Encode()
}

func mapMediaSources(sources []mediaSourceResponse) []MediaSource {
	result := make([]MediaSource, 0, len(sources))
	for _, source := range sources {
		result = append(result, MediaSource{
			ID:              source.ID,
			Name:            source.Name,
			Container:       source.Container,
			Size:            source.Size,
			Bitrate:         source.Bitrate,
			Path:            source.Path,
			DirectStreamURL: source.DirectStreamURL,
			Width:           source.Width,
			Height:          source.Height,
		})
	}
	return result
}

func itemFields() string {
	return "PrimaryImageAspectRatio,Overview,Genres,Tags,People,MediaSources,UserData,ProductionYear,RunTimeTicks,CommunityRating,SeriesInfo"
}

func embyAuthorizationHeader() string {
	return `MediaBrowser Client="` + clientName + `", Device="Desktop", DeviceId="vibe-emby-player", Version="0.1.0"`
}
