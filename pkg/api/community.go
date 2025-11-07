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

package api

import (
	"context"
	"time"

	"github.com/compose-spec/compose-go/v2/types"
)

// Template represents a Compose configuration template in the community

type Template struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Author      string            `json:"author"`
	Version     string            `json:"version"`
	Tags        []string          `json:"tags"`
	ComposeFile []byte            `json:"compose_file"`
	Screenshots []string          `json:"screenshots"`
	Usage       string            `json:"usage"`
	Rating      float64           `json:"rating"`
	Downloads   int               `json:"downloads"`
	Comments    []Comment         `json:"comments"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Compatibility CompatibilityInfo `json:"compatibility"`
	DeploymentExample string        `json:"deployment_example"`
}

// Comment represents a comment on a template

type Comment struct {
	ID        string    `json:"id"`
	User      string    `json:"user"`
	Content   string    `json:"content"`
	Rating    int       `json:"rating"`
	CreatedAt time.Time `json:"created_at"`
}

// CompatibilityInfo represents compatibility information for a template

type CompatibilityInfo struct {
	DockerVersion  string   `json:"docker_version"`
	ComposeVersion string   `json:"compose_version"`
	OS             []string `json:"os"`
	Architectures  []string `json:"architectures"`
	Status         string   `json:"status"` // compatible, partially compatible, incompatible
}

// TemplateUploadOptions represents options for uploading a template

type TemplateUploadOptions struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Author      string   `json:"author"`
	Version     string   `json:"version"`
	Tags        []string `json:"tags"`
	ComposeFile []byte   `json:"compose_file"`
	Screenshots []string `json:"screenshots"`
	Usage       string   `json:"usage"`
}

// TemplateDownloadOptions represents options for downloading a template

type TemplateDownloadOptions struct {
	ID     string `json:"id"`
	Version string `json:"version,omitempty"`
}

// TemplateRatingOptions represents options for rating a template

type TemplateRatingOptions struct {
	ID     string  `json:"id"`
	Rating float64 `json:"rating"`
	User   string  `json:"user"`
}

// TemplateCommentOptions represents options for commenting on a template

type TemplateCommentOptions struct {
	ID      string `json:"id"`
	User    string `json:"user"`
	Content string `json:"content"`
	Rating  int    `json:"rating,omitempty"`
}

// TemplateListOptions represents options for listing templates

type TemplateListOptions struct {
	Tags       []string `json:"tags,omitempty"`
	Search     string   `json:"search,omitempty"`
	SortBy     string   `json:"sort_by,omitempty"` // rating, downloads, created_at, updated_at
	SortOrder  string   `json:"sort_order,omitempty"` // asc, desc
	Page       int      `json:"page,omitempty"`
	PageSize   int      `json:"page_size,omitempty"`
}

// CommunityAPI defines the API for the Compose template community

type CommunityAPI interface {
	// UploadTemplate uploads a new Compose template to the community
	UploadTemplate(ctx context.Context, options TemplateUploadOptions) (string, error)

	// DownloadTemplate downloads a Compose template from the community
	DownloadTemplate(ctx context.Context, options TemplateDownloadOptions) (*Template, error)

	// RateTemplate rates a Compose template
	RateTemplate(ctx context.Context, options TemplateRatingOptions) error

	// CommentTemplate adds a comment to a Compose template
	CommentTemplate(ctx context.Context, options TemplateCommentOptions) error

	// ListTemplates lists all Compose templates in the community
	ListTemplates(ctx context.Context, options TemplateListOptions) ([]*Template, error)

	// GetTemplate gets a specific Compose template by ID
	GetTemplate(ctx context.Context, id string) (*Template, error)

	// DeleteTemplate deletes a Compose template (only for authors or admins)
	DeleteTemplate(ctx context.Context, id string) error

	// GenerateDeploymentExample generates a deployment example for a template
	GenerateDeploymentExample(ctx context.Context, composeFile []byte) (string, error)

	// CheckCompatibility checks the compatibility of a template
	CheckCompatibility(ctx context.Context, composeFile []byte) (*CompatibilityInfo, error)
}
