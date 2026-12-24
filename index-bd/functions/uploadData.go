package functions

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

// writeDirect posts one JSON document to ZincSearch.
func writeDirect(jsonStr []byte, database string) {
	baseURL, user, password, err := ZincConfig()
	if err != nil {
		log.Fatal(err)
	}

	req, err := http.NewRequest("POST", baseURL+"/api/"+database+"/_doc", strings.NewReader(string(jsonStr)))
	if err != nil {
		log.Fatal(err)
	}
	req.SetBasicAuth(user, password)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	log.Println(resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(body))
}

func UploadFile(path string, database string) {

	file, err := os.Open(path)
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var wordlines []string
	for scanner.Scan() {
		wordlines = append(wordlines, scanner.Text())
	}

	dict := map[string]string{
		"Message-ID":                "",
		"Date":                      "",
		"From":                      "",
		"To":                        "",
		"Subject":                   "",
		"Mime-Version":              "",
		"Content-Type":              "",
		"Content-Transfer-Encoding": "",
		"X-From":                    "",
		"X-To":                      "",
		"X-cc":                      "",
		"X-bcc":                     "",
		"X-Folder":                  "",
		"X-Origin":                  "",
		"X-FileName":                "",
		"Message":                   "",
	}
	compareString := []string{"Message-ID", "Date", "From", "To", "Subject", "Mime-Version", "Content-Type", "Content-Transfer-Encoding", "X-From", "X-To", "X-cc", "X-bcc", "X-Folder", "X-Origin", "X-FileName"}

	aux := ""
	for _, words := range wordlines {
		msg := compareString[0]
		res := strings.Index(words, msg)

		if res == 0 {
			words = strings.Replace(words, msg+": ", "", 1)
			dict[msg] += words
			aux = msg
			if len(compareString) != 1 {
				compareString = compareString[1:]
			} else {
				compareString[0] = "Message"
				aux = "Message"
			}

		} else {
			dict[aux] += words
		}
	}

	jsonStr, err := json.Marshal(dict)
	if err != nil {
		fmt.Printf("Error: %s", err.Error())
	}
	writeDirect(jsonStr, database)

}
