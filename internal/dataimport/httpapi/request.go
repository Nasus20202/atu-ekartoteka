package httpapi

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/validate"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// maxBodyBytes bounds one upload request, far above any batch of legacy files.
const maxBodyBytes = 200 << 20

type uploadedFile struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Content string `json:"content"`
}

type importBody struct {
	Files                   []uploadedFile  `json:"files"`
	CleanImport             *bool           `json:"cleanImport"`
	SkipValidation          *bool           `json:"skipValidation"`
	ConfirmedChargeRemovals json.RawMessage `json:"confirmedChargeRemovals"`
	SkipFullValidation      *bool           `json:"skipFullValidation"`
}

func flagTrue(value *bool) bool {
	return value != nil && *value
}

func isJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Content-Type"), "application/json")
}

// decodeFiles strictly decodes the base64 gzip content of the JSON upload.
func decodeFiles(uploaded []uploadedFile) ([]dataimport.File, error) {
	files := make([]dataimport.File, len(uploaded))
	for i, file := range uploaded {
		compressed, err := base64.StdEncoding.Strict().DecodeString(file.Content)
		if err != nil {
			return nil, err
		}
		reader, err := gzip.NewReader(bytes.NewReader(compressed))
		if err != nil {
			return nil, err
		}
		content, err := io.ReadAll(reader)
		if err != nil {
			return nil, err
		}
		if err := reader.Close(); err != nil {
			return nil, err
		}
		files[i] = dataimport.File{Name: file.Path, Content: content}
	}
	return files, nil
}

func readJSONBody(c *gin.Context) (importBody, bool) {
	var body importBody
	if !httpx.BindJSONLimit(c, &body, maxBodyBytes) {
		return body, true
	}
	return body, false
}

// readImportRequest reads the import upload (JSON or multipart); options
// come only from the JSON body.
func readImportRequest(c *gin.Context) ([]dataimport.File, dataimport.ImportOptions, bool) {
	w, r := c.Writer, c.Request
	options := dataimport.ImportOptions{Now: nowOf(r)}
	if isJSON(r) {
		body, failed := readJSONBody(c)
		if failed {
			return nil, options, true
		}
		options.CleanImport = flagTrue(body.CleanImport)
		options.SkipValidation = flagTrue(body.SkipValidation)
		options.ConfirmedChargeRemovals = validate.ConfirmedChargeRemovals(body.ConfirmedChargeRemovals)
		if len(body.Files) == 0 {
			httpx.WriteError(w, http.StatusBadRequest, noFilesMessage)
			return nil, options, true
		}
		files, err := decodeFiles(body.Files)
		if err != nil {
			httpx.WriteError(w, http.StatusBadRequest, unreadableMessage)
			return nil, options, true
		}
		return files, options, false
	}
	files, err := readMultipartFiles(w, r)
	if err != nil {
		writeBodyError(w, err)
		return nil, options, true
	}
	if len(files) == 0 {
		httpx.WriteError(w, http.StatusBadRequest, noFilesMessage)
		return nil, options, true
	}
	return files, options, false
}

// readMultipartFiles streams the "files" parts of a multipart request.
func readMultipartFiles(w http.ResponseWriter, r *http.Request) ([]dataimport.File, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	reader, err := r.MultipartReader()
	if err != nil {
		return nil, err
	}
	files := []dataimport.File{}
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return files, nil
		}
		if err != nil {
			return nil, err
		}
		if part.FormName() == "files" {
			content, err := io.ReadAll(part)
			if err != nil {
				return nil, err
			}
			files = append(files, dataimport.File{Name: part.FileName(), Content: content})
		} else if _, err := io.Copy(io.Discard, part); err != nil {
			return nil, err
		}
		if err := part.Close(); err != nil {
			return nil, err
		}
	}
}

type validateRequest struct {
	files    []dataimport.File
	options  dataimport.ImportOptions
	skipFull bool
}

// readValidateRequest reads a database validation request ({skipFullValidation})
// or, when files are sent, a file validation request in the import format.
func readValidateRequest(c *gin.Context) (validateRequest, bool) {
	w, r := c.Writer, c.Request
	request := validateRequest{options: dataimport.ImportOptions{Now: nowOf(r)}}
	if isJSON(r) {
		var body importBody
		if err := httpx.BindJSONValueLimit(c, &body, maxBodyBytes); err != nil && !errors.Is(err, io.EOF) {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				writeBodyError(w, err)
			} else {
				httpx.WriteError(w, http.StatusBadRequest, unreadableMessage)
			}
			return request, true
		}
		request.skipFull = flagTrue(body.SkipFullValidation)
		request.options.SkipValidation = flagTrue(body.SkipValidation)
		if len(body.Files) == 0 {
			return request, false
		}
		files, err := decodeFiles(body.Files)
		if err != nil {
			httpx.WriteError(w, http.StatusBadRequest, unreadableMessage)
			return request, true
		}
		request.files = files
		return request, false
	}
	if strings.Contains(r.Header.Get("Content-Type"), "multipart/form-data") {
		files, err := readMultipartFiles(w, r)
		if err != nil {
			writeBodyError(w, err)
			return request, true
		}
		if len(files) > 0 {
			request.files = files
		}
	}
	return request, false
}

func writeBodyError(w http.ResponseWriter, err error) {
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		httpx.WriteError(w, http.StatusRequestEntityTooLarge, tooLargeMessage)
		return
	}
	httpx.WriteError(w, http.StatusBadRequest, unreadableMessage)
}
