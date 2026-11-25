package app

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
)

type outFile interface {
	io.Writer
	io.WriterAt
	io.Closer
	Truncate(size int64) error
}

var openOut = func(name string, perm fs.FileMode) (outFile, error) {
	return os.OpenFile(filepath.Clean(name), os.O_WRONLY, perm)
}

func writeFile(filename string, orig, formatted []byte, perm fs.FileMode, errOut io.Writer) error {
	bakname, err := backupFile(filename, orig, perm)
	if err != nil {
		return err
	}
	fout, err := openOut(filename, perm)
	if err != nil {
		_ = os.Remove(bakname)
		return err
	}
	defer fout.Close()

	restoreFail := func(err error) {
		fmt.Fprintf(errOut, "gofmt: %s: error restoring file to original: %v; backup in %s\n", filename, err, bakname)
	}

	n, err := fout.Write(formatted)
	if err == nil {
		err = fout.Truncate(int64(n))
	}
	if err != nil {
		if n == 0 {
			_ = os.Remove(bakname)
			return err
		}
		no, erro := fout.WriteAt(orig, 0)
		if erro != nil {
			restoreFail(erro)
			return err
		}
		if no < n {
			if erro = fout.Truncate(int64(no)); erro != nil {
				restoreFail(erro)
				return err
			}
		}
		if erro := fout.Close(); erro != nil {
			restoreFail(erro)
			return err
		}
		_ = os.Remove(bakname)
		return err
	}
	if err := fout.Close(); err != nil {
		restoreFail(err)
		return err
	}
	_ = os.Remove(bakname)
	return nil
}

func backupFile(filename string, data []byte, perm fs.FileMode) (string, error) {
	dir, base := filepath.Split(filename)
	var (
		bakname string
		f       *os.File
	)
	for {
		bakname = filepath.Join(dir, base+"."+randomSuffix())
		var err error
		f, err = os.OpenFile(filepath.Clean(bakname), os.O_RDWR|os.O_CREATE|os.O_EXCL, perm)
		if err == nil {
			break
		}
		if !os.IsExist(err) {
			return "", err
		}
	}
	_, err := f.Write(data)
	if err1 := f.Close(); err == nil {
		err = err1
	}
	return bakname, err
}

func randomSuffix() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return strconv.FormatUint(binary.LittleEndian.Uint64(b[:])>>1, 10)
}
