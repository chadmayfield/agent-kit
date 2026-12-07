package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// PrivateRoot returns the folder that holds ask's working folders, ask
// under os.UserCacheDir, and makes it if needed. It must be a real folder,
// not a symlink, owned by the current user; its mode is set to 0700.
//
// Tools search parent folders for instruction and config files. Under a
// shared temp folder such as /tmp, another local user could plant such
// files there, so ask keeps its working folders here instead.
func PrivateRoot() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("find the cache folder: %w", err)
	}
	root := filepath.Join(cache, "ask")
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", fmt.Errorf("make %s: %w", root, err)
	}
	fi, err := os.Lstat(root)
	if err != nil {
		return "", fmt.Errorf("check %s: %w", root, err)
	}
	if !fi.IsDir() {
		return "", fmt.Errorf("%s is not a folder", root)
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return "", fmt.Errorf("check %s: no owner information", root)
	}
	if int(st.Uid) != os.Getuid() {
		return "", fmt.Errorf("%s is owned by user %d, not the current user", root, st.Uid)
	}
	if fi.Mode().Perm() != 0o700 {
		if err := os.Chmod(root, 0o700); err != nil {
			return "", fmt.Errorf("make %s private: %w", root, err)
		}
	}
	return root, nil
}

// MkdirPrivate makes a new folder with mode 0700 in PrivateRoot. Its name
// is prefix followed by a random string.
func MkdirPrivate(prefix string) (string, error) {
	root, err := PrivateRoot()
	if err != nil {
		return "", err
	}
	// MkdirTemp makes the folder with mode 0700.
	return os.MkdirTemp(root, prefix)
}
