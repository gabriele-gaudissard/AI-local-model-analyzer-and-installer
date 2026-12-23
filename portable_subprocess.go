package main

import (
	"os"
	"path/filepath"
)

// Redirect child-process user/cache/temp paths, never the application's own
// hostAppDir identity. Reading/writing optional PC memory remains consent-gated.
func portableSubprocessEnv(overrides map[string]string) ([]string, error) {
	if !isPortable() {
		return childEnv(overrides), nil
	}
	if e := verifyPortablePresence(); e != nil {
		return nil, e
	}
	home := filepath.Join(portableRoot, "runtime-home")
	temp := filepath.Join(portableRoot, "temp")
	local := filepath.Join(home, "AppData", "Local")
	roaming := filepath.Join(home, "AppData", "Roaming")
	for _, dir := range []string{home, temp, local, roaming} {
		if e := os.MkdirAll(dir, 0700); e != nil {
			return nil, e
		}
	}
	all := map[string]string{"HOME": home, "USERPROFILE": home, "LOCALAPPDATA": local, "APPDATA": roaming, "TEMP": temp, "TMP": temp, "TMPDIR": temp, "XDG_CACHE_HOME": filepath.Join(portableRoot, "cache"), "XDG_CONFIG_HOME": home, "XDG_DATA_HOME": home}
	for key, value := range overrides {
		all[key] = value
	}
	return childEnv(all), nil
}
