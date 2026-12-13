// Package pipeline holds the database-free steps of one HOA's import: parsing
// and merging its files, the file checks, the balance drift check over loaded
// rows, holding back an unconfirmed charge removal and the run summary.
package pipeline

import (
	"fmt"
	"strings"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
)

const maxDuplicateExamples = 5

// ParsedFile is the entries of one file of a kind.
type ParsedFile[T any] struct {
	FileName string
	Entries  []T
}

// Merged is the entries of every file of a kind and the duplicate errors.
type Merged[T any] struct {
	Entries []T
	Errors  []dataimport.ImportErrorItem
}

// BaseName is the file name without its folders.
func BaseName(path string) string {
	return path[strings.LastIndex(path, "/")+1:]
}

type duplicatePair struct {
	pair string
	keys []string
}

// MergeParsedFiles concatenates the entries of files of one kind; a record
// present in two files is an error. Repeated keys inside one file are allowed.
func MergeParsedFiles[T any](files []ParsedFile[T], key func(T) string) Merged[T] {
	owners := map[string]string{}
	pairs := []*duplicatePair{}
	pairIndex := map[string]*duplicatePair{}

	for _, file := range files {
		seen := map[string]bool{}
		for _, entry := range file.Entries {
			k := key(entry)
			if seen[k] {
				continue
			}
			seen[k] = true
			firstFile, ok := owners[k]
			if !ok {
				owners[k] = file.FileName
				continue
			}
			name := firstFile + " i " + file.FileName
			pair := pairIndex[name]
			if pair == nil {
				pair = &duplicatePair{pair: name}
				pairIndex[name] = pair
				pairs = append(pairs, pair)
			}
			pair.keys = append(pair.keys, k)
		}
	}

	merged := Merged[T]{Entries: []T{}, Errors: []dataimport.ImportErrorItem{}}
	for _, pair := range pairs {
		examples := strings.Join(pair.keys[:min(maxDuplicateExamples, len(pair.keys))], ", ")
		more := ""
		if len(pair.keys) > maxDuplicateExamples {
			more = ", …"
		}
		merged.Errors = append(merged.Errors, dataimport.ImportErrorItem{
			Kind:    dataimport.ErrorDuplicateRecords,
			Message: fmt.Sprintf("Zduplikowane rekordy w plikach %s (%d): %s%s", pair.pair, len(pair.keys), examples, more),
		})
	}
	for _, file := range files {
		merged.Entries = append(merged.Entries, file.Entries...)
	}
	return merged
}

// parseFiles parses every file; the first file that fails, in order, fails
// the kind.
func parseFiles[T any](files []dataimport.File, parse func([]byte) ([]T, error)) ([]ParsedFile[T], error) {
	parsed := make([]ParsedFile[T], 0, len(files))
	for _, file := range files {
		entries, err := parse(file.Content)
		if err != nil {
			return nil, err
		}
		parsed = append(parsed, ParsedFile[T]{FileName: BaseName(file.Name), Entries: entries})
	}
	return parsed, nil
}
