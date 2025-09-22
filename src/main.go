package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/joho/godotenv"
)

func extractChap(data any, res *[]string) {
	switch a := data.(type) {
	case map[string]any: 
		for k, v := range a {
			if k == "text" {
				if str, ok := v.(string); ok {
					str = strings.Map(func(c rune) rune {
						switch c {
						case ';':
							return ' '
						case ':':
							return ' '
						case '.':
							return ' '
						case ',':
							return ' '
						case '\'':
							return ' '
						case '"':
							return ' '
						case '?':
							return ' '
						default:
							return c
						}
					}, str)

					*res = append(*res, str)
				}
			} else {
				extractChap(v, res)
			}
		}
	case []any:
		for _, item := range a {
			extractChap(item, res)
		}
	}
}

func processResponse(data *http.Response) (string, error){
	defer data.Body.Close()

	if data.StatusCode != http.StatusOK {
		if data.StatusCode == http.StatusNotFound {
			return "", errors.New("Not found")
		}

		return "", fmt.Errorf(
			"Failed to fetch data: satus code %d\n", data.StatusCode)
	}

	bodyBytes, err := io.ReadAll(data.Body)
	if err != nil {
		return "", errors.New("Failed to read data response")
	}

	return strings.ToLower(string(bodyBytes)), nil
}

func download(api string, book string, chap int, verse int) (string, error) {
	var pattern string
	if verse == -1 {
		pattern = "books/" + book + "/chapters/" + strconv.Itoa(chap) + ".json"
	} else {
		pattern = "books/" + book + "/chapters/" +
			strconv.Itoa(chap) + "/verses/" + strconv.Itoa(verse) + ".json"
	}

	res, err := http.Get(api + pattern)
	if err != nil {
		return "", errors.New("Failed to download verse")
	}
	jsonStr, err := processResponse(res)
	if err != nil {
		return "", err
	}

	var jsonData any
	err = json.Unmarshal([]byte(jsonStr), &jsonData)
	if err != nil {
		return "", fmt.Errorf("Failed to unmarshal json: %s", err)
	}
	
	// process staring point

	texts := make([]string, 0)
	extractChap(jsonData, &texts)
	if len(texts) == 0 {
		return "", errors.New("Failed to extract data from json")
	}

	var sb strings.Builder

	for _, str := range texts {
		sb.WriteString(str)
	}

	return sb.String(), nil
}

func count(txt []string, m *sync.Map) {
	for _ , word := range txt {
		val, loaded := m.LoadOrStore(word, 1)
		if loaded {
			if v, ok := val.(int); ok {
				m.Store(word, v + 1)
			} else {
				panic("Failed to convert any to int")
			}
		}
	}
}

func countWords(text string) (*sync.Map, error) {
	var wg sync.WaitGroup

	var words sync.Map

	splittedText := strings.Fields(text)

	wg.Go(func() {
		count(splittedText[:len(splittedText) / 2], &words)
	})

	wg.Go(func() {
		count(splittedText[len(splittedText) / 2:], &words)
	})

	wg.Wait()
	return &words, nil
}

func printWords(words *sync.Map) {
	words.Range(func(key any, value any) bool {
		fmt.Printf("\"%s\": %d\n", key, value)
		return true
	})
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Failed to load dotenv")
		return
	}

	api := os.Getenv("API")

	args := os.Args[1:]
	if len(args) < 2 {
		fmt.Println(
			"<book> (e.g. genesis, mathew) <chapter> <verse> (optional)")
		return
	}

	book := args[0]
	chap, err:= strconv.Atoi(args[1])
	if err != nil {
		log.Fatal("chapter should be a number")
		return
	}

	var verse int = -1
	if len(args) == 3 {
		verse, err = strconv.Atoi(args[2])
		if err != nil {
			log.Fatal("verse should be a number")
			return
		}
	}

	text, err := download(api, book, chap, verse)
	if err != nil {
		log.Fatal(err)
		return
	}

	mapWords, err := countWords(text)

	printWords(mapWords)
}
