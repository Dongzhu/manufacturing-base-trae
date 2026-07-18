package main

import (
	"io/ioutil"
	"path/filepath"
	"regexp"
)

func main() {
	apiDir := "d:/dev/manufacturing-base-trae/frontend-vue/src/api"

	files, err := ioutil.ReadDir(apiDir)
	if err != nil {
		panic(err)
	}

	re := regexp.MustCompile(`request\.(get|post|put|delete)<\{ data: ([^>]+) \}>`)

	for _, f := range files {
		if filepath.Ext(f.Name()) != ".ts" {
			continue
		}

		path := filepath.Join(apiDir, f.Name())
		content, err := ioutil.ReadFile(path)
		if err != nil {
			continue
		}

		strContent := string(content)
		oldCount := len(re.FindAllString(strContent, -1))
		if oldCount == 0 {
			continue
		}

		newContent := re.ReplaceAllString(strContent, `request.$1<unknown, $2>`)

		err = ioutil.WriteFile(path, []byte(newContent), 0644)
		if err != nil {
			println("Error writing", path)
		} else {
			println("Fixed", oldCount, "occurrences in", f.Name())
		}
	}

	println("\nDone!")
}
