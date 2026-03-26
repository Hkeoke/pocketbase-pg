package apis

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/router"
)

// bindHooksApi registers the hooks management API endpoints.
func bindHooksApi(app core.App, rg *router.RouterGroup[*core.RequestEvent]) {
	group := rg.Group("/hooks")

	group.GET("", hooksList).Bind(RequireSuperuserAuth())
	group.GET("/types", hooksTypes).Bind(RequireSuperuserAuth())
	group.GET("/{name}", hooksView).Bind(RequireSuperuserAuth())
	group.POST("", hooksCreate).Bind(RequireSuperuserAuth())
	group.PATCH("/{name}", hooksUpdate).Bind(RequireSuperuserAuth())
	group.DELETE("/{name}", hooksDelete).Bind(RequireSuperuserAuth())
}

// hooksList returns a list of all hook files in pb_hooks directory.
func hooksList(e *core.RequestEvent) error {
	hooksDir := filepath.Join(e.App.DataDir(), "..", "pb_hooks")

	// ensure directory exists
	if _, err := os.Stat(hooksDir); os.IsNotExist(err) {
		return e.JSON(200, []map[string]any{})
	}

	entries, err := os.ReadDir(hooksDir)
	if err != nil {
		return e.InternalServerError("Failed to read hooks directory", err)
	}

	hooks := make([]map[string]any, 0)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".pb.js") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		// Format the date as "yyyy-MM-dd HH:mm:ss" which CommonHelper.getDateTime() can parse
		modTime := info.ModTime().Format("2006-01-02 15:04:05")

		hooks = append(hooks, map[string]any{
			"name":     entry.Name(),
			"size":     info.Size(),
			"modified": modTime,
		})
	}

	return e.JSON(200, hooks)
}

// hooksView returns the content of a specific hook file.
func hooksView(e *core.RequestEvent) error {
	name := e.Request.PathValue("name")
	if name == "" {
		return e.BadRequestError("Missing hook name", nil)
	}

	// sanitize filename to prevent directory traversal
	name = filepath.Base(name)
	if !strings.HasSuffix(name, ".pb.js") {
		name += ".pb.js"
	}

	hooksDir := filepath.Join(e.App.DataDir(), "..", "pb_hooks")
	filePath := filepath.Join(hooksDir, name)

	// verify the path is within pb_hooks directory
	cleanPath := filepath.Clean(filePath)
	if !strings.HasPrefix(cleanPath, filepath.Clean(hooksDir)) {
		return e.BadRequestError("Invalid hook name", nil)
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return e.NotFoundError("Hook file not found", err)
		}
		return e.InternalServerError("Failed to read hook file", err)
	}

	return e.JSON(200, map[string]any{
		"name":    name,
		"content": string(content),
	})
}

// hooksCreate creates a new hook file.
func hooksCreate(e *core.RequestEvent) error {
	data := struct {
		Name    string `json:"name"`
		Content string `json:"content"`
	}{}

	if err := e.BindBody(&data); err != nil {
		return e.BadRequestError("Invalid request body", err)
	}

	if data.Name == "" {
		return e.BadRequestError("Hook name is required", nil)
	}

	// sanitize filename
	data.Name = filepath.Base(data.Name)
	if !strings.HasSuffix(data.Name, ".pb.js") {
		data.Name += ".pb.js"
	}

	hooksDir := filepath.Join(e.App.DataDir(), "..", "pb_hooks")
	filePath := filepath.Join(hooksDir, data.Name)

	// verify the path is within pb_hooks directory
	cleanPath := filepath.Clean(filePath)
	if !strings.HasPrefix(cleanPath, filepath.Clean(hooksDir)) {
		return e.BadRequestError("Invalid hook name", nil)
	}

	// ensure directory exists
	if err := os.MkdirAll(hooksDir, 0755); err != nil {
		return e.InternalServerError("Failed to create hooks directory", err)
	}

	// check if file already exists
	if _, err := os.Stat(filePath); err == nil {
		return e.BadRequestError("Hook file already exists", nil)
	}

	// write file
	if err := os.WriteFile(filePath, []byte(data.Content), 0644); err != nil {
		return e.InternalServerError("Failed to create hook file", err)
	}

	return e.JSON(200, map[string]any{
		"name":    data.Name,
		"content": data.Content,
	})
}

// hooksUpdate updates an existing hook file.
func hooksUpdate(e *core.RequestEvent) error {
	name := e.Request.PathValue("name")
	if name == "" {
		return e.BadRequestError("Missing hook name", nil)
	}

	data := struct {
		Content string `json:"content"`
	}{}

	if err := e.BindBody(&data); err != nil {
		return e.BadRequestError("Invalid request body", err)
	}

	// sanitize filename
	name = filepath.Base(name)
	if !strings.HasSuffix(name, ".pb.js") {
		name += ".pb.js"
	}

	hooksDir := filepath.Join(e.App.DataDir(), "..", "pb_hooks")
	filePath := filepath.Join(hooksDir, name)

	// verify the path is within pb_hooks directory
	cleanPath := filepath.Clean(filePath)
	if !strings.HasPrefix(cleanPath, filepath.Clean(hooksDir)) {
		return e.BadRequestError("Invalid hook name", nil)
	}

	// check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return e.NotFoundError("Hook file not found", err)
	}

	// write file
	if err := os.WriteFile(filePath, []byte(data.Content), 0644); err != nil {
		return e.InternalServerError("Failed to update hook file", err)
	}

	return e.JSON(200, map[string]any{
		"name":    name,
		"content": data.Content,
	})
}

// hooksTypes returns the TypeScript definitions for IntelliSense.
func hooksTypes(e *core.RequestEvent) error {
	typesPath := filepath.Join(e.App.DataDir(), "types.d.ts")

	content, err := os.ReadFile(typesPath)
	if err != nil {
		if os.IsNotExist(err) {
			return e.NotFoundError("Types file not found", err)
		}
		return e.InternalServerError("Failed to read types file", err)
	}

	return e.JSON(200, map[string]any{
		"content": string(content),
	})
}

// hooksDelete deletes a hook file.
func hooksDelete(e *core.RequestEvent) error {
	name := e.Request.PathValue("name")
	if name == "" {
		return e.BadRequestError("Missing hook name", nil)
	}

	// sanitize filename
	name = filepath.Base(name)
	if !strings.HasSuffix(name, ".pb.js") {
		name += ".pb.js"
	}

	hooksDir := filepath.Join(e.App.DataDir(), "..", "pb_hooks")
	filePath := filepath.Join(hooksDir, name)

	// verify the path is within pb_hooks directory
	cleanPath := filepath.Clean(filePath)
	if !strings.HasPrefix(cleanPath, filepath.Clean(hooksDir)) {
		return e.BadRequestError("Invalid hook name", nil)
	}

	// check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return e.NotFoundError("Hook file not found", err)
	}

	// delete file
	if err := os.Remove(filePath); err != nil {
		return e.InternalServerError("Failed to delete hook file", err)
	}

	return e.NoContent(204)
}
