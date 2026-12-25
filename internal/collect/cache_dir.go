package collect

import (
	"os"
	"path/filepath"
	"runtime"
)

// cacheDir — 캐시 base 디렉토리. config·credentials(~/.config/statusline)와 같은 XDG 관례를 따른다.
// Unix는 $XDG_CACHE_HOME(절대 경로) 우선, 아니면 ~/.cache. Windows는 os.UserCacheDir(%LocalAppData%) 현행 유지.
// darwin의 os.UserCacheDir는 XDG_CACHE_HOME을 무시하고 ~/Library/Caches를 돌려주므로 직접 해석한다.
func cacheDir() (string, error) {
	if runtime.GOOS == "windows" {
		return os.UserCacheDir()
	}
	if dir := os.Getenv("XDG_CACHE_HOME"); filepath.IsAbs(dir) {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".cache"), nil
}
