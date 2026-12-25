package collect

import (
	"path/filepath"
	"runtime"
	"testing"
)

// skipXDGCacheTestsOnWindows — Windows는 os.UserCacheDir(%LocalAppData%) 현행 경로라 XDG 규칙 대상이 아니다.
func skipXDGCacheTestsOnWindows(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Windows는 os.UserCacheDir() 현행 유지")
	}
}

// assertCachePathsIn — Zai·Live 캐시가 같은 디렉토리 아래 놓이는지 확인한다 (갈라지면 provider별 캐시 위치가 어긋난다).
func assertCachePathsIn(t *testing.T, wantDir string) {
	t.Helper()
	zai, err := ZaiCachePath()
	if err != nil {
		t.Fatal(err)
	}
	live, err := LiveCachePath()
	if err != nil {
		t.Fatal(err)
	}
	if got := filepath.Dir(zai); got != wantDir {
		t.Errorf("ZaiCachePath 디렉토리 = %q, want %q", got, wantDir)
	}
	if got := filepath.Dir(live); got != wantDir {
		t.Errorf("LiveCachePath 디렉토리 = %q, want %q", got, wantDir)
	}
}

// XDG_CACHE_HOME이 절대 경로면 그 아래를 쓴다. darwin의 os.UserCacheDir는 이 변수를 무시하므로 직접 해석해야 한다.
func TestCachePathHonorsXDGCacheHome(t *testing.T) {
	skipXDGCacheTestsOnWindows(t)
	xdg := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", xdg)
	assertCachePathsIn(t, filepath.Join(xdg, "statusline"))
}

// XDG_CACHE_HOME이 없으면 ~/.cache를 쓴다 (config·credentials의 ~/.config과 같은 XDG 관례).
func TestCachePathDefaultsToXDGBaseDir(t *testing.T) {
	skipXDGCacheTestsOnWindows(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", "")
	assertCachePathsIn(t, filepath.Join(home, ".cache", "statusline"))
}

// 상대 경로 XDG_CACHE_HOME은 XDG 규격상 무효라 무시한다 (cwd 의존 경로 방지).
func TestCachePathIgnoresRelativeXDGCacheHome(t *testing.T) {
	skipXDGCacheTestsOnWindows(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", "relative/cache")
	assertCachePathsIn(t, filepath.Join(home, ".cache", "statusline"))
}
