package handlers

import (
	"net/http"
	"strings"
)

// privatePages are of no use to a search engine: they are about whoever looks at
// them, or have an endless number of forms. Each ends in a slash, because a
// channel can have a name that starts the same.
var privatePages = []string{
	"/admin/", "/api/", "/private/", "/settings/", "/dashboard/", "/following/", "/level/", "/search/",
	"/signin/", "/verify/", "/forgot/", "/reset/",
}

// GetRobotsDotTxt returns the contents of our robots.txt.
func (h *Handlers) GetRobotsDotTxt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	contents := []string{"User-agent: *"}
	for _, page := range privatePages {
		contents = append(contents, "Disallow: "+page)
	}

	if h.configRepository.GetDisableSearchIndexing() {
		contents = append(contents, "Disallow: /")
	} else if site, isCertain := h.siteAddress(r); isCertain {
		contents = append(contents, "", "Sitemap: "+site+"/sitemap.xml")
	}

	txt := []byte(strings.Join(contents, "\n"))

	if _, err := w.Write(txt); err != nil { //nolint:gosec // G705: plain text
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
