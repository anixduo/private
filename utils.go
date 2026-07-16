package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var (
	resultsDir  string
	fileMu      sync.Mutex
	fileHandles = make(map[string]*os.File)
)

func initResultsDir() {
	resultsDir = filepath.Join("results", sessionID)
	os.MkdirAll(resultsDir, 0755)
}

// writeToFile appends a line to a file in the session results directory (thread-safe)
func writeToFile(filename, line string) {
	fileMu.Lock()
	defer fileMu.Unlock()

	path := filepath.Join(resultsDir, filename)
	f, ok := fileHandles[path]
	if !ok {
		var err error
		f, err = os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Printf("WARNING: could not open %s: %v\n", path, err)
			return
		}
		fileHandles[path] = f
	}

	fmt.Fprintln(f, line)
}

// closeAllFiles flushes and closes all open file handles
func closeAllFiles() {
	fileMu.Lock()
	defer fileMu.Unlock()
	for name, f := range fileHandles {
		f.Close()
		delete(fileHandles, name)
	}
}

// Output file names — only files that are actually written to
const (
	FileAllHits    = "all_hits.txt"
	FileMS         = "ms_valid.txt"
	FileHypixelBan = "hypixel_ban.txt"
	FileHypixelUnban = "hypixel_unban.txt"
	FileDonutBan   = "donut_ban.txt"
	FileDonutClean = "donut_clean.txt"
	FileNitroPromo = "nitro_promo_links.txt"
	FileNitroValid = "nitro_valid_codes.txt"
	FileXbox       = "valid_xbox_codes.txt"
	FileReward     = "reward_point_hits.txt"
	FileBalance    = "ms_balance_hits.txt"
)
