package webdavhttp

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var (
	errInvalidRange     = errors.New("invalid range")
	errRangeUnsatisfied = errors.New("range not satisfiable")
)

func (rt *Router) handleGETHEAD(w http.ResponseWriter, r *http.Request, headOnly bool) bool {
	target, _, status, ok := rt.resolvePath(r.URL.Path)
	if !ok {
		http.Error(w, http.StatusText(status), status)
		return false
	}
	st, err := os.Stat(target)
	if err != nil {
		if os.IsNotExist(err) {
			http.NotFound(w, r)
			return false
		}
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return false
	}
	if st.IsDir() {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return false
	}

	f, err := os.Open(target)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return false
	}
	defer f.Close()

	size := st.Size()
	setContentHeaders(w, st.Name(), st.ModTime(), size)

	rangeHeader := strings.TrimSpace(r.Header.Get("Range"))
	if rangeHeader == "" {
		w.WriteHeader(http.StatusOK)
		if headOnly {
			return false
		}
		_, _ = io.Copy(w, f)
		return false
	}

	start, end, err := parseSingleRange(rangeHeader, size)
	if err != nil {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", size))
		http.Error(w, http.StatusText(http.StatusRequestedRangeNotSatisfiable), http.StatusRequestedRangeNotSatisfiable)
		return false
	}

	length := end - start + 1
	w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, size))
	w.Header().Set("Content-Length", strconv.FormatInt(length, 10))
	w.WriteHeader(http.StatusPartialContent)
	if headOnly {
		return true
	}
	_, _ = f.Seek(start, io.SeekStart)
	_, _ = io.CopyN(w, f, length)
	return true
}

func setContentHeaders(w http.ResponseWriter, fileName string, modTime time.Time, size int64) {
	ext := strings.ToLower(filepath.Ext(fileName))
	contentType := mime.TypeByExtension(ext)
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Last-Modified", modTime.UTC().Format(http.TimeFormat))
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
}

func parseSingleRange(header string, size int64) (start, end int64, err error) {
	if size == 0 {
		return 0, 0, errRangeUnsatisfied
	}
	if size < 0 || !strings.HasPrefix(header, "bytes=") {
		return 0, 0, errInvalidRange
	}
	spec := strings.TrimSpace(strings.TrimPrefix(header, "bytes="))
	if spec == "" || strings.Contains(spec, ",") {
		return 0, 0, errInvalidRange
	}
	parts := strings.SplitN(spec, "-", 2)
	if len(parts) != 2 {
		return 0, 0, errInvalidRange
	}
	if parts[0] == "" {
		suffixLen, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil || suffixLen <= 0 {
			return 0, 0, errInvalidRange
		}
		if suffixLen >= size {
			return 0, size - 1, nil
		}
		return size - suffixLen, size - 1, nil
	}

	start, err = strconv.ParseInt(parts[0], 10, 64)
	if err != nil || start < 0 {
		return 0, 0, errInvalidRange
	}
	if parts[1] == "" {
		if start >= size {
			return 0, 0, errRangeUnsatisfied
		}
		return start, size - 1, nil
	}
	end, err = strconv.ParseInt(parts[1], 10, 64)
	if err != nil || end < 0 {
		return 0, 0, errInvalidRange
	}
	if start > end || start >= size {
		return 0, 0, errRangeUnsatisfied
	}
	if end >= size {
		end = size - 1
	}
	return start, end, nil
}
