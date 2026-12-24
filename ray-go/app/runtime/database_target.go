package runtime

import (
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// DatabaseDSN permits existing SQLite files only beneath fixed scratch roots.
// It never creates directories/databases or permits caller-supplied pragmas.
func DatabaseDSN(input, workingDirectory string) (string, error) {
	if input == "" {
		return "", nil
	}
	fail := func() (string, error) { return "", errors.New("database_target_refused") }
	path := input
	if strings.HasPrefix(input, "file:") {
		uri, err := url.Parse(input)
		if err != nil || uri.Scheme != "file" || uri.Host != "" || uri.Opaque != "" || uri.Fragment != "" {
			return fail()
		}
		query, err := url.ParseQuery(uri.RawQuery)
		if err != nil {
			return fail()
		}
		for key, values := range query {
			if key != "mode" || len(values) != 1 || values[0] != "rw" {
				return fail()
			}
		}
		path = uri.Path
	}
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return fail()
	}
	for _, component := range strings.Split(filepath.ToSlash(path), "/") {
		if component == "seed" || component == "django" {
			return fail()
		}
	}
	// Only filesystem aliases belonging to the OS (/tmp and /var on macOS) are
	// normalized. Any caller-controlled symlink component or hard link is refused.
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fail()
	}
	roots := []string{filepath.Join(os.TempDir(), "ray-migration"), "/tmp/ray-migration",
		filepath.Join(workingDirectory, "..", ".migration-artifacts")}
	allowed := false
	for _, root := range roots {
		if info, err := os.Lstat(root); err != nil || info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		root, err := filepath.EvalSymlinks(root)
		if err != nil {
			continue
		}
		relative, err := filepath.Rel(root, canonical)
		if err != nil || relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
			continue
		}
		// Compare the lexical suffix too; EvalSymlinks alone would accept links.
		absoluteRoot, _ := filepath.Abs(filepath.Clean(root))
		current := canonical
		safe := true
		for current != absoluteRoot {
			info, err := os.Lstat(current)
			if err != nil || info.Mode()&os.ModeSymlink != 0 {
				safe = false
				break
			}
			current = filepath.Dir(current)
		}
		if safe {
			allowed = true
			break
		}
	}
	if !allowed {
		return fail()
	}
	// Reject lexical aliases into the allowlist, including file/parent symlinks.
	for current := path; current != filepath.Dir(current); current = filepath.Dir(current) {
		if current == "/tmp" || current == "/var" {
			continue
		}
		info, err := os.Lstat(current)
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return fail()
		}
	}
	// Check the file type before open: opening a FIFO could otherwise block
	// forever. The containing scratch directory must still be trusted.
	preflight, err := os.Lstat(canonical)
	if err != nil || !preflight.Mode().IsRegular() {
		return fail()
	}
	file, err := os.Open(canonical)
	if err != nil {
		return fail()
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return fail()
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Nlink != 1 {
		return fail()
	}
	header := make([]byte, 16)
	if _, err := io.ReadFull(file, header); err != nil || string(header) != "SQLite format 3\x00" {
		return fail()
	}
	uri := url.URL{Scheme: "file", Path: canonical}
	query := uri.Query()
	query.Set("mode", "rw") // Existence enforced again by SQLite, no implicit create.
	query.Add("_pragma", "busy_timeout("+strconv.Itoa(SQLiteBusyTimeoutMS)+")")
	query.Add("_pragma", "foreign_keys(1)")
	query.Set("_timefmt", "sqlite")
	uri.RawQuery = query.Encode()
	return uri.String(), nil
}
