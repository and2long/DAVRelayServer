package webdavhttp

import (
	"errors"
	"net/http"
	"os"
)

func (rt *Router) handleDELETE(w http.ResponseWriter, r *http.Request) {
	if !rt.cfg.EnableDelete {
		http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
		return
	}
	target, _, status, ok := rt.resolvePath(r.URL.Path)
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

	if st.IsDir() {
		entries, err := os.ReadDir(target)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		if len(entries) > 0 {
			http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
			return
		}
	}

	err = os.Remove(target)
	if err == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if os.IsNotExist(err) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, os.ErrPermission) {
		http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
		return
	}
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}
