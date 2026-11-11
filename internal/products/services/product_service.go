package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/catalog/models"
	productmodels "github.com/samuel-lynz/SEEKBACKEND/internal/products/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/products/repositories"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ProductService struct {
	repo *repositories.ProductRepository
}

func NewProductService(repo *repositories.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) EnsureSearchIndexes(ctx context.Context) error {
	return s.repo.EnsureSearchIndexes(ctx)
}

type SearchParams struct {
	Query    string
	Category string
	SortBy   string
	Limit    int
	MinPrice *int64
	MaxPrice *int64
	Cursor   string
}

type SearchResponse struct {
	Data        []models.Product `json:"data"`
	NextCursor  string           `json:"next_cursor"`
	HasNextPage bool             `json:"has_next_page"`
}

func (s *ProductService) SearchProducts(ctx context.Context, params SearchParams) (SearchResponse, error) {
	if params.SortBy == "" {
		params.SortBy = "newest"
	}
	if params.SortBy != "newest" && params.SortBy != "price_asc" && params.SortBy != "price_desc" {
		return SearchResponse{}, errors.New("sort must be newest, price_asc, or price_desc")
	}
	if len(params.Query) > 200 || len(params.Category) > 100 {
		return SearchResponse{}, errors.New("search query or category is too long")
	}
	if params.Limit < 1 || params.Limit > 100 {
		params.Limit = 20
	}

	filter := bson.M{"status": "active"}
	if params.Category != "" {
		filter["category"] = params.Category
	}

	priceFilter := bson.M{}
	if params.MinPrice != nil {
		if *params.MinPrice < 0 {
			return SearchResponse{}, errors.New("min_price must be a non-negative integer")
		}
		priceFilter["$gte"] = *params.MinPrice
	}
	if params.MaxPrice != nil {
		if *params.MaxPrice < 0 {
			return SearchResponse{}, errors.New("max_price must be a non-negative integer")
		}
		priceFilter["$lte"] = *params.MaxPrice
	}
	if minPrice, hasMin := priceFilter["$gte"].(int64); hasMin {
		if maxPrice, hasMax := priceFilter["$lte"].(int64); hasMax && minPrice > maxPrice {
			return SearchResponse{}, errors.New("min_price cannot exceed max_price")
		}
	}
	if len(priceFilter) > 0 {
		filter["price_minor"] = priceFilter
	}

	if params.Query != "" {
		filter["$text"] = bson.M{"$search": params.Query}
	}

	if params.Cursor != "" {
		decodedCursor, err := decodeSearchCursor(params.Cursor, params.SortBy)
		if err != nil {
			return SearchResponse{}, errors.New("cursor is invalid or does not match the selected sort")
		}
		filter["$or"] = cursorFilter(decodedCursor)
	}

	findOpts := options.Find().SetLimit(int64(params.Limit + 1))
	switch params.SortBy {
	case "price_asc":
		findOpts.SetSort(bson.D{{Key: "price_minor", Value: 1}, {Key: "_id", Value: 1}})
	case "price_desc":
		findOpts.SetSort(bson.D{{Key: "price_minor", Value: -1}, {Key: "_id", Value: 1}})
	default:
		findOpts.SetSort(bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: 1}})
	}

	results, err := s.repo.SearchProducts(ctx, filter, findOpts)
	if err != nil {
		return SearchResponse{}, err
	}

	hasNextPage := len(results) > params.Limit
	if hasNextPage {
		results = results[:params.Limit]
	}

	products := make([]models.Product, 0, len(results))
	for _, result := range results {
		products = append(products, result.Product)
	}

	nextCursor := ""
	if hasNextPage && len(results) > 0 {
		last := results[len(results)-1]
		payload := productmodels.SearchCursor{Sort: params.SortBy, ID: last.MongoID.Hex()}
		if params.SortBy == "newest" {
			payload.CreatedAt = last.Product.CreatedAt.UnixMilli()
		} else {
			payload.PriceMinor = last.Product.PriceMinor
		}
		nextCursor, err = encodeSearchCursor(payload)
		if err != nil {
			return SearchResponse{}, errors.New("failed to create pagination cursor")
		}
	}

	return SearchResponse{
		Data:        products,
		NextCursor:  nextCursor,
		HasNextPage: hasNextPage,
	}, nil
}

func cursorFilter(cursor productmodels.SearchCursor) bson.A {
	objectID, _ := primitive.ObjectIDFromHex(cursor.ID)
	field := "created_at"
	operator := "$lt"
	value := any(time.UnixMilli(cursor.CreatedAt).UTC())
	if cursor.Sort == "price_asc" || cursor.Sort == "price_desc" {
		field = "price_minor"
		value = cursor.PriceMinor
		if cursor.Sort == "price_asc" {
			operator = "$gt"
		}
	}
	return bson.A{
		bson.M{field: bson.M{operator: value}},
		bson.M{field: value, "_id": bson.M{"$gt": objectID}},
	}
}

func encodeSearchCursor(cursor productmodels.SearchCursor) (string, error) {
	data, err := json.Marshal(cursor)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

func decodeSearchCursor(encoded string, expectedSort string) (productmodels.SearchCursor, error) {
	data, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return productmodels.SearchCursor{}, err
	}
	var cursor productmodels.SearchCursor
	if err := json.Unmarshal(data, &cursor); err != nil {
		return productmodels.SearchCursor{}, err
	}
	if cursor.Sort != expectedSort {
		return productmodels.SearchCursor{}, fmt.Errorf("cursor sort mismatch")
	}
	if _, err := primitive.ObjectIDFromHex(cursor.ID); err != nil {
		return productmodels.SearchCursor{}, fmt.Errorf("invalid cursor ID")
	}
	return cursor, nil
}
