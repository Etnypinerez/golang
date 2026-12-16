package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"cat-explorer/internal/models"
)

const cdnImageURL = "https://cdn2.thecatapi.com/images/%s.jpg"

var nonAlnumRe = regexp.MustCompile(`[^a-z0-9]+`)

// CatAPIError representa un error traducido de la API externa con su código HTTP.
type CatAPIError struct {
	StatusCode int
	Detail     string
}

func (e *CatAPIError) Error() string { return e.Detail }

// CatProvider permite sustituir el cliente real en los tests unitarios.
type CatProvider interface {
	Source() models.DataSource
	ListBreeds(ctx context.Context, page, limit int) ([]models.Breed, error)
	SearchBreeds(ctx context.Context, query string) ([]models.Breed, error)
	GetBreed(ctx context.Context, breedID string) (*models.Breed, error)
	GetImages(ctx context.Context, limit int, breedID string) ([]models.CatImage, error)
	RandomFact(ctx context.Context) (*models.CatFact, error)
}

type CatService struct {
	client        *http.Client
	catBaseURL    string
	catAPIKey     string
	factsBaseURL  string
}

func NewCatService(catBaseURL, catAPIKey, factsBaseURL string, timeout time.Duration) *CatService {
	return &CatService{
		client:       &http.Client{Timeout: timeout},
		catBaseURL:   strings.TrimRight(catBaseURL, "/"),
		catAPIKey:    strings.TrimSpace(catAPIKey),
		factsBaseURL: strings.TrimRight(factsBaseURL, "/"),
	}
}

func (s *CatService) hasAPIKey() bool { return s.catAPIKey != "" }

func (s *CatService) Source() models.DataSource {
	if s.hasAPIKey() {
		return models.DataSource{
			BreedsProvider:   "The Cat API",
			ImagesProvider:   "The Cat API",
			APIKeyConfigured: true,
		}
	}
	return models.DataSource{
		BreedsProvider:   "Cat Facts API",
		ImagesProvider:   "The Cat API",
		APIKeyConfigured: false,
	}
}

// ---------- Estructuras crudas de las APIs externas ----------

type rawCatAPIBreed struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	Origin           *string `json:"origin"`
	Temperament      *string `json:"temperament"`
	Description      *string `json:"description"`
	LifeSpan         *string `json:"life_span"`
	WikipediaURL     *string `json:"wikipedia_url"`
	ReferenceImageID string  `json:"reference_image_id"`
	Image            *struct {
		URL string `json:"url"`
	} `json:"image"`
	Weight *struct {
		Metric string `json:"metric"`
	} `json:"weight"`
	AffectionLevel *int `json:"affection_level"`
	EnergyLevel    *int `json:"energy_level"`
	Intelligence   *int `json:"intelligence"`
	ChildFriendly  *int `json:"child_friendly"`
	DogFriendly    *int `json:"dog_friendly"`
}

type rawCatAPIImage struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Width  *int   `json:"width"`
	Height *int   `json:"height"`
	Breeds []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"breeds"`
}

type rawCatFactsBreedsResponse struct {
	Data []struct {
		Breed   string `json:"breed"`
		Country string `json:"country"`
		Origin  string `json:"origin"`
		Coat    string `json:"coat"`
		Pattern string `json:"pattern"`
	} `json:"data"`
	NextPageURL *string `json:"next_page_url"`
}

type rawCatFact struct {
	Fact string `json:"fact"`
}

// ---------- Helpers de normalización ----------

func strPtr(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func Slugify(text string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(text) {
		switch r {
		case 'á', 'à', 'ä', 'â':
			b.WriteRune('a')
		case 'é', 'è', 'ë', 'ê':
			b.WriteRune('e')
		case 'í', 'ì', 'ï', 'î':
			b.WriteRune('i')
		case 'ó', 'ò', 'ö', 'ô':
			b.WriteRune('o')
		case 'ú', 'ù', 'ü', 'û':
			b.WriteRune('u')
		case 'ñ':
			b.WriteRune('n')
		default:
			if r <= unicode.MaxASCII {
				b.WriteRune(r)
			}
		}
	}
	return strings.Trim(nonAlnumRe.ReplaceAllString(b.String(), "-"), "-")
}

func breedFromCatAPI(raw rawCatAPIBreed) models.Breed {
	var imageURL *string
	if raw.Image != nil && raw.Image.URL != "" {
		u := raw.Image.URL
		imageURL = &u
	} else if raw.ReferenceImageID != "" {
		u := fmt.Sprintf(cdnImageURL, raw.ReferenceImageID)
		imageURL = &u
	}

	var weightKg *string
	if raw.Weight != nil && raw.Weight.Metric != "" {
		w := raw.Weight.Metric
		weightKg = &w
	}

	return models.Breed{
		ID:             raw.ID,
		Name:           raw.Name,
		Origin:         raw.Origin,
		Temperament:    raw.Temperament,
		Description:    raw.Description,
		LifeSpan:       raw.LifeSpan,
		WeightKg:       weightKg,
		WikipediaURL:   raw.WikipediaURL,
		ImageURL:       imageURL,
		AffectionLevel: raw.AffectionLevel,
		EnergyLevel:    raw.EnergyLevel,
		Intelligence:   raw.Intelligence,
		ChildFriendly:  raw.ChildFriendly,
		DogFriendly:    raw.DogFriendly,
	}
}

// ---------- Petición HTTP con traducción de errores ----------

func (s *CatService) getJSON(ctx context.Context, fullURL string, withCatKey bool, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return &CatAPIError{StatusCode: http.StatusBadGateway, Detail: "Error preparando petición externa"}
	}
	if withCatKey && s.catAPIKey != "" {
		req.Header.Set("x-api-key", s.catAPIKey)
	}

	source := req.URL.Host
	resp, err := s.client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return &CatAPIError{StatusCode: http.StatusGatewayTimeout, Detail: source + " tardó demasiado en responder"}
		}
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return &CatAPIError{StatusCode: http.StatusGatewayTimeout, Detail: source + " tardó demasiado en responder"}
		}
		return &CatAPIError{StatusCode: http.StatusServiceUnavailable, Detail: "No se pudo conectar con " + source}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		switch resp.StatusCode {
		case http.StatusBadRequest, http.StatusNotFound:
			return &CatAPIError{StatusCode: http.StatusNotFound, Detail: "Recurso no encontrado en la API externa"}
		case http.StatusUnauthorized, http.StatusForbidden:
			return &CatAPIError{StatusCode: http.StatusBadGateway, Detail: "API key de The Cat API inválida o sin permisos"}
		case http.StatusTooManyRequests:
			return &CatAPIError{StatusCode: http.StatusTooManyRequests, Detail: "Límite de peticiones a la API externa alcanzado"}
		default:
			return &CatAPIError{StatusCode: http.StatusBadGateway, Detail: "Error al consultar " + source}
		}
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return &CatAPIError{StatusCode: http.StatusBadGateway, Detail: "Respuesta inválida de " + source}
	}
	return nil
}

// ---------- Fallback Cat Facts ----------

func (s *CatService) catFactsBreeds(ctx context.Context) ([]models.Breed, error) {
	breeds := make([]models.Breed, 0)
	for page := 1; page <= 5; page++ {
		endpoint := fmt.Sprintf("%s/breeds?limit=100&page=%d", s.factsBaseURL, page)
		var raw rawCatFactsBreedsResponse
		if err := s.getJSON(ctx, endpoint, false, &raw); err != nil {
			return nil, err
		}
		for _, item := range raw.Data {
			name := strings.TrimSpace(item.Breed)
			if name == "" {
				continue
			}
			var desc *string
			if strings.TrimSpace(item.Origin) != "" {
				d := "Tipo de origen: " + strings.TrimSpace(item.Origin) + "."
				desc = &d
			}
			breeds = append(breeds, models.Breed{
				ID:          Slugify(name),
				Name:        name,
				Origin:      strPtr(item.Country),
				Coat:        strPtr(item.Coat),
				Pattern:     strPtr(item.Pattern),
				Description: desc,
			})
		}
		if raw.NextPageURL == nil || *raw.NextPageURL == "" {
			break
		}
	}
	return breeds, nil
}

// ---------- Métodos públicos ----------

func (s *CatService) ListBreeds(ctx context.Context, page, limit int) ([]models.Breed, error) {
	if s.hasAPIKey() {
		endpoint := fmt.Sprintf("%s/breeds?page=%d&limit=%d", s.catBaseURL, page, limit)
		var raw []rawCatAPIBreed
		if err := s.getJSON(ctx, endpoint, true, &raw); err != nil {
			return nil, err
		}
		result := make([]models.Breed, 0, len(raw))
		for _, b := range raw {
			result = append(result, breedFromCatAPI(b))
		}
		return result, nil
	}

	breeds, err := s.catFactsBreeds(ctx)
	if err != nil {
		return nil, err
	}
	start := page * limit
	if start >= len(breeds) {
		return []models.Breed{}, nil
	}
	end := start + limit
	if end > len(breeds) {
		end = len(breeds)
	}
	return breeds[start:end], nil
}

func (s *CatService) SearchBreeds(ctx context.Context, query string) ([]models.Breed, error) {
	if s.hasAPIKey() {
		params := url.Values{}
		params.Set("q", query)
		params.Set("attach_image", "1")
		endpoint := fmt.Sprintf("%s/breeds/search?%s", s.catBaseURL, params.Encode())
		var raw []rawCatAPIBreed
		if err := s.getJSON(ctx, endpoint, true, &raw); err != nil {
			return nil, err
		}
		result := make([]models.Breed, 0, len(raw))
		for _, b := range raw {
			result = append(result, breedFromCatAPI(b))
		}
		return result, nil
	}

	breeds, err := s.catFactsBreeds(ctx)
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(query)
	result := make([]models.Breed, 0)
	for _, b := range breeds {
		origin := ""
		if b.Origin != nil {
			origin = *b.Origin
		}
		if strings.Contains(strings.ToLower(b.Name), q) || strings.Contains(strings.ToLower(origin), q) {
			result = append(result, b)
		}
	}
	return result, nil
}

func (s *CatService) GetBreed(ctx context.Context, breedID string) (*models.Breed, error) {
	if s.hasAPIKey() {
		endpoint := fmt.Sprintf("%s/breeds/%s", s.catBaseURL, url.PathEscape(breedID))
		var raw rawCatAPIBreed
		if err := s.getJSON(ctx, endpoint, true, &raw); err != nil {
			return nil, err
		}
		if raw.ID == "" {
			return nil, &CatAPIError{StatusCode: http.StatusNotFound, Detail: fmt.Sprintf("La raza '%s' no existe", breedID)}
		}
		b := breedFromCatAPI(raw)
		return &b, nil
	}

	breeds, err := s.catFactsBreeds(ctx)
	if err != nil {
		return nil, err
	}
	for _, b := range breeds {
		if b.ID == breedID {
			found := b
			return &found, nil
		}
	}
	return nil, &CatAPIError{StatusCode: http.StatusNotFound, Detail: fmt.Sprintf("La raza '%s' no existe", breedID)}
}

func (s *CatService) GetImages(ctx context.Context, limit int, breedID string) ([]models.CatImage, error) {
	params := url.Values{}
	params.Set("limit", strconv.Itoa(limit))
	if breedID != "" && s.hasAPIKey() {
		params.Set("breed_ids", breedID)
	}
	endpoint := fmt.Sprintf("%s/images/search?%s", s.catBaseURL, params.Encode())
	var raw []rawCatAPIImage
	if err := s.getJSON(ctx, endpoint, true, &raw); err != nil {
		return nil, err
	}
	result := make([]models.CatImage, 0, len(raw))
	for _, img := range raw {
		summaries := make([]models.BreedSummary, 0, len(img.Breeds))
		for _, b := range img.Breeds {
			summaries = append(summaries, models.BreedSummary{ID: b.ID, Name: b.Name})
		}
		result = append(result, models.CatImage{
			ID:     img.ID,
			URL:    img.URL,
			Width:  img.Width,
			Height: img.Height,
			Breeds: summaries,
		})
		if len(result) >= limit {
			break
		}
	}
	return result, nil
}

func (s *CatService) RandomFact(ctx context.Context) (*models.CatFact, error) {
	endpoint := s.factsBaseURL + "/fact"
	var raw rawCatFact
	if err := s.getJSON(ctx, endpoint, false, &raw); err != nil {
		return nil, err
	}
	return &models.CatFact{Fact: raw.Fact}, nil
}
