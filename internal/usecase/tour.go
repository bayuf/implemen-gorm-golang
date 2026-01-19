package usecase

import (
	"context"
	"fmt"
	"math"
	"session-28/internal/data/repository"
	"session-28/internal/dto"
)

type TourService interface {
	GetListTours(ctx context.Context, req dto.TourFilterRequest) ([]dto.TourResponse, dto.Pagination, error)
	GetTourDetailById(ctx context.Context, id int) (*dto.TourDetailResponse, error)
}

type tourService struct {
	repo repository.Repository
}

func NewTourService(repo repository.Repository) TourService {
	return &tourService{repo}
}

func (s *tourService) GetListTours(ctx context.Context, req dto.TourFilterRequest) ([]dto.TourResponse, dto.Pagination, error) {
	// Set default limit jika kosong
	if req.Page == 0 {
		req.Page = 1
	}
	if req.Limit == 0 {
		req.Limit = 5
	}

	// 1. Panggil Repository
	tours, total, err := s.repo.TourRepo.FindAll(ctx, req)
	if err != nil {
		return nil, dto.Pagination{}, err
	}

	var tourResponses []dto.TourResponse

	for _, t := range tours {
		var sumRating int
		for _, r := range t.Reviews {
			sumRating += r.Rating
		}
		avgRating := 0.0
		if len(t.Reviews) > 0 {
			avgRating = float64(sumRating) / float64(len(t.Reviews))
			avgRating = math.Round(avgRating*10) / 10
		}

		imgUrl := ""
		if len(t.Images) > 0 {
			imgUrl = t.Images[0].ImageURL
		}
		remaining := 0
		if len(t.Schedules) > 0 {
			remaining = t.Schedules[0].Quota - t.Schedules[0].BookedCount
		}

		res := dto.TourResponse{
			ID:            t.ID,
			Name:          t.Name,
			Location:      t.Location.City + ", " + t.Location.Country,
			ImageURL:      imgUrl,
			Price:         t.BasePrice,
			Duration:      t.DurationDay,
			Rating:        avgRating,
			ReviewCount:   len(t.Reviews),
			RemainingSeat: remaining,
		}
		tourResponses = append(tourResponses, res)
	}

	totalPages := int(math.Ceil(float64(total) / float64(req.Limit)))

	pagination := dto.Pagination{
		CurrentPage:  req.Page,
		Limit:        req.Limit,
		TotalPages:   totalPages,
		TotalRecords: total,
	}

	return tourResponses, pagination, nil
}

func (s *tourService) GetTourDetailById(ctx context.Context, id int) (*dto.TourDetailResponse, error) {
	tour, err := s.repo.TourRepo.GetTourDetailById(ctx, id)
	if err != nil {
		return nil, err
	}

	var sumRating int
	for _, r := range tour.Reviews {
		sumRating += r.Rating
	}
	avgRating := 0.0
	if len(tour.Reviews) > 0 {
		avgRating = float64(sumRating) / float64(len(tour.Reviews))
		avgRating = math.Round(avgRating*10) / 10
	}

	return &dto.TourDetailResponse{
		ID:            tour.ID,
		Name:          tour.Name,
		Description:   tour.Description,
		Location:      fmt.Sprintf("%s, %s", tour.Location.City, tour.Location.Country),
		ImageURL:      tour.Images[0].ImageURL,
		Price:         tour.BasePrice,
		DepartureTime: tour.Schedules[0].StartDate.Format("2006-01-02"),
		ReturnTime:    tour.Schedules[0].EndDate.Format("2006-01-02"),
		Rating:        avgRating,
		ReviewCount:   len(tour.Reviews),
	}, nil
}
