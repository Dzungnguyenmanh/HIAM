package main

import (
        "encoding/json"
        "html/template"
        "log"
        "net/http"
        "time"
)

// TemplateData holds data to be passed to templates
type TemplateData struct {
        Now time.Time
}

// HealthResponse is the response for health check API
type HealthResponse struct {
        Status     string            `json:"status"`
        Message    string            `json:"message"`
        Components map[string]string `json:"components"`
}

func main() {
        // Serve static files
        http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

        // Setup routes
        http.HandleFunc("/", indexHandler)
        http.HandleFunc("/dashboard", dashboardHandler)
        http.HandleFunc("/users", usersHandler)
        http.HandleFunc("/roles", rolesHandler)
        http.HandleFunc("/mfa", mfaHandler)
        http.HandleFunc("/api/health", healthHandler)

        // Start server
        log.Println("IAM System starting on http://0.0.0.0:5000")
        log.Fatal(http.ListenAndServe("0.0.0.0:5000", nil))
}

// Inject common template data
func newTemplateData() TemplateData {
        return TemplateData{
                Now: time.Now(),
        }
}

// Render template with data
func renderTemplate(w http.ResponseWriter, tmpl string, data TemplateData) {
        t, err := template.ParseFiles("templates/"+tmpl, "templates/base.html")
        if err != nil {
                http.Error(w, err.Error(), http.StatusInternalServerError)
                log.Printf("Template error: %v", err)
                return
        }

        err = t.ExecuteTemplate(w, "base", data)
        if err != nil {
                http.Error(w, err.Error(), http.StatusInternalServerError)
                log.Printf("Template execution error: %v", err)
        }
}

// Route handlers
func indexHandler(w http.ResponseWriter, r *http.Request) {
        renderTemplate(w, "login_new.html", newTemplateData())
}

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
        renderTemplate(w, "dashboard_new.html", newTemplateData())
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
        renderTemplate(w, "users_new.html", newTemplateData())
}

func rolesHandler(w http.ResponseWriter, r *http.Request) {
        renderTemplate(w, "roles.html", newTemplateData())
}

func mfaHandler(w http.ResponseWriter, r *http.Request) {
        renderTemplate(w, "mfa.html", newTemplateData())
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
        health := HealthResponse{
                Status:  "ok",
                Message: "IAM System is running",
                Components: map[string]string{
                        "auth":  "running",
                        "user":  "running",
                        "roles": "running",
                        "mfa":   "running",
                },
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(health)
}