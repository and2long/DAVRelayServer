package webdavhttp

import (
	"net/http"
	"net/url"
	"os"
	"path"
	"sort"
	"strings"

	davxml "davrelayserver/internal/xml"
)

func (rt *Router) handlePROPFIND(w http.ResponseWriter, r *http.Request) {
	if strings.TrimSpace(r.Header.Get("Depth")) != "1" {
		http.Error(w, "Depth must be 1", http.StatusBadRequest)
		return
	}
	target, rel, status, ok := rt.resolvePath(r.URL.Path)
	if !ok {
		http.Error(w, http.StatusText(status), status)
		return
	}
	st, err := os.Stat(target)
	if err != nil {
		if os.IsNotExist(err) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	responses := make([]davxml.ResponseEntry, 0, 32)
	responses = append(responses, toPropResponse(rt.cfg.Mount, rel, st.Name(), st))

	if st.IsDir() {
		entries, err := os.ReadDir(target)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		sort.Slice(entries, func(i, j int) bool {
			return entries[i].Name() < entries[j].Name()
		})
		for _, e := range entries {
			childInfo, err := e.Info()
			if err != nil {
				continue
			}
			childRel := path.Join(rel, e.Name())
			responses = append(responses, toPropResponse(rt.cfg.Mount, childRel, e.Name(), childInfo))
		}
	}

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(207)
	_ = davxml.WriteMultiStatus(w, responses)
}

func toPropResponse(mount, rel, display string, info os.FileInfo) davxml.ResponseEntry {
	if display == "." || display == string(os.PathSeparator) || display == "" {
		display = "/"
	}
	href := buildHref(mount, rel, info.IsDir())
	length := info.Size()
	resType := davxml.ResourceType{}
	if info.IsDir() {
		resType.Collection = &struct{}{}
	}
	return davxml.ResponseEntry{
		Href: href,
		Propstat: davxml.PropstatEntry{
			Status: "HTTP/1.1 200 OK",
			Prop: davxml.PropEntry{
				DisplayName:      display,
				GetLastModified:  info.ModTime().UTC().Format(http.TimeFormat),
				GetContentLength: length,
				ResourceType:     resType,
			},
		},
	}
}

func buildHref(mount, rel string, isDir bool) string {
	m := strings.TrimSuffix(mount, "/")
	if rel == "" {
		if isDir {
			return m + "/"
		}
		return m
	}
	parts := strings.Split(rel, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	href := m + "/" + strings.Join(parts, "/")
	if isDir {
		href += "/"
	}
	return href
}
