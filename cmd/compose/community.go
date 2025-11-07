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
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/docker/compose/v2/pkg/api"
	"github.com/docker/compose/v2/pkg/compose"
	"github.com/spf13/cobra"
)

// communityOptions holds the options for the community command

type communityOptions struct {
	port    int
	address string
}

// newCommunityCommand creates a new community command

func communityCommand(p *ProjectOptions, dockerCli command.Cli, backendOptions *BackendOptions) *cobra.Command {
	opts := &communityOptions{}

	cmd := &cobra.Command{
		Use:   "community",
		Short: "Start Compose template community server",
		Long:  "Start a local web server for the Docker Compose template community",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCommunity(cmd.Context(), opts)
		},
	}

	cmd.Flags().IntVarP(&opts.port, "port", "p", 8080, "Port to listen on")
	cmd.Flags().StringVarP(&opts.address, "address", "a", "0.0.0.0", "Address to listen on")

	return cmd
}

// runCommunity starts the community server

func runCommunity(ctx context.Context, opts *communityOptions) error {
	// Create community service
	communityService := compose.NewCommunityService()

	// Setup HTTP routes
	mux := http.NewServeMux()

	// API Routes
	mux.HandleFunc("/api/templates", makeAPIRoute(handleListTemplates(communityService)))
	mux.HandleFunc("/api/templates/", makeAPIRoute(handleTemplateByID(communityService)))
	mux.HandleFunc("/api/templates/upload", makeAPIRoute(handleUploadTemplate(communityService)))
	mux.HandleFunc("/api/templates/rate", makeAPIRoute(handleRateTemplate(communityService)))
	mux.HandleFunc("/api/templates/comment", makeAPIRoute(handleCommentTemplate(communityService)))

	// Static files and templates
	workbenchDir := filepath.Join(os.Getenv("GOPATH"), "src", "github.com", "docker", "compose", "workbench")
	if _, err := os.Stat(workbenchDir); os.IsNotExist(err) {
		// Fallback to local directory
		workbenchDir = "../../workbench"
	}

	// Serve static files
	staticDir := filepath.Join(workbenchDir, "static")
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir))))

	// Serve index.html
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			templatePath := filepath.Join(workbenchDir, "templates", "index.html")
			http.ServeFile(w, r, templatePath)
			return
		}
		http.NotFound(w, r)
	})

	// Start server
	addr := fmt.Sprintf("%s:%d", opts.address, opts.port)
	fmt.Printf("Starting Compose Community Server on http://%s\n", addr)
	fmt.Println("Press Ctrl+C to stop")

	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	// Handle server shutdown
	go func() {
		<-ctx.Done()
		fmt.Println("\nShutting down server...")
		server.Shutdown(context.Background())
	}()

	return server.ListenAndServe()
}

// API route handler type

type apiHandler func(w http.ResponseWriter, r *http.Request) (interface{}, error)

// makeAPIRoute wraps an API handler to handle JSON encoding and errors

func makeAPIRoute(handler apiHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Enable CORS
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// Handle OPTIONS requests
		if r.Method == "OPTIONS" {
			return
		}

		response, err := handler(w, r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Write JSON response
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}

// handleListTemplates handles listing templates

func handleListTemplates(service api.CommunityAPI) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) (interface{}, error) {
		// Parse query parameters
		opts := api.TemplateListOptions{}
		opts.Search = r.URL.Query().Get("search")
		opts.SortBy = r.URL.Query().Get("sort_by")
		opts.SortOrder = r.URL.Query().Get("sort_order")

		return service.ListTemplates(r.Context(), opts)
	}
}

// handleTemplateByID handles getting a template by ID

func handleTemplateByID(service api.CommunityAPI) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) (interface{}, error) {
		id := r.URL.Path[len("/api/templates/"):]
		if id == "" {
			return nil, fmt.Errorf("missing template ID")
		}

		return service.GetTemplate(r.Context(), id)
	}
}

// handleUploadTemplate handles uploading a template

func handleUploadTemplate(service api.CommunityAPI) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) (interface{}, error) {
		if r.Method != "POST" {
			return nil, fmt.Errorf("method not allowed")
		}

		var opts api.TemplateUploadOptions
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		defer r.Body.Close()

		if err := json.Unmarshal(body, &opts); err != nil {
			return nil, err
		}

		return service.UploadTemplate(r.Context(), opts)
	}
}

// handleRateTemplate handles rating a template

func handleRateTemplate(service api.CommunityAPI) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) (interface{}, error) {
		if r.Method != "POST" {
			return nil, fmt.Errorf("method not allowed")
		}

		var opts api.TemplateRatingOptions
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		defer r.Body.Close()

		if err := json.Unmarshal(body, &opts); err != nil {
			return nil, err
		}

		return nil, service.RateTemplate(r.Context(), opts)
	}
}

// handleCommentTemplate handles commenting on a template

func handleCommentTemplate(service api.CommunityAPI) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) (interface{}, error) {
		if r.Method != "POST" {
			return nil, fmt.Errorf("method not allowed")
		}

		var opts api.TemplateCommentOptions
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		defer r.Body.Close()

		if err := json.Unmarshal(body, &opts); err != nil {
			return nil, err
		}

		return nil, service.CommentTemplate(r.Context(), opts)
	}
}
