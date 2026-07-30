package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/hashicorp/go-extract"
)

var reload bool

func init() {
	flag.BoolVar(&reload, "reload", false, "force reload xrequire deps")
}

var xrequire = map[string]string{
	"go.windows-amd64": "https://go.dev/dl/go1.26.5.windows-amd64.zip",
	"go.windows-arm64": "https://go.dev/dl/go1.26.5.windows-arm64.zip",
	"go.linux-amd64":   "https://go.dev/dl/go1.26.5.linux-amd64.tar.gz",
	"go.linux-arm64":   "https://go.dev/dl/go1.26.5.linux-arm64.tar.gz",
	"go.darwin-amd64":  "https://go.dev/dl/go1.26.5.darwin-amd64.tar.gz",
	"go.darwin-arm64":  "https://go.dev/dl/go1.26.5.darwin-arm64.tar.gz",
	"go.freebsd-amd64": "https://go.dev/dl/go1.26.5.freebsd-amd64.tar.gz",
	"go.freebsd-arm64": "https://go.dev/dl/go1.26.5.freebsd-arm64.tar.gz",
	"go.netbsd-amd64":  "https://go.dev/dl/go1.26.5.netbsd-amd64.tar.gz",
	"go.netbsd-arm64":  "https://go.dev/dl/go1.26.5.netbsd-arm64.tar.gz",
	"go.openbsd-amd64": "https://go.dev/dl/go1.26.5.openbsd-amd64.tar.gz",
	"go.openbsd-arm64": "https://go.dev/dl/go1.26.5.openbsd-arm64.tar.gz",
}

func fetchDeps(deps map[string]string) (roots map[string]string, err error) {
	depsRoot, err := filepath.Abs(".deps")
	if err != nil {
		return nil, err
	}

	roots = map[string]string{}
	for depName, depURL := range deps {
		err = os.MkdirAll(depsRoot, 0o777)
		if err != nil {
			return nil, err
		}

		roots[depName] = filepath.Join(depsRoot, depName)

		if !reload {
			if _, err = os.Stat(filepath.Join(depsRoot, depName)); err == nil {
				log.Printf("%q already exists. skipping.", depName)
				continue
			}
		}

		err = func() (err error) {
			f, err := os.CreateTemp("", "")
			if err != nil {
				return err
			}
			defer func() {
				err = errors.Join(err, f.Close())
				err = errors.Join(err, os.Remove(f.Name()))
			}()

			log.Printf("downloading %q to %q", depURL, f.Name())
			err = func() (err error) {
				r, err := http.Get(depURL)
				if err != nil {
					return err
				}
				defer func() {
					err = errors.Join(err, r.Body.Close())
				}()

				if got, want := r.StatusCode, http.StatusOK; got != want {
					return fmt.Errorf("%s got %d, want %d", r.Request.URL, got, want)
				}

				_, err = io.Copy(f, r.Body)
				return err
			}()

			_, err = f.Seek(0, io.SeekStart)
			if err != nil {
				return err
			}

			err = os.RemoveAll(filepath.Join(depsRoot, depName))
			if err != nil {
				return err
			}

			err = os.MkdirAll(filepath.Join(depsRoot, depName), 0o777)
			if err != nil {
				return err
			}
			defer func() {
				if err != nil {
					err = errors.Join(err, os.RemoveAll(filepath.Join(depsRoot, depName)))
				}
			}()

			log.Printf("extracting %q to %q", f.Name(), filepath.Join(depsRoot, depName))
			return extract.Unpack(context.Background(), filepath.Join(depsRoot, depName), f, extract.NewConfig(
				extract.WithMaxInputSize(4_000_000_000),
				extract.WithMaxFiles(1_000_000),
				extract.WithMaxExtractionSize(4_000_000_000),
			))
		}()
		if err != nil {
			return nil, err
		}
	}

	return roots, nil
}

func copyFile(dstName string, srcName string) (err error) {
	src, err := os.Open(srcName)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, src.Close())
	}()

	srcInfo, err := src.Stat()
	if err != nil {
		return err
	}

	dst, err := os.OpenFile(dstName, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, srcInfo.Mode().Perm())
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, dst.Close())
		if err != nil {
			err = errors.Join(err, os.Remove(dst.Name()))
		}
	}()

	_, err = io.Copy(dst, src)
	return err
}

type platform struct {
	OS   string
	Arch string
}

func (p platform) String() string {
	return p.OS + "/" + p.Arch
}

var platforms = []platform{
	{"linux", "arm64"},
	{"darwin", "amd64"},
	{"darwin", "arm64"},
	{"windows", "amd64"},
	{"windows", "arm64"},
	{"netbsd", "amd64"},
	{"netbsd", "arm64"},
	{"freebsd", "amd64"},
	{"freebsd", "arm64"},
	{"openbsd", "amd64"},
	{"openbsd", "arm64"},
}

func main() {
	var err error
	defer func() {
		if err != nil {
			log.Fatal(err)
		}
	}()

	log.Printf("fetching xrequire=%#+v", xrequire)
	depRoots, err := fetchDeps(xrequire)
	if err != nil {
		return
	}
	log.Printf("fetched depRoots=%#+v", depRoots)

	outRoot, err := filepath.Abs(".out")
	if err != nil {
		return
	}

	err = os.RemoveAll(outRoot)
	if err != nil {
		return
	}

	err = os.MkdirAll(outRoot, 0o777)
	if err != nil {
		return
	}

	srcName := filepath.Join(depRoots["go.linux-amd64"], "go")
	dstName := filepath.Join(outRoot, "go")
	log.Printf("copying %q to %q", srcName, dstName)
	err = os.CopyFS(dstName, os.DirFS(srcName))
	if err != nil {
		return
	}

	for _, p := range platforms {
		if p.OS == "linux" && p.Arch == "amd64" {
			continue
		}

		srcName = filepath.Join(depRoots["go."+p.OS+"-"+p.Arch], "go", "pkg", "tool", p.OS+"_"+p.Arch)
		dstName = filepath.Join(outRoot, "go", "pkg", "tool", p.OS+"_"+p.Arch)
		log.Printf("copying %q to %q", srcName, dstName)
		err = os.CopyFS(dstName, os.DirFS(srcName))
		if err != nil {
			return
		}
	}

	entries, err := os.ReadDir(filepath.Join(depRoots["go.linux-amd64"], "go", "bin"))
	if err != nil {
		return
	}
	binNames := make([]string, len(entries))
	for i, e := range entries {
		binNames[i] = e.Name()
	}

	for _, n := range binNames {
		srcName = filepath.Join(outRoot, "go", "bin", n)
		dstName = filepath.Join(outRoot, "go", "bin", "__"+n+".linux-amd64")
		log.Printf("renaming %q to %q", srcName, dstName)
		err = os.Rename(srcName, dstName)
		if err != nil {
			return
		}
	}

	for _, p := range platforms {
		if p.OS == "linux" && p.Arch == "amd64" {
			continue
		}

		var exeSuffix string
		if p.OS == "windows" {
			exeSuffix = ".exe"
		}

		for _, n := range binNames {
			srcName = filepath.Join(depRoots["go."+p.OS+"-"+p.Arch], "go", "bin", n+exeSuffix)
			dstName = filepath.Join(outRoot, "go", "bin", "__"+n+"."+p.OS+"-"+p.Arch+exeSuffix)
			log.Printf("copying %q to %q", srcName, dstName)
			err = copyFile(dstName, srcName)
			if err != nil {
				return
			}
		}
	}

	// cmd := exec.Command("cosmoc++", "-std=c++26", "-fexceptions", "-o", filepath.Join(outRoot, "go", "bin", "go.exe"), "jumper.cpp")
	cmd := exec.Command("cosmoc++", "-std=c++26", "-fexceptions", "-O3", "-mtiny", "-o", filepath.Join(outRoot, "go", "bin", "go.exe"), "jumper.cpp")
	cmd.Stdout = log.Writer()
	cmd.Stderr = log.Writer()
	log.Printf("> %v", cmd)
	err = cmd.Run()
	if err != nil {
		return
	}

	matches, err := fs.Glob(os.DirFS(outRoot), "go/bin/go.exe.*")
	if err != nil {
		panic(err)
	}
	for _, m := range matches {
		err = os.Remove(filepath.Join(outRoot, m))
		if err != nil {
			return
		}
	}

	for _, n := range binNames {
		if n == "go" {
			continue
		}

		srcName = filepath.Join(outRoot, "go", "bin", "go.exe")
		dstName = filepath.Join(outRoot, "go", "bin", n+".exe")
		log.Printf("copying %q to %q", srcName, dstName)
		err = copyFile(dstName, srcName)
		if err != nil {
			return
		}
	}

	for _, n := range binNames {
		srcName = filepath.Join(outRoot, "go", "bin", n)
		dstName = n + ".exe"
		log.Printf("symlinking %q to %q", srcName, dstName)
		err = os.Symlink(dstName, srcName)
		if err != nil {
			return
		}
	}

	data, err := os.ReadFile(filepath.Join(outRoot, "go", "VERSION"))
	if err != nil {
		return
	}
	goversion := string(data[0:bytes.IndexAny(data, "\r\n")])

	// err = func() (err error) {
	// 	f, err := os.Create(filepath.Join(outRoot, goversion+"."+"unknown-unknown.zip"))
	// 	if err != nil {
	// 		return err
	// 	}
	// 	defer func() {
	// 		err = errors.Join(err, f.Close())
	// 	}()

	// 	w := zip.NewWriter(f)
	// 	defer func() {
	// 		err = errors.Join(err, w.Close())
	// 	}()

	// 	return w.AddFS(os.DirFS(outRoot))
	// }()
	// if err != nil {
	// 	return
	// }

	cmd = exec.Command("zip", "-yr", goversion+".unknown-unknown.zip", "go")
	cmd.Dir = outRoot
	cmd.Stdout = log.Writer()
	cmd.Stderr = log.Writer()
	log.Printf("> %v", cmd)
	err = cmd.Run()
	if err != nil {
		return
	}
}
