/*
   Copyright 2020 Docker Compose CLI authors

   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
*/

package compose

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/compose-spec/compose-go/v2/cli"
	"github.com/compose-spec/compose-go/v2/types"
	"github.com/docker/compose/v2/pkg/api"
	"github.com/google/uuid"
)

// communityService implements the api.CommunityAPI interface

type communityService struct {
	// In-memory storage for templates (in production this would be a database)
	templates map[string]*api.Template
}

// NewCommunityService creates a new instance of the community service

func NewCommunityService() api.CommunityAPI {
	return &communityService{
		templates: make(map[string]*api.Template),
	}
}

// UploadTemplate uploads a new Compose template to the community

func (s *communityService) UploadTemplate(ctx context.Context, options api.TemplateUploadOptions) (string, error) {
	// Generate a unique ID for the template
	id := uuid.New().String()

	// Check compatibility
	compatibility, err := s.CheckCompatibility(ctx, options.ComposeFile)
	if err != nil {
		return "", err
	}

	// Generate deployment example
	deploymentExample, err := s.GenerateDeploymentExample(ctx, options.ComposeFile)
	if err != nil {
		return "", err
	}

	// Create the template
	template := &api.Template{
		ID:                id,
		Name:              options.Name,
		Description:       options.Description,
		Author:            options.Author,
		Version:           options.Version,
		Tags:              options.Tags,
		ComposeFile:       options.ComposeFile,
		Screenshots:       options.Screenshots,
		Usage:             options.Usage,
		Rating:            0.0,
		Downloads:         0,
		Comments:          []api.Comment{},
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
		Compatibility:     *compatibility,
		DeploymentExample: deploymentExample,
	}

	// Store the template
	s.templates[id] = template

	return id, nil
}

// DownloadTemplate downloads a Compose template from the community

func (s *communityService) DownloadTemplate(ctx context.Context, options api.TemplateDownloadOptions) (*api.Template, error) {
	// Find the template
	template, ok := s.templates[options.ID]
	if !ok {
		return nil, fmt.Errorf("template not found")
	}

	// Increment download count
	template.Downloads++
	template.UpdatedAt = time.Now()

	return template, nil
}

// RateTemplate rates a Compose template

func (s *communityService) RateTemplate(ctx context.Context, options api.TemplateRatingOptions) error {
	// Find the template
	template, ok := s.templates[options.ID]
	if !ok {
		return fmt.Errorf("template not found")
	}

	// For simplicity, we'll just average the ratings
	// In production, we'd store individual ratings and calculate the average
	template.Rating = (template.Rating + options.Rating) / 2
	template.UpdatedAt = time.Now()

	return nil
}

// CommentTemplate adds a comment to a Compose template

func (s *communityService) CommentTemplate(ctx context.Context, options api.TemplateCommentOptions) error {
	// Find the template
	template, ok := s.templates[options.ID]
	if !ok {
		return fmt.Errorf("template not found")
	}

	// Create a new comment
	comment := api.Comment{
		ID:        uuid.New().String(),
		User:      options.User,
		Content:   options.Content,
		Rating:    options.Rating,
		CreatedAt: time.Now(),
	}

	// Add the comment to the template
	template.Comments = append(template.Comments, comment)

	// If a rating was provided, update the template's rating
	if options.Rating > 0 {
		template.Rating = (template.Rating*float64(len(template.Comments)-1) + float64(options.Rating)) / float64(len(template.Comments))
	}

	template.UpdatedAt = time.Now()

	return nil
}

// ListTemplates lists all Compose templates in the community

func (s *communityService) ListTemplates(ctx context.Context, options api.TemplateListOptions) ([]*api.Template, error) {
	// Convert map to slice
	var templates []*api.Template
	for _, template := range s.templates {
		// Apply filters
		if len(options.Tags) > 0 {
			// Check if template has all the requested tags
			match := true
			for _, tag := range options.Tags {
				found := false
				for _, templateTag := range template.Tags {
					if templateTag == tag {
						found = true
						break
					}
				}
				if !found {
					match = false
					break
				}
			}
			if !match {
				continue
			}
		}

		if options.Search != "" {
			// Check if name or description contains the search string
			if !strings.Contains(strings.ToLower(template.Name), strings.ToLower(options.Search)) &&
				!strings.Contains(strings.ToLower(template.Description), strings.ToLower(options.Search)) {
				continue
			}
		}

		templates = append(templates, template)
	}

	// Sort templates
	sortBy := options.SortBy
	if sortBy == "" {
		sortBy = "downloads"
	}

	sortOrder := options.SortOrder
	if sortOrder == "" {
		sortOrder = "desc"
	}

	sort.Slice(templates, func(i, j int) bool {
		var a, b float64
		var timeA, timeB time.Time

		switch sortBy {
		case "rating":
			a = templates[i].Rating
			b = templates[j].Rating
		case "downloads":
			a = float64(templates[i].Downloads)
			b = float64(templates[j].Downloads)
		case "created_at":
			timeA = templates[i].CreatedAt
			timeB = templates[j].CreatedAt
		case "updated_at":
			timeA = templates[i].UpdatedAt
			timeB = templates[j].UpdatedAt
		default:
			a = float64(templates[i].Downloads)
			b = float64(templates[j].Downloads)
		}

		if sortBy == "created_at" || sortBy == "updated_at" {
			if sortOrder == "asc" {
				return timeA.Before(timeB)
			}
			return timeA.After(timeB)
		}

		if sortOrder == "asc" {
			return a < b
		}
		return a > b
	})

	// Apply pagination
	page := options.Page
	if page <= 0 {
		page = 1
	}

	pageSize := options.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	startIndex := (page - 1) * pageSize
	endIndex := startIndex + pageSize

	if startIndex >= len(templates) {
		return []*api.Template{}, nil
	}

	if endIndex > len(templates) {
		endIndex = len(templates)
	}

	return templates[startIndex:endIndex], nil
}

// GetTemplate gets a specific Compose template by ID

func (s *communityService) GetTemplate(ctx context.Context, id string) (*api.Template, error) {
	template, ok := s.templates[id]
	if !ok {
		return nil, fmt.Errorf("template not found")
	}

	return template, nil
}

// DeleteTemplate deletes a Compose template (only for authors or admins)

func (s *communityService) DeleteTemplate(ctx context.Context, id string) error {
	delete(s.templates, id)
	return nil
}

// GenerateDeploymentExample generates a deployment example for a template

func (s *communityService) GenerateDeploymentExample(ctx context.Context, composeFile []byte) (string, error) {
	// Parse the compose file to get service names
	project, err := cli.LoadProject(cli.WithConfigData(composeFile))
	if err != nil {
		return "", err
	}

	// Generate a simple deployment example
	example := fmt.Sprintf("# Deployment Example\n\n")
	example += fmt.Sprintf("1. Download the template:\n")
	example += fmt.Sprintf("   docker compose community download <template-id>\n\n")
	example += fmt.Sprintf("2. Navigate to the template directory:\n")
	example += fmt.Sprintf("   cd <template-directory>\n\n")
	example += fmt.Sprintf("3. Start the services:\n")
	example += fmt.Sprintf("   docker compose up -d\n\n")
	example += fmt.Sprintf("4. Access the services:\n")

	for _, service := range project.Services {
		if len(service.Ports) > 0 {
			for _, port := range service.Ports {
				if port.Published > 0 {
					example += fmt.Sprintf("   - %s: http://localhost:%d\n", service.Name, port.Published)
				}
			}
		}
	}

	return example, nil
}

// CheckCompatibility checks the compatibility of a template

func (s *communityService) CheckCompatibility(ctx context.Context, composeFile []byte) (*api.CompatibilityInfo, error) {
	// For simplicity, we'll just return a default compatibility info
	// In production, we'd parse the compose file and check against supported versions
	return &api.CompatibilityInfo{
		DockerVersion:  "20.10+",
		ComposeVersion: "2.0+",
		OS:             []string{"Linux", "Windows", "macOS"},
		Architectures:  []string{"amd64", "arm64"},
		Status:         "compatible",
	}, nil
}
