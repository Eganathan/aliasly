package webui

import (
	"encoding/json"
	"io"
	"net/http"
	"os"

	"aliasly/internal/config"
	"go.yaml.in/yaml/v3"
)

// APIResponse is a standard response format for our API.
// All API responses follow this structure for consistency.
type APIResponse struct {
	// Success indicates whether the operation succeeded
	Success bool `json:"success"`

	// Data contains the response data (if successful)
	Data interface{} `json:"data,omitempty"`

	// Error contains the error message (if failed)
	Error string `json:"error,omitempty"`
}

// handleListAliases handles GET /api/aliases
// It returns a list of all configured aliases as JSON.
func handleListAliases(w http.ResponseWriter, r *http.Request) {
	// Get the aliases of the chosen set
	aliases, err := config.ReadSet(r.URL.Query().Get("profile"))
	if err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Send success response with aliases
	sendJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    aliases,
	})
}

// handleCreateAlias handles POST /api/aliases
// It creates a new alias from the JSON request body.
func handleCreateAlias(w http.ResponseWriter, r *http.Request) {
	// Parse the request body as JSON
	var newAlias config.Alias
	if err := json.NewDecoder(r.Body).Decode(&newAlias); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	// Validate required fields
	if newAlias.Name == "" {
		sendError(w, http.StatusBadRequest, "Alias name is required")
		return
	}
	if newAlias.Command == "" {
		sendError(w, http.StatusBadRequest, "Command is required")
		return
	}

	// Check if alias already exists
	set := r.URL.Query().Get("profile")
	if _, exists := config.FindIn(set, newAlias.Name); exists {
		sendError(w, http.StatusConflict, "Alias '"+newAlias.Name+"' already exists")
		return
	}

	// Add the alias
	if err := config.AddTo(set, newAlias); err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Return the created alias
	sendJSON(w, http.StatusCreated, APIResponse{
		Success: true,
		Data:    newAlias,
	})
}

// handleUpdateAlias handles PUT /api/aliases/{name}
// It updates an existing alias with the JSON request body.
func handleUpdateAlias(w http.ResponseWriter, r *http.Request) {
	// Get the alias name from the URL path
	// In Go 1.22+, we can use PathValue to get path parameters
	aliasName := r.PathValue("name")
	if aliasName == "" {
		sendError(w, http.StatusBadRequest, "Alias name is required in URL")
		return
	}

	// Check if alias exists
	set := r.URL.Query().Get("profile")
	if _, exists := config.FindIn(set, aliasName); !exists {
		sendError(w, http.StatusNotFound, "Alias '"+aliasName+"' not found")
		return
	}

	// Parse the request body
	var updatedAlias config.Alias
	if err := json.NewDecoder(r.Body).Decode(&updatedAlias); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	// Ensure the name matches the URL
	updatedAlias.Name = aliasName

	// Validate required fields
	if updatedAlias.Command == "" {
		sendError(w, http.StatusBadRequest, "Command is required")
		return
	}

	// The form has no "raw" field, so keep what the alias already had
	if old, ok := config.FindIn(set, aliasName); ok {
		raw := make(map[string]bool)
		for _, p := range old.Params {
			raw[p.Name] = p.Raw
		}
		for i, p := range updatedAlias.Params {
			updatedAlias.Params[i].Raw = p.Raw || raw[p.Name]
		}
	}

	// Update the alias
	if err := config.UpdateIn(set, updatedAlias); err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Return the updated alias
	sendJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    updatedAlias,
	})
}

// handleDeleteAlias handles DELETE /api/aliases/{name}
// It deletes an existing alias.
func handleDeleteAlias(w http.ResponseWriter, r *http.Request) {
	// Get the alias name from the URL path
	aliasName := r.PathValue("name")
	if aliasName == "" {
		sendError(w, http.StatusBadRequest, "Alias name is required in URL")
		return
	}

	// Check if alias exists
	set := r.URL.Query().Get("profile")
	if _, exists := config.FindIn(set, aliasName); !exists {
		sendError(w, http.StatusNotFound, "Alias '"+aliasName+"' not found")
		return
	}

	// Delete the alias
	if err := config.RemoveFrom(set, aliasName); err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Return success
	sendJSON(w, http.StatusOK, APIResponse{
		Success: true,
	})
}

// sendJSON sends a JSON response with the given status code.
// This is a helper function to avoid repeating JSON encoding code.
func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	// Set the content type header before writing the response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	// Encode the data as JSON and write to the response
	// json.NewEncoder writes directly to the http.ResponseWriter
	if err := json.NewEncoder(w).Encode(data); err != nil {
		// If encoding fails, log it (in production, use proper logging)
		// We can't change the status code at this point
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// sendError sends an error response with the given status code and message.
func sendError(w http.ResponseWriter, status int, message string) {
	sendJSON(w, status, APIResponse{
		Success: false,
		Error:   message,
	})
}

// handleExportConfig handles GET /api/config/export
// It returns the full config file as YAML for download.
func handleExportConfig(w http.ResponseWriter, r *http.Request) {
	set := r.URL.Query().Get("profile")
	if set != "" && !config.ProfileExists(set) {
		sendError(w, http.StatusNotFound, "Profile not found")
		return
	}
	configPath := config.SetPath(set)

	data, err := os.ReadFile(configPath)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to read config: "+err.Error())
		return
	}

	// Set headers for file download
	w.Header().Set("Content-Type", "application/x-yaml")
	w.Header().Set("Content-Disposition", "attachment; filename=aliasly-config.yaml")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

// ImportResult contains the result of an import operation.
type ImportResult struct {
	Added    int      `json:"added"`
	Skipped  int      `json:"skipped"`
	Aliases  []config.Alias `json:"aliases"`
}

// handleImportConfig handles POST /api/config/import
// It accepts a YAML file and merges new aliases with existing ones.
// Existing aliases with the same name are skipped (not replaced).
func handleImportConfig(w http.ResponseWriter, r *http.Request) {
	// Limit upload size to 1MB
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	// Parse multipart form
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		sendError(w, http.StatusBadRequest, "Failed to parse form: "+err.Error())
		return
	}

	// Get the uploaded file
	file, _, err := r.FormFile("config")
	if err != nil {
		sendError(w, http.StatusBadRequest, "No file uploaded: "+err.Error())
		return
	}
	defer file.Close()

	// Read file content
	data, err := io.ReadAll(file)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to read file: "+err.Error())
		return
	}

	// Validate YAML structure
	var importedConfig config.Config
	if err := yaml.Unmarshal(data, &importedConfig); err != nil {
		sendError(w, http.StatusBadRequest, "Invalid YAML format: "+err.Error())
		return
	}

	// Get current aliases to check for duplicates
	set := r.URL.Query().Get("profile")
	currentAliases, err := config.ReadSet(set)
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Failed to load current config: "+err.Error())
		return
	}

	// Build map of existing alias names
	existing := make(map[string]bool)
	for _, a := range currentAliases {
		existing[a.Name] = true
	}

	// Merge: add only new aliases
	added := 0
	skipped := 0
	for _, a := range importedConfig.Aliases {
		if existing[a.Name] {
			skipped++
			continue
		}
		if err := config.AddTo(set, a); err != nil {
			// Skip on error but continue with others
			skipped++
			continue
		}
		added++
	}

	// Get updated aliases
	allAliases, _ := config.ReadSet(set)

	sendJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data: ImportResult{
			Added:   added,
			Skipped: skipped,
			Aliases: allAliases,
		},
	})
}

// handleListProfiles handles GET /api/profiles
func handleListProfiles(w http.ResponseWriter, r *http.Request) {
	names, err := config.ListProfiles()
	if err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	sendJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    map[string]interface{}{"profiles": names, "active": config.ActiveProfile()},
	})
}

// profileRequest is the body of the profile actions.
type profileRequest struct {
	Name string `json:"name"`
}

// handleProfileAction reads a profile name and applies one action to it.
func handleProfileAction(action func(name string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body profileRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
			return
		}
		if err := action(body.Name); err != nil {
			sendError(w, http.StatusBadRequest, err.Error())
			return
		}
		sendJSON(w, http.StatusOK, APIResponse{Success: true})
	}
}
