package service

import (
	"errors"
	"strconv"
	"time"

	"github.com/codinomello/weebie/internal/domain"
)

func ValidateProjectRequest(req *domain.CreateProjectRequest) error {
	if req.Title == "" {
		return errors.New("title is required")
	}
	if req.Details == "" {
		return errors.New("description is required")
	}
	if req.Impact == "" {
		return errors.New("expected impact is required")
	}
	if req.Year == 0 {
		return errors.New("year is required")
	}
	if req.Location == "" {
		return errors.New("location is required")
	}
	if req.TargetAudience == "" {
		return errors.New("target audience is required")
	}
	if req.Methodology == "" {
		return errors.New("methodology is required")
	}
	if req.Course == "" {
		return errors.New("course is required")
	}
	if req.Area == "" {
		return errors.New("focus area is required")
	}
	if req.Complexity == "" {
		return errors.New("complexity level is required")
	}
	if !req.TermsAccepted {
		return errors.New("terms must be accepted")
	}

	currentYear := time.Now().Year()
	if req.Year < 2000 || req.Year > currentYear+5 {
		return errors.New("year must be between 2000 and " + strconv.Itoa(currentYear+5))
	}

	if req.Budget < 0 {
		return errors.New("budget cannot be negative")
	}

	return nil
}
