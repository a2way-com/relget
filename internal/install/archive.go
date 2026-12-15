package install

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Extract unpacks an asset into dir and returns the files written.
// Unsupported archive types fall back to the system tar; a plain file is
// copied as-is.
func Extract(archive, assetName, dir string) ([]string, error) {
	n := strings.ToLower(assetName)
	switch {
	case strings.HasSuffix(n, ".tar.gz"), strings.HasSuffix(n, ".tgz"):
		return extractTarGz(archive, dir)
	case strings.HasSuffix(n, ".zip"):
		return extractZip(archive, dir)
	case strings.HasSuffix(n, ".tar"), strings.HasSuffix(n, ".tar.xz"),
		strings.HasSuffix(n, ".txz"), strings.HasSuffix(n, ".tar.bz2"),
		strings.HasSuffix(n, ".tar.zst"):
		return extractTarCommand(archive, dir)
	default:
		dest := filepath.Join(dir, filepath.Base(assetName))
		if err := copyFile(archive, dest, 0o755); err != nil {
			return nil, err
		}
		return []string{dest}, nil
	}
}

func safeJoin(dir, name string) (string, error) {
	clean := filepath.Clean(name)
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("unsafe path %q in archive", name)
	}
	return filepath.Join(dir, clean), nil
}

func writeFile(dest string, r io.Reader, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	if mode == 0 {
		mode = 0o644
	}
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, r); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	return writeFile(dst, in, mode)
}

func extractTarGz(archive, dir string) ([]string, error) {
	f, err := os.Open(archive)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	return extractTarReader(tar.NewReader(gz), dir)
}

func extractTarReader(tr *tar.Reader, dir string) ([]string, error) {
	var files []string
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		dest, err := safeJoin(dir, hdr.Name)
		if err != nil {
			return nil, err
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return nil, err
			}
		case tar.TypeReg:
			if err := writeFile(dest, tr, os.FileMode(hdr.Mode)&0o777); err != nil {
				return nil, err
			}
			files = append(files, dest)
		}
	}
	return files, nil
}

func extractTarCommand(archive, dir string) ([]string, error) {
	cmd := exec.Command("tar", "-xf", archive, "-C", dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("tar: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return listFiles(dir)
}

func listFiles(dir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

func extractZip(archive, dir string) ([]string, error) {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	var files []string
	for _, f := range zr.File {
		dest, err := safeJoin(dir, f.Name)
		if err != nil {
			return nil, err
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return nil, err
			}
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		err = writeFile(dest, rc, f.Mode()&0o777)
		rc.Close()
		if err != nil {
			return nil, err
		}
		files = append(files, dest)
	}
	return files, nil
}
