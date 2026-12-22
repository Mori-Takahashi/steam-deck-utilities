// CryoUtilities
// Copyright (C) 2023 CryoByte33 and contributors to the CryoUtilities project

// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.

// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.

// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package internal

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

var manifestNameRegex = regexp.MustCompile(`"name"\s+"([^"]*)"`)
var manifestIDRegex = regexp.MustCompile(`"appid"\s+"(\d+)"`)

// parseAppManifest extracts app ID and name from the content of an appmanifest_*.acf file.
func parseAppManifest(content string) (int, string, bool) {
	idMatch := manifestIDRegex.FindStringSubmatch(content)
	nameMatch := manifestNameRegex.FindStringSubmatch(content)
	if idMatch == nil || nameMatch == nil {
		return 0, "", false
	}
	id, err := strconv.Atoi(idMatch[1])
	if err != nil {
		return 0, "", false
	}
	return id, nameMatch[1], true
}

// getLocalGameNames reads the names of all installed games from the appmanifests of every library.
func getLocalGameNames() map[int]string {
	names := map[int]string{}
	dirs := []string{filepath.Join(SteamDataRoot, "steamapps")}
	if libraries, err := findDataFolders(); err == nil {
		for _, lib := range libraries {
			dirs = append(dirs,
				filepath.Join(lib.Path, "steamapps"),
				filepath.Join(lib.Path, "SteamLibrary", "steamapps"))
		}
	}
	for _, dir := range dirs {
		manifests, _ := filepath.Glob(filepath.Join(dir, "appmanifest_*.acf"))
		for _, m := range manifests {
			content, err := os.ReadFile(m)
			if err != nil {
				continue
			}
			if id, name, ok := parseAppManifest(string(content)); ok {
				names[id] = name
			}
		}
	}
	return names
}

// storeAppDetails is the relevant part of the store appdetails response.
type storeAppDetails map[string]struct {
	Success bool `json:"success"`
	Data    struct {
		Name string `json:"name"`
	} `json:"data"`
}

// queryStoreName looks up a single app name from the Steam store.
func queryStoreName(client *http.Client, id int) (string, error) {
	req, err := http.NewRequest(http.MethodGet, SteamStoreAppDetailsUrl+strconv.Itoa(id), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "cryoutilities")
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("store returned %s", res.Status)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}
	var details storeAppDetails
	if err = json.Unmarshal(body, &details); err != nil {
		return "", err
	}
	entry, ok := details[strconv.Itoa(id)]
	if !ok || !entry.Success {
		return "", nil
	}
	return entry.Data.Name, nil
}

// lookupGameNames makes sure CryoUtils.GameNames contains a name for every given app ID where possible.
// Installed games are resolved from local files, the rest via the Steam store (limited, stops when offline).
func lookupGameNames(ids []int) {
	if CryoUtils.GameNames == nil {
		CryoUtils.GameNames = getLocalGameNames()
	}

	client := &http.Client{Timeout: 10 * time.Second}
	lookups := 0
	for _, id := range ids {
		if id <= 0 || id >= SteamGameMaxInteger {
			continue
		}
		if _, known := CryoUtils.GameNames[id]; known {
			continue
		}
		if lookups >= SteamStoreLookupLimit {
			CryoUtils.InfoLog.Println("Store lookup limit reached, remaining names stay unknown.")
			return
		}
		lookups++
		name, err := queryStoreName(client, id)
		if err != nil {
			CryoUtils.ErrorLog.Println("Store lookup failed, stopping online lookups:", err)
			return
		}
		// Cache empty results too, so we don't ask again.
		CryoUtils.GameNames[id] = name
	}
}
