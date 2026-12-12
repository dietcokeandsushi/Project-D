package handlers

import (
	"net/http"
	"regexp"
	"strings"
)

// safeImageName matches the names the image store writes.
var safeImageName = regexp.MustCompile(`^[a-f0-9]{24}\.(jpg|png|webp)$`)

// NewUploadHandler serves the stored photos and nothing else.
func NewUploadHandler(dir string) http.Handler {
	fileServer := http.FileServer(http.Dir(dir))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if !safeImageName.MatchString(name) {
			writeProblem(w, r, http.StatusNotFound, "Not Found", "ไม่พบไฟล์ที่ต้องการ", nil)
			return
		}
		// A photo may be cached for a long time: its name never changes.
		w.Header().Set("Cache-Control", "public, max-age=86400")
		fileServer.ServeHTTP(w, r)
	})
}
